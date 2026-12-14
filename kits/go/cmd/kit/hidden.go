package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// agentFileNames are the instruction files coding agents load, in any folder.
var agentFileNames = []string{"AGENTS.md", "CLAUDE.md", "CLAUDE.local.md", "GEMINI.md", ".cursorrules"}

// agentFolders hold what agents load as settings, rules, skills and subagents.
var agentFolders = []string{".claude", ".agents", ".cursor"}

// importers are the instruction files whose @path imports Claude Code loads
// with them, and the imports' imports, up to four hops
// (code.claude.com/docs/en/memory#import-additional-files).
var importers = []string{"CLAUDE.md", "CLAUDE.local.md", "AGENTS.md"}

const importHops = 4

// importPath is an @path import: @ at the start, after white space or a
// bracket, and the path to the next white space, a backslash keeping a space
// in it, as Claude Code 2.1.346 reads them.
var importPath = regexp.MustCompile("(?:^|" + jsSpace + `|[\[\]])@((?:[^\s\v\p{Z}\x{FEFF}\\]|\\ )+)`)

// hiddenText fails on characters that agents read and people reviewing the
// file do not see, in every file agents read as instructions: the way to hide
// an instruction in a rules file or a skill.
func (c *checker) hiddenText(context.Context) error {
	names := c.names()

	files := agentReads(names)
	if len(files) == 0 {
		return inapplicable("the repository has no file agents read as instructions")
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	found, err := c.unread(root, files)
	if err == nil {
		r := hiddenReader{repo: c.repo, root: root, names: names, scanned: map[string]bool{}, decoded: map[string]bool{}, followed: map[string]bool{}, manifests: map[string]bool{}, hops: map[string]int{}}
		err = r.readAll(files)

		if len(r.problems) > 0 {
			found = append(found, strings.Join(r.problems, "\n")+"\nagents read these characters and people reviewing the file do not see them: delete them")
		}
	}

	if err = errors.Join(err, root.Close()); err != nil || len(found) == 0 {
		return err
	}

	return errors.New(strings.Join(found, "\n"))
}

// hiddenReader reads the files agents read for the hidden text step.
type hiddenReader struct {
	repo  string
	root  *os.Root
	names []string
	// scanned, decoded and followed are the files read for invisible
	// characters, for those in their JSON strings and for imports, manifests
	// the names of the plugin manifests read for what they point at, and hops
	// how many imports away from an instruction file each import is.
	scanned, decoded, followed, manifests map[string]bool
	hops                                  map[string]int
	problems                              []string
}

// readAll reads files, and what plugin manifests and imports among them name,
// as it is found. A link, or a file in a linked folder, is read where it
// points, once, under the first of its names: the file's own, when agents
// read it too. A linked folder is read through the names of its files.
func (r *hiddenReader) readAll(files []string) error {
	for i := 0; i < len(files); i++ {
		more, err := r.read(files[i])
		if err != nil {
			return err
		}

		files = append(files, more...)
	}

	return nil
}

// read reads one file and returns what else it makes agents read.
func (r *hiddenReader) read(file string) ([]string, error) {
	hop, imported := r.hops[file]

	target, inside := resolve(r.repo, file)
	if !inside {
		// An import of nothing loads nothing.
		if !imported {
			r.problems = append(r.problems, file+": "+brokenLink)
		}

		return nil, nil
	}

	importer := (imported || slices.ContainsFunc(importers, func(name string) bool { return strings.EqualFold(path.Base(file), name) })) &&
		hop < importHops && !r.followed[target]
	manifest := pluginManifest(file) && !r.manifests[file]

	if info, err := r.root.Stat(target); err == nil && info.IsDir() || r.scanned[target] && !importer && !manifest {
		return nil, nil
	}

	data, err := r.root.ReadFile(target)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}

	r.scan(file, target, data)

	var more []string
	if manifest {
		more = r.plugin(file, target, data)
	}

	if importer {
		more = append(more, r.follow(file, target, hop, data)...)
	}

	return more, nil
}

// plugin returns the names a plugin manifest points at, and reports the
// invisible characters its strings spell in ASCII with JSON escapes, once.
func (r *hiddenReader) plugin(manifest, target string, data []byte) []string {
	r.manifests[manifest] = true

	if !r.decoded[target] && hiddenCharacters(manifest, data) == "" {
		r.decoded[target] = true
		r.problems = append(r.problems, hiddenStrings(manifest, data)...)
	}

	return pluginReads(r.repo, r.names, manifest, data)
}

