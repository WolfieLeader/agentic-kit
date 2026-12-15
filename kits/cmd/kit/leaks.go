package main

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// privateTerms is where a clone keeps the names it must never push, one
// regular expression per line: in git's own folder, which git never tracks
// or pushes and which every worktree of the clone shares.
const privateTerms = "info/private-terms"

// readWhole reads a file by its path.
func readWhole(name string) ([]byte, error) {
	root, err := os.OpenRoot(filepath.Dir(name))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}

	data, err := root.ReadFile(filepath.Base(name))

	return data, errors.Join(err, root.Close())
}

// maxLeaks caps the lines a failing scan prints.
const maxLeaks = 20

// githubRemote is a remote on GitHub: https, ssh, or scp-like.
var githubRemote = regexp.MustCompile(`^(?:https://(?:[^@/]+@)?|ssh://git@|git@)github\.com[:/]([\w.-]+)/([\w.-]+?)(?:\.git)?/?$`)

// githubAPI is where the leak check asks whether a repository is public.
type githubAPI struct {
	client *http.Client
	base   string
}

// leakCheck scans what a push sends that no remote has yet, its commit
// messages and its added lines, for the clone's private terms. Without the
// terms file it fails when the push goes to a repository anyone can read, or
// to one it cannot tell.
func leakCheck(ctx context.Context, dir, remote string, api githubAPI) error {
	file, err := step.Output(ctx, dir, "git", "rev-parse", "--path-format=absolute", "--git-path", privateTerms)
	if err != nil {
		return fmt.Errorf("find the private terms file: %w", err)
	}

	file = strings.TrimSpace(file)

	data, err := readWhole(file)

	switch {
	case errors.Is(err, fs.ErrNotExist):
		public, why, pubErr := publicRemote(ctx, remote, api)
		if pubErr != nil || !public {
			return pubErr
		}

		return fmt.Errorf("%s, and %s is missing: write in it the private names this repository must never hold, "+
			"one regular expression per line (they match in any letter case), or leave it empty when there are none", why, file)
	case err != nil:
		return err
	}

	terms, err := parseTerms(file, string(data))
	if err != nil || len(terms) == 0 {
		return err
	}

	// Author and committer are scanned too: an email address can name a
	// private organization.
	log, err := step.Output(ctx, dir, "git", "log", "-p", "--no-color", "--no-ext-diff",
		"--format=%x00%h%n%an <%ae>%n%cn <%ce>%n%B", "HEAD", "--not", "--remotes")
	if err != nil {
		return fmt.Errorf("read the commits the push sends: %w", err)
	}

	if leaks := scanLeaks(log, terms); len(leaks) > 0 {
		return fmt.Errorf("the push holds private terms from %s; the lines below say where, not what. "+
			"Rewrite those commits before the push (git rebase -i), since a pushed name stays in the history:\n%s",
			file, strings.Join(leaks, "\n"))
	}

	return nil
}

// term is one line of the terms file.
type term struct {
	line int
	find *regexp.Regexp
}

func parseTerms(file, text string) ([]term, error) {
	var (
		terms    []term
		problems []error
	)

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		find, err := regexp.Compile("(?i)" + line)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s:%d: not a regular expression: %w", file, i+1, err))

			continue
		}

		terms = append(terms, term{i + 1, find})
	}

	return terms, errors.Join(problems...)
}

// scanLeaks reads git log -p output and says where a term matches: in the
// author or committer, a commit message, an added line, or a new path. Removed lines and context
// are left out: they are on the remote already, or leave with the push.
func scanLeaks(log string, terms []term) []string {
	var (
		leaks   []string
		commit  string
		where   string
		message bool
		people  int
		line    int
	)

	scanner := bufio.NewScanner(strings.NewReader(log))
	scanner.Buffer(nil, 64<<20)

	for scanner.Scan() {
		text := scanner.Text()

		var subject string

		switch {
		case strings.HasPrefix(text, "\x00"):
			commit, message, people, line = strings.TrimPrefix(text, "\x00"), true, 2, 0

			continue
		case strings.HasPrefix(text, "diff --git "):
			message = false

			continue
		case people > 0:
			where, subject = map[int]string{2: "the author", 1: "the committer"}[people], text
			people--
		case message:
			where, subject = "the message", text
			line++
		case strings.HasPrefix(text, "+++ "):
			where, line = strings.TrimPrefix(strings.TrimPrefix(text, "+++ "), "b/"), 0
			subject = where
		case strings.HasPrefix(text, "rename to "), strings.HasPrefix(text, "copy to "):
			subject = text
		case strings.HasPrefix(text, "@@ "):
			// @@ -a,b +c,d @@: the added side starts at line c.
			_, plus, _ := strings.Cut(text, " +")
			start, _, _ := strings.Cut(plus, ",")
			start, _, _ = strings.Cut(start, " ")

			if n, err := strconv.Atoi(start); err == nil {
				line = n - 1
			}

			continue
		case strings.HasPrefix(text, "+"):
			line++
			subject = text[1:]
		case strings.HasPrefix(text, " "):
			line++

			continue
		default:
			continue
		}

		for _, t := range terms {
			if t.find.MatchString(subject) && len(leaks) < maxLeaks {
				at := where
				if line > 0 {
					at = fmt.Sprintf("%s line %d", where, line)
				}

				leaks = append(leaks, fmt.Sprintf("  commit %s, %s: matches line %d of the terms file", commit, at, t.line))
			}
		}
	}

	return leaks
}

// publicRemote says whether the push goes to a repository anyone can read.
// For GitHub it asks the API without credentials
// (docs.github.com/en/rest/repos/repos#get-a-repository): 200 with private
// false is public, and 404 means a stranger cannot see it. A local remote is
// private; any other host, or an answer it cannot read, counts as public.
func publicRemote(ctx context.Context, remote string, api githubAPI) (bool, string, error) {
	m := githubRemote.FindStringSubmatch(remote)

	switch {
	case remote == "":
		return true, "the pre-push hook passed no remote URL (run `go tool kit hooks` to update it)", nil
	case strings.HasPrefix(remote, "/"), strings.HasPrefix(remote, "file://"), strings.HasPrefix(remote, "."):
		return false, "", nil
	case m == nil:
		return true, "the push goes to " + remote + ", and the kit cannot tell whether anyone can read it", nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api.base+"/repos/"+m[1]+"/"+m[2], nil)
	if err != nil {
		return false, "", fmt.Errorf("ask GitHub about %s: %w", remote, err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := api.client.Do(req)
	if err != nil {
		return true, "GitHub did not say whether " + m[1] + "/" + m[2] + " is public (" + err.Error() + ")", nil
	}

	defer resp.Body.Close()

	var repo struct {
		Private bool `json:"private"`
	}

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return false, "", nil
	case resp.StatusCode != http.StatusOK:
		return true, "GitHub did not say whether " + m[1] + "/" + m[2] + " is public (" + resp.Status + ")", nil
	case json.UnmarshalRead(http.MaxBytesReader(nil, resp.Body, 1<<20), &repo) != nil:
		return true, "GitHub's answer about " + m[1] + "/" + m[2] + " did not parse", nil
	case repo.Private:
		return false, "", nil
	}

	return true, "the push goes to " + m[1] + "/" + m[2] + ", which anyone can read", nil
}
