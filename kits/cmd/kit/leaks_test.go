package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// leakRepo is a repository whose origin has one commit, with a branch of
// one more commit on top that adds a line naming "Acme".
func leakRepo(t *testing.T, terms *string) string {
	t.Helper()

	dir := folder(t, map[string]string{"README.md": "# app\n\nSays Acme once.\n"})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Start")
	git(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	git(t, dir, "switch", "-q", "-c", "feat/x")
	write(t, dir, "README.md", "# app\n\nPlain words.\n")
	write(t, dir, "notes.md", "Line one.\nBuilt for Acme.\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "docs: add notes")

	if terms != nil {
		write(t, dir, filepath.Join(".git", "info", "private-terms"), *terms)
	}

	return dir
}

// visibility serves GitHub's answer for one repository.
func visibility(t *testing.T, status int, body string) githubAPI {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/repo" {
			http.NotFound(w, r)

			return
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	return githubAPI{server.Client(), server.URL}
}

func TestLeakCheck(t *testing.T) {
	t.Parallel()

	term := func(s string) *string { return &s }
	public := visibility(t, http.StatusOK, `{"private": false}`)
	const github = "git@github.com:owner/repo.git"

	for _, tc := range []struct {
		name   string
		terms  *string
		remote string
		api    githubAPI
		want   string
	}{
		{"an added line", term("# Names\nacme\n"), github, public, "commit "},
		{"the line it names", term("acme\n"), github, public, "notes.md line 2: matches line 1 of the terms file"},
		{"a commit message", term("docs: add\n"), github, public, "the message line 1"},
		{"an author email", term("@example\\.com\n"), github, public, "the author: matches"},
		{"a removed line passes", term("once\n"), github, public, ""},
		{"no term matches", term("globex\n"), github, public, ""},
		{"an empty file", term(""), github, public, ""},
		{"a broken pattern", term("acme(\n"), github, public, "private-terms:1: not a regular expression"},
		{"no file, public", nil, github, public, "which anyone can read, and "},
		{"no file, https remote", nil, "https://github.com/owner/repo", public, "which anyone can read"},
		{"no file, private", nil, github, visibility(t, http.StatusOK, `{"private": true}`), ""},
		{"no file, hidden", nil, github, visibility(t, http.StatusNotFound, `{}`), ""},
		{"no file, GitHub fails", nil, github, visibility(t, http.StatusForbidden, `{}`), "GitHub did not say"},
		{"no file, another host", nil, "git@example.com:owner/repo.git", public, "cannot tell whether anyone can read it"},
		{"no file, a local remote", nil, "/srv/git/repo.git", public, ""},
		{"no file, no remote", nil, "", public, "passed no remote URL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := leakCheck(t.Context(), leakRepo(t, tc.terms), tc.remote, tc.api)

			switch {
			case tc.want == "" && err != nil:
				t.Errorf("leakCheck = %v, want nil", err)
			case tc.want != "":
				wantError(t, err, tc.want)
			}

			if err != nil && strings.Contains(strings.ToLower(err.Error()), "built for") {
				t.Errorf("the message prints the line it matched: %v", err)
			}
		})
	}
}

// TestLeakCheckSharesTheFile: a worktree reads the terms of the clone it
// belongs to.
func TestLeakCheckSharesTheFile(t *testing.T) {
	t.Parallel()

	dir := leakRepo(t, func() *string { s := "acme\n"; return &s }())
	tree := filepath.Join(t.TempDir(), "tree")
	git(t, dir, "worktree", "add", "-q", "--detach", tree, "feat/x")

	if _, err := os.Stat(filepath.Join(tree, ".git")); err != nil {
		t.Fatal(err)
	}

	wantError(t, leakCheck(t.Context(), tree, "/srv/git/repo.git", githubAPI{}), "notes.md line 2")
}
