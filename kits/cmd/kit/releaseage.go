package main

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
	"go.yaml.in/yaml/v4"
)

// toolsFile pins the binaries a repository installs, one release per row:
// tool, version, architecture, URL, sha256 and the path inside the archive.
const toolsFile = "tools/tools.tsv"

// githubAPIURL is where kit asks GitHub: when a release was published, and
// whether a repository is public.
const githubAPIURL = "https://api.github.com"

// goModJSON is what go mod edit -json says of go.mod (`go help mod edit`).
type goModJSON struct {
	Require []struct {
		Path     string `json:"Path"`
		Version  string `json:"Version"`
		Indirect bool   `json:"Indirect"`
	} `json:"Require"`
	Replace []struct {
		Old modVersion `json:"Old"`
		New modVersion `json:"New"`
	} `json:"Replace"`
	Tool []modVersion `json:"Tool"`
}

// modVersion is a module path, or a tool's package path, with its version.
type modVersion struct {
	Path    string `json:"Path"`
	Version string `json:"Version"`
}

// moduleRelease is what go list -m -json says of a module version. A tool's
// GitHub release is read into one too: its repository is the path, and its
// tag the version.
type moduleRelease struct {
	Path    string       `json:"Path"`
	Version string       `json:"Version"`
	Time    *time.Time   `json:"Time"`
	Error   *moduleError `json:"Error"`
}

type moduleError struct {
	Err string `json:"Err"`
}

// releaseAge fails on a release younger than kit.ReleaseAge: of every module
// go.mod requires directly, every module that provides one of its tools, and
// every binary tools/tools.tsv pins. The Go module proxy gives each module
// version's time, and the GitHub API each tool's. A module go.mod replaces
// with a folder has no release; one replaced with another module is read as
// that module.
func (c *checker) releaseAge(ctx context.Context) error {
	project, err := c.project()
	if err != nil {
		return err
	}

	pinned, err := c.requiredModules(ctx)
	if err != nil {
		return err
	}

	toolchains, github, err := c.pinnedTools()
	if err != nil {
		return err
	}

	pinned = append(pinned, toolchains...)

	if len(pinned)+len(github) == 0 {
		return step.Inapplicable("go.mod requires no module directly, and the repository has no " + toolsFile)
	}

	var releases []moduleRelease

	if len(pinned) > 0 {
		if releases, err = c.releases(ctx, pinned); err != nil {
			return err
		}
	}

	if len(github) > 0 {
		token, err := c.GitHubToken(ctx)
		if err != nil {
			return fmt.Errorf("reading when the releases %s pins were published %w", toolsFile, err)
		}

		releases = append(releases, githubReleases(ctx, githubAPIURL, token, github)...)
	}

	return releasedBefore(releases, project.NewReleases, time.Now())
}

// requiredModules is each module version go.mod requires directly, or that
// provides one of its tools, as path@version.
func (c *checker) requiredModules(ctx context.Context) ([]string, error) {
	stdout, err := step.Output(ctx, c.Module, "go", "mod", "edit", "-json")
	if err != nil {
		return nil, err
	}

	var mod goModJSON
	if err = json.Unmarshal([]byte(stdout), &mod); err != nil {
		return nil, fmt.Errorf("read go mod edit -json: %w", err)
	}

	var pinned []string

	for _, r := range mod.Require {
		if r.Indirect && !slices.ContainsFunc(mod.Tool, func(t modVersion) bool {
			return t.Path == r.Path || strings.HasPrefix(t.Path, r.Path+"/")
		}) {
			continue
		}

		path, version := r.Path, r.Version

		for _, rep := range mod.Replace {
			if rep.Old.Path == r.Path && (rep.Old.Version == "" || rep.Old.Version == r.Version) {
				path, version = rep.New.Path, rep.New.Version
			}
		}

		if version != "" {
			pinned = append(pinned, path+"@"+version)
		}
	}

	return pinned, nil
}

// pinnedTools reads the release of each row of tools/tools.tsv from its URL.
// A Go toolchain from go.dev/dl is the golang.org/toolchain module version the
// go command downloads, as path@version. A GitHub release is its repository
// and tag, and so is a HashiCorp, Helm or Node.js one, which their publishers
// release on GitHub too.
func (c *checker) pinnedTools() (toolchains []string, github []modVersion, err error) {
	if !slices.Contains(c.Files, toolsFile) {
		return nil, nil, nil
	}

	root, err := os.OpenRoot(c.Dir)
	if err != nil {
		return nil, nil, fmt.Errorf("open the repository: %w", err)
	}

	data, err := root.ReadFile(toolsFile)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", toolsFile, err)
	}

	var unknown []string

	for i, line := range strings.Split(string(data), "\n") {
		fields := strings.Split(line, "\t")
		if strings.HasPrefix(line, "#") || len(fields) < 4 {
			continue
		}

		toolchain, release, ok := releaseOf(fields[3])

		switch {
		case !ok:
			unknown = append(unknown, fmt.Sprintf("%s:%d: kit audit cannot tell when %s was published: "+
				"pin a GitHub release, a HashiCorp, Helm or Node.js release, or a Go toolchain from go.dev/dl", toolsFile, i+1, fields[3]))
		case toolchain != "" && !slices.Contains(toolchains, toolchain):
			toolchains = append(toolchains, toolchain)
		case release.Path != "" && !slices.Contains(github, release):
			github = append(github, release)
		}
	}

	if len(unknown) > 0 {
		return nil, nil, errors.New(strings.Join(unknown, "\n"))
	}

	return toolchains, github, nil
}

