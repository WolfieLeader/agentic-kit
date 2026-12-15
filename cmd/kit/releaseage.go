package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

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

// moduleRelease is what go list -m -json says of a module version.
type moduleRelease struct {
	Path    string     `json:"Path"`
	Version string     `json:"Version"`
	Time    *time.Time `json:"Time"`
	Error   *struct {
		Err string `json:"Err"`
	} `json:"Error"`
}

// releaseAge fails on a module version younger than kit.ReleaseAge: every
// module go.mod requires directly, and every module that provides one of
// its tools. The Go module proxy gives each version's time. A module go.mod
// replaces with a folder has no release; one replaced with another module is
// read as that module.
func (c *checker) releaseAge(ctx context.Context) error {
	project, err := c.project()
	if err != nil {
		return err
	}

	stdout, err := output(ctx, c.module, "go", "mod", "edit", "-json")
	if err != nil {
		return err
	}

	var mod goModJSON
	if err = json.Unmarshal([]byte(stdout), &mod); err != nil {
		return fmt.Errorf("read go mod edit -json: %w", err)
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

	if len(pinned) == 0 {
		return inapplicable("go.mod requires no module directly")
	}

	releases, err := c.releases(ctx, pinned)
	if err != nil {
		return err
	}

	return releasedBefore(releases, project.NewReleases, time.Now())
}

// releases asks the Go module proxy when each module version was published.
func (c *checker) releases(ctx context.Context, pinned []string) ([]moduleRelease, error) {
	stdout, err := output(ctx, c.module, "go", append([]string{"list", "-m", "-e", "-json"}, pinned...)...)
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

// releasedBefore fails on each release younger than kit.ReleaseAge at now that
// no exception names, and on each exception that names no such release.
func releasedBefore(releases []moduleRelease, accepted []kit.NewRelease, now time.Time) error {
	used := make([]bool, len(accepted))

	var found []string

	for _, r := range releases {
		at := slices.IndexFunc(accepted, func(n kit.NewRelease) bool { return n.Module == r.Path && n.Version == r.Version })

		switch {
		case r.Error != nil:
			found = append(found, fmt.Sprintf("%s %s: %s", r.Path, r.Version, r.Error.Err))
		case r.Time == nil:
			found = append(found, fmt.Sprintf("%s %s: the module proxy gives no release time", r.Path, r.Version))
		case now.Sub(*r.Time) >= kit.ReleaseAge:
		case at >= 0:
			used[at] = true
		default:
			found = append(found, fmt.Sprintf("%s %s was published %s, under %d days ago, and a compromised release is usually pulled within days: "+
				"require the release before it, or list it under new-releases in %s with the reason, such as the vulnerability it fixes",
				r.Path, r.Version, r.Time.UTC().Format(time.DateOnly), int(kit.ReleaseAge.Hours()/24), kit.ProjectFile))
		}
	}

	for i, n := range accepted {
		if !used[i] {
			found = append(found, fmt.Sprintf("%s: new-releases %d (%s %s) names no release under %d days old that go.mod requires: remove it",
				kit.ProjectFile, i+1, n.Module, n.Version, int(kit.ReleaseAge.Hours()/24)))
		}
	}

	if len(found) > 0 {
		return errors.New(strings.Join(found, "\n"))
	}

	return nil
}