// follow returns the imports of a file not imported before, one hop further.
func (r *hiddenReader) follow(file, target string, hop int, data []byte) []string {
	r.followed[target] = true

	var more []string

	for _, name := range imports(file, data) {
		if _, seen := r.hops[name]; !seen {
			r.hops[name] = hop + 1
			more = append(more, name)
		}
	}

	return more
}

// scan reports the invisible characters of a file, once.
func (r *hiddenReader) scan(file, target string, data []byte) {
	if r.scanned[target] || binaryFormat(file) {
		return
	}

	r.scanned[target] = true

	if report := hiddenCharacters(file, data); report != "" {
		r.problems = append(r.problems, report)
	}
}

// unread reports the names agents read that are folders holding files git
// does not list, other than a .git folder or file: a submodule, a repository
// of its own, or a linked folder git ignores some of. No check reads those
// files, and agents do.
func (c *checker) unread(root *os.Root, names []string) ([]string, error) {
	listed := map[string]bool{}
	for _, name := range slices.Concat(c.files, c.symlinks) {
		listed[name] = true
	}

	walked := map[string]bool{}

	var problems []string

	for _, name := range names {
		folder, inside := resolve(c.repo, name)
		if !inside || walked[folder] {
			continue
		}

		if info, err := root.Stat(folder); err != nil || !info.IsDir() {
			continue
		}

		walked[folder] = true
		unlisted := ""

		err := fs.WalkDir(root.FS(), folder, func(file string, entry fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case path.Base(file) == ".git" && entry.IsDir():
				return fs.SkipDir
			case entry.IsDir() || path.Base(file) == ".git" || listed[file]:
				return nil
			}

			unlisted = file

			return fs.SkipAll
		})
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}

		if unlisted != "" {
			problems = append(problems, fmt.Sprintf("%s: holds %s, a file git does not list, as in a submodule or a folder git ignores, "+
				"and no check reads what agents read there: put the files in the repository", name, unlisted))
		}
	}

	return problems, nil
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
// that is such a folder, every file of a skill, and a plugin's manifest,
// commands, subagents and root SKILL.md. Names match in any letter case.
func agentReads(files []string) []string {
	var skills, plugins []string

	for _, file := range files {
		if skillFile(file) {
			skills = append(skills, path.Dir(file)+"/")
		}

		if pluginManifest(file) {
			plugins = append(plugins, path.Dir(path.Dir(file)))
		}
	}

	return slices.DeleteFunc(slices.Clone(files), func(file string) bool {
		return !inFolder(file, agentFolders...) &&
			!slices.ContainsFunc(skills, func(dir string) bool { return strings.HasPrefix(file, dir) }) &&
			!slices.ContainsFunc(agentFileNames, func(name string) bool { return strings.EqualFold(path.Base(file), name) }) &&
			!strings.EqualFold(file, ".github/copilot-instructions.md") &&
			!slices.ContainsFunc(plugins, func(plugin string) bool { return pluginPart(plugin, file) })
	})
}

// pluginPart says whether a file is a plugin's manifest, one of its commands
// or subagents, or its root SKILL.md.
func pluginPart(plugin, file string) bool {
	rel, in := within(plugin, file)
	if !in {
		return false
	}

	folder, _, nested := strings.Cut(rel, "/")

	return strings.EqualFold(rel, "SKILL.md") || nested && slices.ContainsFunc([]string{".claude-plugin", "commands", "agents"}, func(name string) bool {
		return strings.EqualFold(folder, name)
	})
}

// pluginReads returns the names under the commands, subagents and skills a
// plugin manifest points at.
func pluginReads(repo string, names []string, manifest string, data []byte) []string {
	var fields map[string]any
	if json.Unmarshal(data, &fields) != nil {
		return nil
	}

	plugin := path.Dir(path.Dir(manifest))
	dirs := resolveAll(repo, slices.Concat(pluginPaths(plugin, fields["commands"]), pluginPaths(plugin, fields["agents"]), pluginPaths(plugin, fields["skills"])))

	return slices.DeleteFunc(slices.Clone(names), func(name string) bool {
		target, inside := resolve(repo, name)

		return !inside || !slices.ContainsFunc(dirs, func(dir string) bool { _, in := within(dir, target); return in || target == dir })
	})
}

