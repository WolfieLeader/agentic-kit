package kit

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// TestReleaseAge fails on a release younger than ReleaseAge that no
// exception names, on an exception with the wrong published time, and on one
// that names no release. An exception whose release has aged out is a note:
// the audit stays green on the day it ends.
func TestReleaseAge(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	day := func(d int) time.Time { return now.AddDate(0, 0, -d) }
	at := func(d int) *time.Time { t := day(d); return &t }
	fix := NewRelease{Module: "example.com/fix", Version: "v2.0.1", Published: day(1), Why: "It fixes a vulnerability."}
	ended := NewRelease{Module: "github.com/cli/cli", Version: "v2.107.0", Published: day(7), Why: "It was young once."}

	tests := map[string]struct {
		releases []moduleRelease
		accepted []NewRelease
		want     string
		note     bool
	}{
		"old releases pass": {
			releases: []moduleRelease{{Path: "example.com/old", Version: "v1.0.0", Time: at(30)}},
		},
		"a young release fails": {
			releases: []moduleRelease{{Path: "example.com/young", Version: "v1.1.0", Time: at(2)}},
			want: "example.com/young v1.1.0 was published 2026-12-13T12:00:00Z, under 7 days ago, and a compromised release is usually pulled within days: " +
				"require the release before it, or list it under new-releases in agentic-kit.yaml with published: 2026-12-13T12:00:00Z and the reason, " +
				"such as the vulnerability it fixes",
		},
		"an exception takes a young release": {
			releases: []moduleRelease{{Path: "example.com/fix", Version: "v2.0.1", Time: at(1)}},
			accepted: []NewRelease{fix},
		},
		"an exception that aged out is a note": {
			releases: []moduleRelease{{Path: "github.com/cli/cli", Version: "v2.107.0", Time: at(7)}},
			accepted: []NewRelease{ended},
			want:     "agentic-kit.yaml: new-releases 1 (github.com/cli/cli v2.107.0) has ended: the release is 7 days old. kit sync removes it",
			note:     true,
		},
		"an exception with another time fails": {
			releases: []moduleRelease{{Path: "example.com/fix", Version: "v2.0.1", Time: at(2)}},
			accepted: []NewRelease{fix},
			want: "agentic-kit.yaml: new-releases 1 says example.com/fix v2.0.1 was published 2026-12-14T12:00:00Z, " +
				"and it was published 2026-12-13T12:00:00Z: write that",
		},
		"an exception for a version no longer pinned fails": {
			releases: []moduleRelease{{Path: "example.com/fix", Version: "v2.0.2", Time: at(30)}},
			accepted: []NewRelease{fix},
			want:     "agentic-kit.yaml: new-releases 1 (example.com/fix v2.0.1) names no release that go.mod requires or tools/tools.tsv pins: remove it",
		},
		"a release with no time fails": {
			releases: []moduleRelease{{Path: "github.com/a/b", Version: "v1", Error: &moduleError{Err: "the GitHub API answered 404 Not Found for the release"}}},
			want:     "github.com/a/b v1: the GitHub API answered 404 Not Found for the release",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := releasedBefore(tt.releases, tt.accepted, now)

			var noted step.Note

			switch {
			case tt.want == "" && err != nil:
				t.Errorf("failed: %v", err)
			case tt.want == "":
			case err == nil || err.Error() != tt.want:
				t.Errorf("got:\n%v\nwant:\n%s", err, tt.want)
			case errors.As(err, &noted) != tt.note:
				t.Errorf("a note: %v, want %v", !tt.note, tt.note)
			}
		})
	}
}

