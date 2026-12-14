package main

import (
	"bytes"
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
	files := agentReads(c.names())
	if len(files) == 0 {
		return inapplicable("the repository has no file agents read as instructions")
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	var found []string

	read := map[string]bool{}

	for _, file := range files {
		// A link, or a file in a linked folder, is read where it points, once,
		// under the first of its names: the file's own, when agents read it
		// too. A linked folder is read through the names of its files.
		target, inside := resolve(c.repo, file)
		if !inside {
			found = append(found, file+": "+brokenLink)

			continue
		}

		if info, statErr := root.Stat(target); statErr == nil && info.IsDir() || read[target] {
			continue
		}

		read[target] = true

		data, readErr := root.ReadFile(target)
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

// resolve returns the repository path a name of the repository points to,
// through every link on the way, the repository's own included, and whether
// there is one.
func resolve(repo, name string) (string, bool) {
	target, err := filepath.EvalSymlinks(filepath.Join(repo, name))
	if err == nil {
		repo, err = filepath.EvalSymlinks(repo)
	}

	if err == nil {
		target, err = filepath.Rel(repo, target)
	}

	return filepath.ToSlash(target), err == nil && filepath.IsLocal(target)
}

// agentReads returns the files a coding agent reads as instructions: its
// instruction files, the folders of its settings, rules and subagents, a link
// that is such a folder, and every file of a skill.
func agentReads(files []string) []string {
	var skills []string

	for _, file := range files {
		if skillFile(file) {
			skills = append(skills, path.Dir(file)+"/")
		}
	}

	return slices.DeleteFunc(slices.Clone(files), func(file string) bool {
		inFolder := slices.ContainsFunc(strings.Split(file, "/"), func(part string) bool { return slices.Contains(agentFolders, part) })
		inSkill := slices.ContainsFunc(skills, func(dir string) bool { return strings.HasPrefix(file, dir) })

		return !inFolder && !inSkill && !slices.Contains(agentFileNames, path.Base(file)) && file != ".github/copilot-instructions.md"
	})
}

// binary says whether git takes a file for binary: a NUL byte in its first
// 8,000 bytes (buffer_is_binary in git's xdiff-interface.c). Agents load
// Markdown and their instruction files as text whatever bytes they hold, so
// a NUL does not hide those.
func binary(file string, data []byte) bool {
	if ext := path.Ext(file); ext == ".md" || ext == ".mdc" || slices.Contains(agentFileNames, path.Base(file)) {
		return false
	}

	return bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0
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
	if binary(file, data) {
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
// end, a byte order mark at the start, a joiner inside a word of a script
// other than Latin or inside an emoji, or one emoji or text selector after a
// visible character other than ASCII, or after a digit, # or * that it makes
// a keycap of.
func shown(previous, r, next rune, i int) bool {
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
		return previous > unicode.MaxASCII && !invisible(previous) && !unicode.IsSpace(previous) || strings.ContainsRune("0123456789#*", previous)
	}

	return !invisible(r)
}

// joins says whether a joiner beside r does its work: beside a letter of a
// script other than Latin, where it shapes the letters, a mark, and a symbol
// or modifier of an emoji. Between Latin letters it only hides.
func joins(r rune) bool {
	return unicode.In(r, unicode.M, unicode.So, unicode.Sk) || r > unicode.MaxASCII && unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r)
}

// invisible says whether a character changes or hides text without showing:
// control and format characters (zero-width, bidirectional and tag
// characters among them), but not the Arabic and Syriac signs that span the
// digits after them, line and paragraph separators, variation selectors,
// private-use characters, which show as nothing or as whatever a font makes of
// them, and the other characters Unicode says to draw as nothing, such as the
// Hangul fillers. The variation selectors past the emoji and text ones count
// though some scripts and mathematics use them: they are the known way to
// smuggle bytes into text.
func invisible(r rune) bool {
	return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Co, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector) &&
		!unicode.Is(unicode.Prepended_Concatenation_Mark, r)
}