// imports returns the names an instruction file imports with @path, outside
// code spans and fenced code blocks, which Claude Code skips: a path relative
// to the file, with or without the punctuation after it. A path from the root
// or the home folder is not the repository's.
func imports(file string, data []byte) []string {
	var names []string

	for _, line := range outsideFences(string(data)) {
		for _, match := range importPath.FindAllStringSubmatch(withoutCodeSpans(line), -1) {
			imported := strings.ReplaceAll(match[1], `\ `, " ")
			if strings.HasPrefix(imported, "/") || strings.HasPrefix(imported, "~") {
				continue
			}

			for _, name := range []string{imported, strings.TrimRight(imported, ".,;:!?)")} {
				if name = path.Join(path.Dir(file), name); filepath.IsLocal(name) && !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
		}
	}

	return names
}

// outsideFences returns the lines of Markdown outside fenced code blocks.
func outsideFences(text string) []string {
	var (
		lines []string
		fence string
	)

	for line := range strings.SplitSeq(text, "\n") {
		run := fenceRun(line)

		switch {
		case fence == "" && run != "":
			fence = run
		case fence == "":
			lines = append(lines, line)
		case run != "" && run[0] == fence[0] && len(run) >= len(fence) && strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), run[:1])) == "":
			fence = ""
		}
	}

	return lines
}

// fenceRun returns the run of three or more backticks or tildes a line opens
// or closes a fenced code block with, indented by at most three spaces, or "".
// A backtick fence has no backtick after its run.
func fenceRun(line string) string {
	text := strings.TrimLeft(line, " ")
	if len(line)-len(text) > 3 {
		return ""
	}

	for _, mark := range []string{"`", "~"} {
		rest := strings.TrimLeft(text, mark)
		if run := len(text) - len(rest); run >= 3 && (mark == "~" || !strings.Contains(rest, "`")) {
			return text[:run]
		}
	}

	return ""
}

// withoutCodeSpans returns a line with its code spans, a run of backticks
// and the next run of as many, made a space. A run with no match is text.
func withoutCodeSpans(line string) string {
	var kept strings.Builder

	for {
		start := strings.Index(line, "`")
		if start < 0 {
			break
		}

		run := len(line[start:]) - len(strings.TrimLeft(line[start:], "`"))

		end := closingRun(line[start+run:], run)
		if end < 0 {
			kept.WriteString(line[:start+run])
			line = line[start+run:]

			continue
		}

		kept.WriteString(line[:start] + " ")
		line = line[start+run+end+run:]
	}

	return kept.String() + line
}

// closingRun returns where a run of exactly n backticks starts in text, or -1.
func closingRun(text string, n int) int {
	for i := 0; i < len(text); {
		next := strings.Index(text[i:], "`")
		if next < 0 {
			return -1
		}

		i += next

		run := len(text[i:]) - len(strings.TrimLeft(text[i:], "`"))
		if run == n {
			return i
		}

		i += run
	}

	return -1
}

// binaryExtensions name the files agents see as pictures, sound or archives,
// not as text. Every other file is read as text: a NUL byte or bytes that are
// not UTF-8 in it are reported, since an agent told to read it reads its text
// whatever git takes it for.
var binaryExtensions = []string{
	".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".ico", ".bmp", ".tif", ".tiff", ".pdf",
	".woff", ".woff2", ".ttf", ".otf", ".eot", ".zip", ".gz", ".tgz", ".bz2", ".xz", ".zst", ".7z", ".tar", ".jar", ".wasm",
	".mp3", ".mp4", ".m4a", ".wav", ".ogg", ".webm", ".mov",
}

// binaryFormat says whether a file is a picture, sound or archive by its name.
func binaryFormat(file string) bool {
	return slices.Contains(binaryExtensions, strings.ToLower(path.Ext(file)))
}

// hiddenStrings reports the invisible characters in the strings of a JSON
// file, keys too, which its escapes spell in ASCII: \udb40\udc49 is U+E0049.
// The skills step reports a manifest that is not JSON.
func hiddenStrings(file string, data []byte) []string {
	var value any
	if json.Unmarshal(data, &value) != nil {
		return nil
	}

	var (
		found []string
		walk  func(where string, value any)
	)

	walk = func(where string, value any) {
		switch value := value.(type) {
		case string:
			if report := hiddenCharacters(strings.TrimSpace(file+" "+where), []byte(value)); report != "" {
				found = append(found, report)
			}
		case []any:
			for i, item := range value {
				walk(fmt.Sprintf("%s[%d]", where, i), item)
			}
		case map[string]any:
			for _, key := range slices.Sorted(maps.Keys(value)) {
				inner := strings.TrimPrefix(where+"."+key, ".")
				walk(inner, key)
				walk(inner, value[key])
			}
		}
	}

	walk("", value)

	return found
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
