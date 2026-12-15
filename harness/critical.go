package harness

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// CriticalLabel is the pull request label that says the owner read a
// change to what checks the code.
const CriticalLabel = "critical"

// kitCritical are the files that decide what checks the code and what
// agents may do: the workflows and branch rules, the agents' settings and
// hooks, the lint and kit configuration, the dependency manifests and
// lockfiles, and the migrations. A change there changes the checks
// themselves, so a person reads it.
var kitCritical = []string{
	".github/**",
	".claude/**",
	".codex/**",
	".mcp.json",
	".githooks/**",
	".husky/**",
	ProjectFile,
	".golangci.yml",
	"**/go.mod",
	"**/go.sum",
	"**/package.json",
	"**/pnpm-lock.yaml",
	"**/package-lock.json",
	"**/yarn.lock",
	"**/migrations/**",
}

// CriticalPaths returns the path patterns whose change needs the critical label:
// the kit's, then the project's.
func (s *Section) CriticalPaths() []string {
	return append(slices.Clone(kitCritical), s.Critical...)
}

// checkPattern refuses a pattern Match cannot read.
func checkPattern(pattern string) error {
	if pattern == "" || strings.HasPrefix(pattern, "/") || strings.Contains(pattern, `\`) {
		return fmt.Errorf("%q: write a path relative to the repository, with forward slashes", pattern)
	}

	for part := range strings.SplitSeq(pattern, "/") {
		if _, err := path.Match(part, ""); err != nil {
			return fmt.Errorf("%q: %w", pattern, err)
		}
	}

	return nil
}

// Match reports whether a repository path matches a pattern: path.Match
// per segment, and ** for any number of segments.
func Match(pattern, name string) bool {
	return matchParts(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

func matchParts(pattern, name []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == "**" {
			for i := 0; i <= len(name); i++ {
				if matchParts(pattern[1:], name[i:]) {
					return true
				}
			}

			return false
		}

		if len(name) == 0 {
			return false
		}

		if ok, err := path.Match(pattern[0], name[0]); err != nil || !ok {
			return false
		}

		pattern, name = pattern[1:], name[1:]
	}

	return len(name) == 0
}