// releaseOf names the release a download URL belongs to: a toolchain module
// version, or a GitHub repository and tag.
func releaseOf(download string) (toolchain string, release modVersion, ok bool) {
	u, err := url.Parse(download)
	if err != nil || u.Scheme != "https" {
		return "", modVersion{}, false
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")

	switch {
	case u.Host == "github.com" && len(parts) >= 5 && parts[2] == "releases" && parts[3] == "download":
		return "", modVersion{Path: "github.com/" + parts[0] + "/" + parts[1], Version: parts[4]}, true
	case u.Host == "releases.hashicorp.com" && len(parts) >= 3:
		return "", modVersion{Path: "github.com/hashicorp/" + parts[0], Version: "v" + parts[1]}, true
	case u.Host == "nodejs.org" && len(parts) >= 3 && parts[0] == "dist":
		return "", modVersion{Path: "github.com/nodejs/node", Version: parts[1]}, true
	case u.Host == "get.helm.sh" && len(parts) == 1 && strings.HasPrefix(parts[0], "helm-v"):
		version, _, ok := strings.Cut(strings.TrimPrefix(parts[0], "helm-"), "-")

		return "", modVersion{Path: "github.com/helm/helm", Version: version}, ok
	case u.Host == "go.dev" && len(parts) == 2 && parts[0] == "dl":
		name := strings.TrimSuffix(strings.TrimSuffix(parts[1], ".tar.gz"), ".zip")
		if !strings.HasPrefix(name, "go") || name == parts[1] {
			return "", modVersion{}, false
		}

		return "golang.org/toolchain@v0.0.1-" + name, modVersion{}, true
	}

	return "", modVersion{}, false
}

// releases asks the Go module proxy when each module version was published.
func (c *checker) releases(ctx context.Context, pinned []string) ([]moduleRelease, error) {
	stdout, err := step.Output(ctx, c.Module, "go", append([]string{"list", "-m", "-e", "-json"}, pinned...)...)
	if err != nil {
		return nil, err
	}

	var releases []moduleRelease

	decoder := jsontext.NewDecoder(strings.NewReader(stdout))

	for {
		var r moduleRelease
		if err = json.UnmarshalDecode(decoder, &r); errors.Is(err, io.EOF) {
			return releases, nil
		} else if err != nil {
			return nil, fmt.Errorf("read go list -m: %w", err)
		}

		releases = append(releases, r)
	}
}

// githubReleases asks the GitHub API at api when each release was published.
func githubReleases(ctx context.Context, api, token string, pins []modVersion) []moduleRelease {
	client := &http.Client{Timeout: 30 * time.Second}
	releases := make([]moduleRelease, 0, len(pins))

	for _, pin := range pins {
		r := moduleRelease{Path: pin.Path, Version: pin.Version}

		at, err := githubPublished(ctx, client, api, token, pin)
		if err != nil {
			r.Error = &moduleError{Err: err.Error()}
		} else {
			r.Time = &at
		}

		releases = append(releases, r)
	}

	return releases
}

func githubPublished(ctx context.Context, client *http.Client, api, token string, pin modVersion) (time.Time, error) {
	address := api + "/repos/" + strings.TrimPrefix(pin.Path, "github.com/") + "/releases/tags/" + url.PathEscape(pin.Version)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return time.Time{}, fmt.Errorf("ask the GitHub API: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Github-Api-Version", "2022-11-28")

	resp, err := client.Do(req)
	if err != nil {
		return time.Time{}, fmt.Errorf("ask the GitHub API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return time.Time{}, fmt.Errorf("the GitHub API answered %s for the release", resp.Status)
	}

	var release struct {
		PublishedAt *time.Time `json:"published_at"`
	}

	if err = json.UnmarshalRead(io.LimitReader(resp.Body, 1<<20), &release); err != nil {
		return time.Time{}, fmt.Errorf("read the GitHub API's answer: %w", err)
	}

	if release.PublishedAt == nil {
		return time.Time{}, errors.New("the GitHub release has no publish time")
	}

	return *release.PublishedAt, nil
}

// releasedBefore fails on each release younger than kit.ReleaseAge at now that
// no exception names, on an exception whose published time is not the
// release's, and on one that names no release. An exception whose release
// has reached kit.ReleaseAge has ended on its own: it is a note, which kit
// sync acts on, so the audit does not fail on the day an exception ends.
func releasedBefore(releases []moduleRelease, accepted []kit.NewRelease, now time.Time) error {
	days := int(kit.ReleaseAge.Hours() / 24)
	used := make([]bool, len(accepted))

	var found, ended []string

	for _, r := range releases {
		at := slices.IndexFunc(accepted, func(n kit.NewRelease) bool { return n.Module == r.Path && n.Version == r.Version })
		if at >= 0 {
			used[at] = true
		}

		switch {
		case r.Error != nil:
			found = append(found, fmt.Sprintf("%s %s: %s", r.Path, r.Version, r.Error.Err))
		case r.Time == nil:
			found = append(found, fmt.Sprintf("%s %s: the module proxy gives no release time", r.Path, r.Version))
		case at >= 0 && !accepted[at].Published.Equal(*r.Time):
			found = append(found, fmt.Sprintf("%s: new-releases %d says %s %s was published %s, and it was published %s: write that",
				kit.ProjectFile, at+1, r.Path, r.Version, accepted[at].Published.UTC().Format(time.RFC3339), r.Time.UTC().Format(time.RFC3339)))
		case now.Sub(*r.Time) >= kit.ReleaseAge:
			if at >= 0 {
				ended = append(ended, fmt.Sprintf("%s: new-releases %d (%s %s) has ended: the release is %d days old. kit sync removes it",
					kit.ProjectFile, at+1, r.Path, r.Version, days))
			}
		case at >= 0:
		default:
			found = append(found, fmt.Sprintf("%s %s was published %s, under %d days ago, and a compromised release is usually pulled within days: "+
				"require the release before it, or list it under new-releases in %s with published: %s and the reason, such as the vulnerability it fixes",
				r.Path, r.Version, r.Time.UTC().Format(time.RFC3339), days, kit.ProjectFile, r.Time.UTC().Format(time.RFC3339)))
		}
	}

	for i, n := range accepted {
		if !used[i] {
			found = append(found, fmt.Sprintf("%s: new-releases %d (%s %s) names no release that go.mod requires or %s pins: remove it",
				kit.ProjectFile, i+1, n.Module, n.Version, toolsFile))
		}
	}

	switch {
	case len(found) > 0:
		return errors.New(strings.Join(append(found, ended...), "\n"))
	case len(ended) > 0:
		return step.Note(strings.Join(ended, "\n"))
	}

	return nil
}

// removeEnded deletes from agentic-kit.yaml each new-releases entry whose
// release is kit.ReleaseAge old at now, going by its published time, and
// says which. It deletes the entry's lines and leaves every other line as it
// was; a list written in flow style, on one line, is left alone.
func removeEnded(root *os.Root, now time.Time, out io.Writer) error {
	data, err := root.ReadFile(kit.ProjectFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("read %s: %w", kit.ProjectFile, err)
	}

	kept, removed := withoutEnded(data, now)
	if len(removed) == 0 {
		return nil
	}

	if err = root.WriteFile(kit.ProjectFile, kept, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", kit.ProjectFile, err)
	}

	for _, r := range removed {
		if err = step.Say(out, "removed %s from new-releases in %s: it is %d days old\n", r, kit.ProjectFile, int(kit.ReleaseAge.Hours()/24)); err != nil {
			return err
		}
	}

	return nil
}

// withoutEnded is data with the new-releases entries that have ended at now
// taken out, and the module and version of each.
func withoutEnded(data []byte, now time.Time) ([]byte, []string) {
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) == 0 {
		return data, nil
	}

	key, list := valueAt(doc.Content[0], "go", "new-releases")
	if list == nil || list.Kind != yaml.SequenceNode || list.Style&yaml.FlowStyle != 0 {
		return data, nil
	}

	lines := bytes.SplitAfter(data, []byte("\n"))
	drop := make([]bool, len(lines))

	var removed []string

	for _, item := range list.Content {
		var r kit.NewRelease
		if item.Decode(&r) != nil || r.Published.IsZero() || !r.AgedOut(now) {
			continue
		}

		start := item.Line - 1

		dash := bytes.TrimLeft(lines[start], " ")
		if !bytes.HasPrefix(dash, []byte("- ")) {
			continue
		}

		// The entry runs to its last line indented under the dash; blank
		// lines inside it, as a folded why has, go with it.
		depth, end := len(lines[start])-len(dash), start

		for i := start + 1; i < len(lines); i++ {
			text := bytes.TrimLeft(lines[i], " ")
			if len(bytes.TrimSpace(text)) == 0 {
				continue
			}

			if len(lines[i])-len(text) <= depth {
				break
			}

			end = i
		}

		for i := start; i <= end; i++ {
			drop[i] = true
		}

		removed = append(removed, r.Module+" "+r.Version)
	}

	if len(removed) == len(list.Content) {
		drop[key.Line-1] = true
	}

	var kept []byte

	for i, line := range lines {
		if !drop[i] {
			kept = append(kept, line...)
		}
	}

	return kept, removed
}

// valueAt finds the key and value at the path of keys through nested
// mappings.
func valueAt(node *yaml.Node, keys ...string) (key, value *yaml.Node) {
	for _, want := range keys {
		if node.Kind != yaml.MappingNode {
			return nil, nil
		}

		found := false

		for i := 0; i+1 < len(node.Content) && !found; i += 2 {
			if node.Content[i].Value == want {
				key, node, found = node.Content[i], node.Content[i+1], true
			}
		}

		if !found {
			return nil, nil
		}
	}

	return key, node
}