// TestSyncRemovesEndedReleases takes out the new-releases entries whose
// release is seven days old at a fixed time, and leaves every other line as
// it was.
func TestSyncRemovesEndedReleases(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 16, 23, 22, 27, 0, time.UTC)
	head := "go:\n  role: cli\n  # Releases the audit takes early.\n  new-releases:\n"
	ended := "    - module: golang.org/x/tools\n      version: v0.54.0\n      published: 2026-12-09T23:22:27Z\n" +
		"      why: >\n        kit-vet is built from it.\n\n        It reaches seven days on 2026-12-16.\n"
	young := "    - module: github.com/cli/cli\n      version: v2.107.0\n      published: 2026-12-10T22:12:56Z\n      why: The newest gh.\n"
	tail := "  skips:\n    - test: ^TestOnline$\n      why: It asks the network.\n"

	tests := map[string]struct {
		have, want string
		removed    []string
	}{
		"one of two": {
			have:    head + ended + young + tail,
			want:    head + young + tail,
			removed: []string{"golang.org/x/tools v0.54.0"},
		},
		"the last one, and its key": {
			have:    head + ended + tail,
			want:    "go:\n  role: cli\n  # Releases the audit takes early.\n" + tail,
			removed: []string{"golang.org/x/tools v0.54.0"},
		},
		"none yet": {
			have: head + young + tail,
			want: head + young + tail,
		},
		"a flow list": {
			have: "go:\n  new-releases: [{module: a.b/c, version: v1.0.0, published: 2020-01-01T00:00:00Z, why: Old.}]\n",
			want: "go:\n  new-releases: [{module: a.b/c, version: v1.0.0, published: 2020-01-01T00:00:00Z, why: Old.}]\n",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, removed := withoutEnded([]byte(tt.have), now)
			if string(got) != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}

			if !slices.Equal(removed, tt.removed) {
				t.Errorf("removed %q, want %q", removed, tt.removed)
			}
		})
	}

	// A second before seven days, the entry stays.
	if _, removed := withoutEnded([]byte(head+ended), now.Add(-time.Second)); len(removed) > 0 {
		t.Errorf("removed %q before the release was seven days old", removed)
	}
}

// TestReleaseOf reads the release a pinned download belongs to.
func TestReleaseOf(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toolchain string
		release   modVersion
		ok        bool
	}{
		"https://github.com/cli/cli/releases/download/v2.107.0/gh_2.107.0_linux_amd64.tar.gz": {
			release: modVersion{Path: "github.com/cli/cli", Version: "v2.107.0"}, ok: true,
		},
		"https://github.com/jqlang/jq/releases/download/jq-1.8.2/jq-linux-amd64": {
			release: modVersion{Path: "github.com/jqlang/jq", Version: "jq-1.8.2"}, ok: true,
		},
		"https://releases.hashicorp.com/terraform/1.17.3/terraform_1.17.3_linux_amd64.zip": {
			release: modVersion{Path: "github.com/hashicorp/terraform", Version: "v1.17.3"}, ok: true,
		},
		"https://nodejs.org/dist/v26.15.0/node-v26.15.0-linux-x64.tar.gz": {
			release: modVersion{Path: "github.com/nodejs/node", Version: "v26.15.0"}, ok: true,
		},
		"https://get.helm.sh/helm-v4.3.3-linux-amd64.tar.gz": {
			release: modVersion{Path: "github.com/helm/helm", Version: "v4.3.3"}, ok: true,
		},
		"https://get.helm.sh/helm-v4.3.3-linux-amd64.tar.gz.sha256sum": {
			release: modVersion{Path: "github.com/helm/helm", Version: "v4.3.3"}, ok: true,
		},
		"https://get.helm.sh/index.yaml":                                 {},
		"https://go.dev/dl/go1.27.5.linux-arm64.tar.gz":                  {toolchain: "golang.org/toolchain@v0.0.1-go1.27.5.linux-arm64", ok: true},
		"https://example.com/tool.tar.gz":                                {},
		"http://github.com/cli/cli/releases/download/v2.107.0/gh.tar.gz": {},
		"https://github.com/cli/cli/archive/v2.107.0.tar.gz":             {},
	}

	for download, tt := range tests {
		toolchain, release, ok := releaseOf(download)
		if toolchain != tt.toolchain || release != tt.release || ok != tt.ok {
			t.Errorf("releaseOf(%s) = %q, %v, %v; want %q, %v, %v", download, toolchain, release, ok, tt.toolchain, tt.release, tt.ok)
		}
	}
}

// TestGithubReleases reads each release's publish time from the GitHub API,
// with the token, and reports a release the API does not have.
func TestGithubReleases(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Header.Get("Authorization") != "Bearer secret":
			w.WriteHeader(http.StatusUnauthorized)
		case r.URL.Path == "/repos/cli/cli/releases/tags/v2.107.0":
			_, _ = io.WriteString(w, `{"tag_name":"v2.107.0","published_at":"2026-12-10T22:12:56Z"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	got := githubReleases(t.Context(), server.URL, "secret", []modVersion{
		{Path: "github.com/cli/cli", Version: "v2.107.0"},
		{Path: "github.com/cli/cli", Version: "v9.9.9"},
	})

	published := time.Date(2026, 12, 10, 22, 12, 56, 0, time.UTC)
	if len(got) != 2 || got[0].Time == nil || !got[0].Time.Equal(published) || got[0].Error != nil {
		t.Fatalf("first release: %+v", got)
	}

	if got[1].Error == nil || got[1].Error.Err != "the GitHub API answered 404 Not Found for the release" {
		t.Errorf("second release: %+v", got[1])
	}
}
