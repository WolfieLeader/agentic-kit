package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// agentFileNames are the instruction files coding agents load, in any folder.
var agentFileNames = []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md", ".cursorrules"}

// agentFolders hold what agents load as settings, rules, skills and subagents.
var agentFolders = []string{".claude", ".agents", ".cursor"}

// hiddenText fails on characters that agents read and people reviewing the
// file do not see, in every file agents read as instructions: the way to hide
// an instruction in a rules file or a skill.
func (c *checker) hiddenText(context.Context) error {
	files := agentReads(c.files)
	if len(files) == 0 {
		return inapplicable("the repository has no file agents read as instructions")
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	var found []string

	for _, file := range files {
		// A link is read where it points, if git tracks that file.
		info, statErr := root.Lstat(file)
		if statErr == nil && !info.Mode().IsRegular() {
			continue
		}

		data, readErr := fs.ReadFile(root.FS(), file)
		if readErr != nil {
			return errors.Join(fmt.Errorf("read %s: %w", file, readErr), root.Close())
		}

		if report := hiddenCharacters(file, data); report != "" {
			found = append(found, report)
		}
	}

	if err = root.Close(); err != nil || len(found) == 0 {
		return err
	}

	return errors.New(strings.Join(found, "\n") + "\nagents read these characters and people reviewing the file do not see them: delete them")
}

// agentReads returns the files a coding agent reads as instructions: its
// instruction files, the folders of its settings, rules and subagents, and
// every file of a skill.
func agentReads(files []string) []string {
	var skills []string

	for _, file := range files {
		if skillFile(file) {
			skills = append(skills, path.Dir(file)+"/")
		}
	}

	return slices.DeleteFunc(slices.Clone(files), func(file string) bool {
		inFolder := slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(dir string) bool { return slices.Contains(agentFolders, dir) })
		inSkill := slices.ContainsFunc(skills, func(dir string) bool { return strings.HasPrefix(file, dir) })

		return !inFolder && !inSkill && !slices.Contains(agentFileNames, path.Base(file)) && file != ".github/copilot-instructions.md"
	})
}

// hiddenCharacters reports the invisible characters in a text file: where the
// first is and how many there are. A binary file reports nothing.
func hiddenCharacters(file string, data []byte) string {
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return ""
	}

	var (
		count, line, column    = 0, 1, 0
		first                  rune
		firstLine, firstColumn int
	)

	for i, r := range string(data) {
		column++

		switch {
		case r == '\n':
			line, column = line+1, 0
		case !invisible(r) || (r == '\uFEFF' && i == 0):
		default:
			count++
			if count == 1 {
				first, firstLine, firstColumn = r, line, column
			}
		}
	}

	if count == 0 {
		return ""
	}

	plural := "s"
	if count == 1 {
		plural = ""
	}

	return fmt.Sprintf("%s:%d:%d: %d invisible character%s, the first U+%04X", file, firstLine, firstColumn, count, plural, first)
}

// invisible says whether a character changes or hides text without showing:
// control and format characters (zero-width, bidirectional and tag
// characters among them) and the variation selectors no emoji uses.
func invisible(r rune) bool {
	switch {
	case r == '\t' || r == '\n' || r == '\r':
		return false
	case unicode.Is(unicode.Cc, r), unicode.Is(unicode.Cf, r):
		return true
	default:
		return r >= 0xE0100 && r <= 0xE01EF
	}
}
