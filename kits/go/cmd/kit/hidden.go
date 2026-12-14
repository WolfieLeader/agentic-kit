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

// importers are the instruction files whose @path imports agents load with
// them, and how many hops of the imports' imports they follow: four for
// Claude Code (code.claude.com/docs/en/memory#import-additional-files), five
// for Gemini CLI (github.com/google-gemini/gemini-cli, docs/reference/memport.md).
var importers = map[string]int{"claude.md": 4, "claude.local.md": 4, "agents.md": 4, "gemini.md": 5}

// importPath is an @path import: @ at the start, after white space or a
// bracket, and the path to the next white space, a backslash keeping a space
// in it, as Claude Code 2.1.346 reads them.
var importPath = regexp.MustCompile("(?:^|" + jsSpace + `|[\[\]])@((?:[^\s\v\p{Z}\x{FEFF}\\]|\\ )+)`)

// hiddenText fails on characters that agents read and people reviewing the
// file do not see, in every file agents read as instructions: the way to hide
// an instruction in a rules file or a skill.
func (c *checker) hiddenText(context.Context) error {
	if c.tooManyNames != nil {
		return c.tooManyNames
	}

	names := c.names()

	files := agentReads(names)
	if len(files) == 0 {
		return inapplicable("the repository has no file agents read as instructions")
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	r := hiddenReader{
		repo: c.repo, root: root, names: names, submodule: func(name string) string { return c.submodule(root, name) },
		scanned: map[string]bool{}, decoded: map[string]bool{}, followed: map[string]bool{}, granted: map[string]bool{}, manifests: map[string]bool{},
		scripts: map[string]bool{}, left: map[string]int{},
	}
	found := c.unlisted(root, files)
	err = r.readAll(files)
	found = append(found, r.refused...)

	if len(r.problems) > 0 {
		found = append(found, strings.Join(r.problems, "\n")+"\nagents read these characters and people reviewing the file do not see them: delete them")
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
	// submodule says which submodule or repository of its own a name goes
	// into, if any.
	submodule func(name string) string
	// scanned and decoded are the files read for invisible characters and for
	// those in their JSON strings; followed and granted the files, each with
	// the folder of the name it is read by, read for imports and for the
	// scripts allowed-tools grants; manifests the names of the plugin
	// manifests read for what they point at; scripts the names of the scripts
	// skills grant; and left how many hops of imports a file imported from an
	// instruction file may still follow.
	scanned, decoded, followed, granted, manifests, scripts map[string]bool
	left                                                    map[string]int
	// problems are the invisible characters found, and refused the names
	// that read nothing a check can read.
	problems, refused []string
}

// readAll reads files, and what plugin manifests, imports and grants among
// them name, as it is found. A link, or a file in a linked folder, is read
// where it points, once, under the first of its names: the file's own, when
// agents read it too. A linked folder is read through the names of its files.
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
	left, imported := r.left[file]
	if !r.found(file, imported) {
		return nil, nil
	}

	target, _ := resolve(r.repo, file)
	key := target + "\x00" + path.Dir(file)
	importer := max(left, importers[strings.ToLower(path.Base(file))]) > 0 && !r.followed[key]
	granting := strings.EqualFold(path.Ext(file), ".md") && !r.granted[key]
	manifest := pluginManifest(file) && !r.manifests[file]

	if info, err := r.root.Stat(target); err == nil && info.IsDir() || r.scanned[target] && !importer && !granting && !manifest {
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

	if granting {
		r.granted[key] = true

		for _, script := range grantedScripts(r.repo, file, string(data)) {
			r.scripts[script] = true
			more = append(more, script)
		}
	}

	if importer {
		more = append(more, r.follow(file, key, max(left, importers[strings.ToLower(path.Base(file))]), data)...)
	}

	return more, nil
}

// found says whether a file to read is in the repository, and refuses an
// import or a granted script that goes into a submodule, a granted script
// that is no file of the repository, and a link that points out of it. An
// import of nothing loads nothing.
func (r *hiddenReader) found(file string, imported bool) bool {
	if folder := r.submodule(file); folder != "" && (imported || r.scripts[file]) {
		r.refused = append(r.refused, submoduleProblem(file, folder))

		return false
	}

	_, inside := resolve(r.repo, file)

	switch {
	case inside:
	case r.scripts[file]:
		r.refused = append(r.refused, file+": allowed-tools lets a skill run it without a prompt, and it is no file of the repository, "+
			"so nobody reviews what it runs: grant a script the repository holds")
	case !imported:
		r.refused = append(r.refused, file+": "+brokenLink)
	}

	return inside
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

// follow returns the imports of a file, read from its folder, that may follow
// more hops than before: left is how many the file may.
func (r *hiddenReader) follow(file, key string, left int, data []byte) []string {
	r.followed[key] = true

	var more []string

	for _, name := range imports(file, data) {
		if had, seen := r.left[name]; !seen || had < left-1 {
			r.left[name] = left - 1
			more = append(more, name)
		}
	}

	return more
}

// scan reports the invisible characters of a file, once: a picture, sound or
// archive too when a skill runs it.
func (r *hiddenReader) scan(file, target string, data []byte) {
	if r.scanned[target] || binaryFormat(file) && !r.scripts[file] {
		return
	}

	r.scanned[target] = true

	if report := hiddenCharacters(file, data); report != "" {
		r.problems = append(r.problems, report)
	}
}

// unlisted reports the names agents read that go into a submodule or a
// repository of its own, which git lists as one entry, so no check reads what
// it holds once it is checked out; the links among them that point at a
// folder that holds them; and the links that point at what git ignores: a
// file it does not list, or a folder of files none of which it lists.
// Ignored files in a folder git lists other files of are left alone.
func (c *checker) unlisted(root *os.Root, names []string) []string {
	var problems []string

	for _, name := range names {
		if folder := c.submodule(root, name); folder != "" {
			problems = append(problems, submoduleProblem(name, folder))

			continue
		}

		if slices.Contains(c.loops, name) {
			problems = append(problems, name+": points at a folder that holds it, which gives the files there endless names: "+
				"point it at a folder that does not hold it")

			continue
		}

		info, err := root.Lstat(name)
		if err != nil || info.Mode()&fs.ModeSymlink == 0 {
			continue
		}

		if target, inside := resolve(c.repo, name); inside && c.ignored(root, target) {
			problems = append(problems, fmt.Sprintf("%s: points at %s, which git ignores, so no check reads what agents read there: "+
				"put the files in the repository", name, target))
		}
	}

	return problems
}

// submoduleProblem says that a name goes into a submodule or a repository of
// its own.
func submoduleProblem(name, folder string) string {
	what := "goes into " + folder + ", a submodule or a repository of its own"
	if name == folder {
		what = "is a submodule or a repository of its own"
	}

	return name + ": " + what + ", which git lists as one entry, so no check reads what agents read there once it is checked out: " +
		"put the files in the repository"
}

// submodule returns the folder of c.folders a name goes into, through links
// too, or "".
func (c *checker) submodule(root *os.Root, name string) string {
	if len(c.folders) == 0 {
		return ""
	}

	parts, done := strings.Split(name, "/"), ""

	for jumps := 0; len(parts) > 0; {
		done, parts = path.Join(done, parts[0]), parts[1:]
		if _, found := slices.BinarySearch(c.folders, done); found {
			return done
		}

		info, err := root.Lstat(done)
		if err != nil || info.Mode()&fs.ModeSymlink == 0 {
			continue
		}

		link, err := root.Readlink(done)
		target := path.Join(path.Dir(done), filepath.ToSlash(link))

		if jumps++; err != nil || path.IsAbs(link) || !filepath.IsLocal(target) || jumps > 40 {
			return ""
		}

		parts, done = append(strings.Split(target, "/"), parts...), ""
	}

	return ""
}

// ignored says whether a name a link points at is a file git does not list,
// or a folder that holds files and none git lists.
func (c *checker) ignored(root *os.Root, target string) bool {
	info, err := root.Stat(target)

	switch {
	case err != nil:
		return false
	case !info.IsDir():
		_, found := slices.BinarySearch(c.files, target)

		return !found
	case slices.ContainsFunc(slices.Concat(c.files, c.symlinks, c.folders), func(name string) bool { return under(target, name) }):
		return false
	}

	holds := false

	// A folder that cannot be read is taken for one that holds files.
	err = fs.WalkDir(root.FS(), target, func(_ string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir() && entry.Name() == ".git":
			return fs.SkipDir
		case entry.IsDir():
			return nil
		}

		holds = true

		return fs.SkipAll
	})

	return holds || err != nil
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
			!strings.EqualFold(file, ".github/copilot-instructions.md") && !copilotInstructions(file) &&
			!slices.ContainsFunc(plugins, func(plugin string) bool { return pluginPart(plugin, file) })
	})
}

// copilotInstructions says whether a file is one of GitHub Copilot's
// path-specific instruction files: .github/instructions/**/NAME.instructions.md
// (docs.github.com/en/copilot/how-tos/configure-custom-instructions/add-repository-instructions).
func copilotInstructions(file string) bool {
	lower := strings.ToLower(file)

	return strings.HasPrefix(lower, ".github/instructions/") && strings.HasSuffix(lower, ".instructions.md")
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
// and the next run of as many, made a space. A run with no match is text, and
// so is a backtick a backslash escapes, outside a code span
// (spec.commonmark.org/0.31.2/#backslash-escapes).
func withoutCodeSpans(line string) string {
	var kept strings.Builder

	for {
		start := strings.Index(line, "`")
		if start < 0 {
			break
		}

		if escaped := len(line[:start]) - len(strings.TrimRight(line[:start], `\`)); escaped%2 == 1 {
			kept.WriteString(line[:start+1])
			line = line[start+1:]

			continue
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
