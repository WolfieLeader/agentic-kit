package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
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
	files := agentReads(slices.Concat(c.files, c.symlinks))
	if len(files) == 0 {
		return inapplicable("the repository has no file agents read as instructions")
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	var found []string

	for _, file := range files {
		// A link is read where it points, unless the file there is checked
		// under its own name.
		if slices.Contains(c.symlinks, file) {
			target, inside := c.linkTarget(file)
			if !inside {
				found = append(found, file+": links to no file in the repository, and no check reads what agents read there: put the file in the repository")

				continue
			}

			if slices.Contains(files, target) {
				continue
			}
		}

		data, readErr := root.ReadFile(file)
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

// linkTarget returns the repository file a link points to, through every
// link on the way, and whether there is one.
func (c *checker) linkTarget(link string) (string, bool) {
	target, err := filepath.EvalSymlinks(filepath.Join(c.repo, link))
	if err == nil {
		target, err = filepath.Rel(c.repo, target)
	}

	return filepath.ToSlash(target), err == nil && filepath.IsLocal(target)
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

// binaryExtensions name the files agents see as pictures, sound or archives,
// not as text. Every other file is read as text: a NUL byte or bytes that are
// not UTF-8 in it are reported, not taken as a sign of a binary file.
var binaryExtensions = []string{
	".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".ico", ".bmp", ".tif", ".tiff", ".pdf",
	".woff", ".woff2", ".ttf", ".otf", ".eot", ".zip", ".gz", ".tgz", ".bz2", ".xz", ".zst", ".7z", ".tar", ".jar", ".wasm",
	".mp3", ".mp4", ".m4a", ".wav", ".ogg", ".webm", ".mov",
}

// subdivisionFlags are the only emoji spelled with tag characters: the flags
// of England, Scotland and Wales (unicode.org/reports/tr51, emoji-test.txt).
var subdivisionFlags = []string{
	"\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F",
	"\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F",
	"\U0001F3F4\U000E0067\U000E0062\U000E0077\U000E006C\U000E0073\U000E007F",
}

// hiddenCharacters reports the invisible characters in a text file: where the
// first is and how many there are.
func hiddenCharacters(file string, data []byte) string {
	if slices.Contains(binaryExtensions, strings.ToLower(path.Ext(file))) {
		return ""
	}

	text := string(data)

	var (
		count, line, column    = 0, 1, 0
		first                  string
		firstLine, firstColumn int
		previous               rune
	)

	for i := 0; i < len(text); {
		if flag := slices.IndexFunc(subdivisionFlags, func(flag string) bool { return strings.HasPrefix(text[i:], flag) }); flag >= 0 {
			i += len(subdivisionFlags[flag])
			column++
			previous = 0x1F3F4

			continue
		}

		r, size := utf8.DecodeRuneInString(text[i:])
		next, _ := utf8.DecodeRuneInString(text[i+size:])
		column++

		var hidden string

		switch {
		case r == utf8.RuneError && size == 1:
			hidden = fmt.Sprintf("byte 0x%02X, which is not UTF-8", text[i])
		case r == '\n':
			line, column = line+1, 0
		case shown(previous, r, next, i):
		default:
			hidden = fmt.Sprintf("U+%04X", r)
		}

		if hidden != "" {
			count++
			if count == 1 {
				first, firstLine, firstColumn = hidden, line, column
			}
		}

		previous = r
		i += size
	}

	if count == 0 {
		return ""
	}

	plural := "s"
	if count == 1 {
		plural = ""
	}

	return fmt.Sprintf("%s:%d:%d: %d invisible character%s, the first %s", file, firstLine, firstColumn, count, plural, first)
}

// shown says whether a character at offset i, between previous and next,
// shows or does its usual work in text: a visible character, a tab, a line
// end, a byte order mark at the start, a joiner inside a word or an emoji, or
// one emoji or text selector after a visible character.
func shown(previous, r, next rune, i int) bool {
	joins := func(r rune) bool { return r > unicode.MaxASCII && unicode.In(r, unicode.L, unicode.M, unicode.S) }

	switch r {
	case '\t':
		return true
	case '\r':
		return next == '\n'
	case '\uFEFF':
		return i == 0
	case '\u200C', '\u200D':
		return joins(previous) && joins(next)
	case '\uFE0E', '\uFE0F':
		return previous != 0 && !invisible(previous) && !unicode.IsSpace(previous)
	}

	return !invisible(r)
}

// invisible says whether a character changes or hides text without showing:
// control and format characters (zero-width, bidirectional and tag
// characters among them), line and paragraph separators, variation
// selectors, and the other characters Unicode says to draw as nothing, such as
// the Hangul fillers.
func invisible(r rune) bool {
	return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}
