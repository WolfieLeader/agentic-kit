package guard

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// noReads are programs whose operands are not files they print: they list,
// test, create, delete, or write them.
var noReads = []string{
	"echo", "printf", "ls", "stat", "test", "[", "[[", "touch", "rm", "rmdir", "unlink", "shred", "truncate",
	"chmod", "chown", "chgrp", "chflags", "mkdir", "du", "realpath", "readlink", "basename", "dirname",
	"tee", "cd", "pushd", "wc", "type", "which", "command", "export", "true", "false", "sudoedit", "git", "gh",
	"find", "exa", "eza", "tree", "file", "trash", "source", ".", "ssh-add", "ssh-keygen", "vercel",
}

// patternFirst are programs whose first operand is a pattern or a script
// unless an option gives it.
var patternFirst = map[string][]string{
	"grep":  {"-e", "-f", "--regexp", "--file"},
	"egrep": {"-e", "-f", "--regexp", "--file"},
	"fgrep": {"-e", "-f", "--regexp", "--file"},
	"rg":    {"-e", "-f", "--regexp", "--file"},
	"ag":    {},
	"ack":   {},
	"sed":   {"-e", "-f", "--expression", "--file"},
	"awk":   {"-f", "--file"},
	"gawk":  {"-f", "--file"},
	"jq":    {"-f", "--from-file"},
	"yq":    {},
}

// patternValues are options whose value is a pattern, not a file.
var patternValues = []string{
	"-e", "--regexp", "--expression", "--exclude", "--exclude-dir", "--include", "--glob", "--iglob", "--filter",
}

// loadValues are options, by program, whose value is a file the program
// writes or loads without printing it. --env-file is one for every program.
var loadValues = map[string][]string{
	"openssl":    {"-out", "-keyout"},
	"mkcert":     {"-key-file", "-cert-file", "-p12-file"},
	"ssh":        {"-i"},
	"scp":        {"-i"},
	"sftp":       {"-i"},
	"terraform":  {"-var-file"},
	"tofu":       {"-var-file"},
	"terragrunt": {"-var-file"},
}

// skipsValue reports whether the value of flag is not a file name reads.
func skipsValue(name, flag string) bool {
	return slices.Contains(patternValues, flag) || name == "rg" && flag == "-g" || flag == "--env-file" ||
		slices.Contains(loadValues[name], flag)
}

// secretReads blocks a program that reads, edits, or copies a secret file
// named by an operand.
func (c *checker) secretReads(name string, cmd *command, _ *state) error {
	if slices.Contains(noReads, name) {
		return nil
	}

	for _, s := range readCandidates(name, cmd.args[1:]) {
		hit, ok := c.secretArg(cmd.dir, s)

		switch {
		case !ok:
		case isCopy(name) && !c.copyKeepsSecret(name, cmd, s):
			return deny(famSecrets, "%s copies the secret file %s where the guard no longer sees it; keep a secret file name on this machine, or ask the user", name, hit)
		case isCopy(name):
		case isInPlace(name, cmd):
			return deny(famSecrets, "%s -i edits the secret file %s; ask the user to edit it", name, hit)
		default:
			return deny(famSecrets, "%s reads the secret file %s"+readTemplateInstead, name, hit)
		}
	}

	return nil
}

// fileTool blocks a file tool that opens a secret file, an editing tool
// that writes the files that enforce the guard, or a Grep whose glob picks
// out secret files.
func (c *checker) fileTool(tool string, paths []string, glob string) error {
	writes := !strings.EqualFold(tool, "Read") && !strings.EqualFold(tool, "Grep")

	for _, p := range paths {
		if p == "" {
			continue
		}

		full := p
		if rest, ok := strings.CutPrefix(p, "~"); ok && (rest == "" || rest[0] == '/') && c.home != "" {
			full = c.home + rest
		}

		if abs := absPath(c.cwd, full); abs != "" {
			full = abs
		}

		if c.isSecret(full) {
			return deny(famSecrets, "%s opens the secret file %s"+readTemplateInstead, tool, p)
		}

		if what := c.protected(full); writes && what != "" {
			return deny(famSelf, "%s writes %s (%s); ask the user to change it", tool, p, what)
		}
	}

	if glob != "" && slices.ContainsFunc(braces(glob), targetsSecretsAll) {
		return deny(famSecrets, "%s with the glob %s searches secret files"+readTemplateInstead, tool, glob)
	}

	return nil
}

// braces expands one {a,b} group in a glob, as ripgrep does.
func braces(glob string) []string {
	open := strings.IndexByte(glob, '{')
	end := strings.IndexByte(glob, '}')

	if open < 0 || end < open {
		return []string{glob}
	}

	var out []string
	for alt := range strings.SplitSeq(glob[open+1:end], ",") {
		out = append(out, glob[:open]+alt+glob[end+1:])
	}

	return out
}

// copyKeepsSecret reports whether a copy program puts src on this machine
// under a name that is itself a secret file's, such as cp .env .env.bak, so
// reading the copy stays blocked.
func (c *checker) copyKeepsSecret(name string, cmd *command, src string) bool {
	a := parseArgs(cmd.args[1:], optSpec{short: "tSm", long: []string{"--target-directory", "--suffix", "--mode"}})

	dest, toDir := a.value("-t", "--target-directory")

	switch {
	case toDir:
	case name == "ln" && len(a.pos) == 1:
		dest, toDir = ".", true
	case len(a.pos) < 2:
		return false
	default:
		dest = a.pos[len(a.pos)-1].s
		toDir = strings.HasSuffix(dest, "/") || isDir(absPath(cmd.dir, dest))
	}

	if remote, _, ok := strings.Cut(dest, ":"); ok && !strings.Contains(remote, "/") {
		return false
	}

	target := dest
	if toDir {
		target = filepath.Join(dest, filepath.Base(src))
	}

	return c.secretPath(absPath(cmd.dir, target)) || c.secretPath(target)
}

// inPlaceStops are the letters, by program, whose option takes the rest of
// a cluster as its value, so an i after them is not the -i option.
var inPlaceStops = map[string]string{"sed": "efl", "perl": "eEMmIxCdDFl0"}

// isInPlace reports whether a stream editor edits its files in place.
func isInPlace(name string, cmd *command) bool {
	stops, ok := inPlaceStops[name]
	if !ok {
		return false
	}

	for _, a := range cmd.args[1:] {
		switch {
		case a.s == "--":
			return false
		case a.s == "--in-place" || strings.HasPrefix(a.s, "--in-place="):
			return true
		case strings.HasPrefix(a.s, "--") || !strings.HasPrefix(a.s, "-"):
			continue
		}

		for _, r := range a.s[1:] {
			if r == 'i' {
				return true
			}

			if strings.ContainsRune(stops, r) {
				break
			}
		}
	}

	return false
}

// readCandidates lists the strings among args that may name a file the
// program reads.
func readCandidates(name string, args []field) []string {
	var out []string

	skipFirst := false
	if opts, ok := patternFirst[name]; ok {
		skipFirst = !slices.ContainsFunc(args, func(a field) bool {
			return slices.ContainsFunc(opts, func(o string) bool { return a.s == o || strings.HasPrefix(a.s, o+"=") })
		})
	}

	operands := 0
	afterPattern := false

	for i, a := range args {
		if afterPattern {
			afterPattern = false

			continue
		}

		if strings.HasPrefix(a.s, "-") && len(a.s) > 1 {
			flag, _, _ := strings.Cut(a.s, "=")
			if skipsValue(name, flag) {
				afterPattern = flag == a.s

				continue
			}

			out = append(out, flagValueCandidates(a.s)...)

			continue
		}

		operands++
		if skipFirst && operands == 1 {
			continue
		}

		if isCopy(name) && i == len(args)-1 && operands > 1 {
			continue
		}

		out = append(out, operandCandidates(a.s)...)
	}

	return out
}

func flagValueCandidates(s string) []string {
	_, value, ok := strings.Cut(s, "=")
	if !ok {
		return nil
	}

	return operandCandidates(value)
}

func operandCandidates(s string) []string {
	out := []string{s}
	if rest, ok := strings.CutPrefix(s, "@"); ok {
		out = append(out, rest)
	}

	if _, value, ok := strings.Cut(s, "="); ok {
		out = append(out, strings.TrimPrefix(value, "@"))
	}

	return out
}

// isCopy reports whether a program puts a file's contents under another
// name: copying, moving, or linking it.
func isCopy(name string) bool {
	return slices.Contains([]string{"cp", "install", "rsync", "scp", "ditto", "mv", "ln"}, name)
}

// secretArg returns the secret file an operand names, if any.
func (c *checker) secretArg(dir, s string) (string, bool) {
	if s == "" || isUnresolved(s) {
		return "", false
	}

	if hasGlob(s) {
		return c.secretGlob(dir, s)
	}

	p := absPath(dir, s)
	if p == "" {
		return s, c.secretPath(s)
	}

	return s, c.isSecret(p)
}

// recursiveReads blocks a recursive read, such as grep -r or tar, that
// reaches a secret file no exclude option removes.
func (c *checker) recursiveReads(name string, cmd *command, _ *state) error {
	scan := treeScanOf(name, cmd.args[1:])
	if scan == nil || scan.none {
		return nil
	}

	if len(scan.roots) == 0 {
		scan.roots = []string{"."}
	}

	for _, root := range scan.roots {
		if isUnresolved(root) || strings.Contains(root, ":") && name != "tar" {
			continue
		}

		for _, p := range expandRoot(absPath(cmd.dir, root)) {
			if hit, ok := c.reach(p, scan); ok {
				return deny(famSecrets, "%s reaches the secret file %s; exclude it, narrow the paths, or ask the user", scan.verb, displayPath(cmd.dir, hit))
			}
		}
	}

	return nil
}

// expandRoot lists the paths a root with a glob matches, or the root.
func expandRoot(p string) []string {
	if !hasGlob(p) {
		return []string{p}
	}

	matches, err := filepath.Glob(goGlob(p))
	if err != nil {
		return nil
	}

	// filepath.Glob lets * match a leading dot; the shell does not.
	return slices.DeleteFunc(matches, func(m string) bool { return !globMatch(filepath.Base(p), filepath.Base(m)) })
}

func displayPath(dir, p string) string {
	if rel, err := filepath.Rel(dir, p); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}

	return p
}

func treeScanOf(name string, args []field) *treeScan {
	switch name {
	case "grep", "egrep", "fgrep", "ggrep":
		return grepScan(args)
	case "rg":
		return rgScan(args)
	case "tar", "gtar", "bsdtar":
		return tarScan(args)
	case "zip":
		return zipScan(args)
	case "cp", "rsync", "scp", "ditto":
		return copyScan(name, args)
	case "7z", "7za", "7zz":
		if len(args) > 2 && args[0].s == "a" {
			return &treeScan{verb: name + " a", roots: strs(args[2:])}
		}
	case "aws":
		return s3Scan(args)
	}

	return nil
}

// s3Scan reads aws s3 sync, and aws s3 cp --recursive, from a local
// directory: they upload every file in it.
func s3Scan(args []field) *treeScan {
	a := parseArgs(args, optSpec{long: []string{"--exclude", "--include", "--profile", "--region", "--endpoint-url", "--acl", "--storage-class"}})
	if a.operand(0) != "s3" || (a.operand(1) != "sync" && !(a.operand(1) == "cp" && a.has("--recursive"))) || len(a.pos) < 4 {
		return nil
	}

	src := a.pos[2].s
	if strings.HasPrefix(src, "s3://") {
		return &treeScan{none: true}
	}

	return &treeScan{
		verb:    "aws s3 " + a.operand(1),
		roots:   []string{src},
		exclude: vals(a.values("--exclude")),
		include: vals(a.values("--include")),
	}
}

func grepScan(args []field) *treeScan {
	a := parseArgs(args, optSpec{short: "efmABCdDX", long: []string{
		"--regexp", "--file", "--max-count", "--after-context", "--before-context", "--context", "--directories",
		"--devices", "--include", "--exclude", "--exclude-dir", "--exclude-from", "--label", "--binary-files",
	}})

	recursive := a.has("-r", "-R", "--recursive", "--dereference-recursive")
	if d, ok := a.value("-d", "--directories"); ok && d == "recurse" {
		recursive = true
	}

	if !recursive {
		return nil
	}

	roots := strs(a.pos)
	if !a.has("-e", "-f", "--regexp", "--file") && len(roots) > 0 {
		roots = roots[1:]
	}

	return &treeScan{
		verb:       "grep -r",
		roots:      roots,
		follow:     a.has("-R", "--dereference-recursive"),
		exclude:    vals(a.values("--exclude")),
		excludeDir: vals(a.values("--exclude-dir")),
		include:    vals(a.values("--include")),
	}
}

func vals(fs []flagArg) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.value)
	}

	return out
}

func rgScan(args []field) *treeScan {
	a := parseArgs(args, optSpec{short: "efgtTmABCMjEr", long: []string{
		"--regexp", "--file", "--glob", "--iglob", "--type", "--type-not", "--max-count", "--after-context",
		"--before-context", "--context", "--max-columns", "--threads", "--encoding", "--replace", "--max-depth",
		"--type-add", "--sort", "--sortr", "--color", "--colors", "--pre", "--pre-glob", "--max-filesize",
		"--engine", "--context-separator", "--path-separator",
	}})

	if a.has("--files", "--type-list") {
		return &treeScan{none: true}
	}

	unrestricted := 0

	for _, f := range a.flags {
		if f.name == "-u" || f.name == "--unrestricted" {
			unrestricted++
		}
	}

	scan := &treeScan{verb: "rg", noHidden: unrestricted < 2 && !a.has("--hidden", "-."), follow: a.has("-L", "--follow")}

	for _, g := range a.values("-g", "--glob", "--iglob") {
		rest, not := strings.CutPrefix(g.value, "!")
		scan.globs = append(scan.globs, scanGlob{pattern: rest, not: not})
	}

	if a.has("-t", "--type") {
		scan.include = append(scan.include, "\x00typed")
	}

	scan.roots = strs(a.pos)
	if !a.has("-e", "-f", "--regexp", "--file") && len(scan.roots) > 0 {
		scan.roots = scan.roots[1:]
	}

	return scan
}

func tarScan(args []field) *treeScan {
	if len(args) == 0 {
		return nil
	}

	creates := false
	rest := args

	if first := args[0].s; !strings.HasPrefix(first, "-") {
		creates = strings.ContainsAny(first, "cru")
		rest = args[1:]

		if strings.Contains(first, "f") && len(rest) > 0 {
			rest = rest[1:]
		}
	}

	a := parseArgs(rest, optSpec{short: "fCTXbHL", long: []string{"--file", "--directory", "--files-from", "--exclude", "--exclude-from", "--format"}})
	creates = creates || a.has("-c", "--create", "-r", "--append", "-u", "--update")

	if !creates {
		return nil
	}

	scan := &treeScan{verb: "tar", exclude: vals(a.values("--exclude")), follow: a.has("-h", "-L", "--dereference")}

	dir := ""
	if d, ok := a.value("-C", "--directory"); ok {
		dir = d
	}

	for _, p := range a.pos {
		scan.roots = append(scan.roots, filepath.Join(dir, p.s))
	}

	if len(scan.roots) == 0 {
		scan.none = true
	}

	return scan
}

func zipScan(args []field) *treeScan {
	a := parseArgs(args, optSpec{short: "xinbt", long: []string{"--exclude", "--include"}})
	if !a.has("-r", "-R", "--recurse-paths") || len(a.pos) < 2 {
		return nil
	}

	return &treeScan{
		verb:    "zip -r",
		roots:   strs(a.pos[1:]),
		follow:  !a.has("-y", "--symlinks"),
		exclude: vals(a.values("-x", "--exclude")),
		include: vals(a.values("-i", "--include")),
	}
}

func copyScan(name string, args []field) *treeScan {
	a := parseArgs(args, optSpec{short: "tSeB", long: []string{"--target-directory", "--suffix", "--exclude", "--include", "--filter", "--exclude-from", "--rsh"}})

	recursive := a.has("-r", "-R", "-a", "--recursive", "--archive") || name == "ditto"
	if !recursive || len(a.pos) == 0 {
		return nil
	}

	sources := a.pos
	if _, ok := a.value("-t", "--target-directory"); !ok && len(sources) > 1 {
		sources = sources[:len(sources)-1]
	}

	return &treeScan{
		verb:    name + " -r",
		roots:   strs(sources),
		follow:  name == "scp" || a.has("-L", "--dereference", "--copy-links"),
		exclude: vals(a.values("--exclude")),
		include: vals(a.values("--include")),
	}
}

// rm blocks recursive deletes of the root, the home directory, the working
// directory or a parent of it, and .git.
func (c *checker) rm(cmd *command, _ *state) error {
	recursive := false
	dashdash := false

	var targets []field

	for _, a := range cmd.args[1:] {
		switch {
		case dashdash || !strings.HasPrefix(a.s, "-") || a.s == "-":
			targets = append(targets, a)
		case a.s == "--":
			dashdash = true
		case a.s == "--recursive" || (!strings.HasPrefix(a.s, "--") && strings.ContainsAny(a.s, "rR")):
			recursive = true
		}
	}

	if !recursive {
		return nil
	}

	for _, t := range targets {
		if err := c.rmTarget(cmd.dir, t); err != nil {
			return err
		}
	}

	return nil
}

// rimraf deletes each operand and everything under it, as rm -r does.
func (c *checker) rimraf(cmd *command, st *state) error {
	ops := parseArgs(cmd.args[1:], optSpec{}).pos

	return c.rm(cmd.with(append([]field{{s: "rm"}, {s: "-r"}, {s: "--"}}, ops...)), st)
}

func (c *checker) rmTarget(dir string, t field) error {
	if isUnresolved(t.s) {
		return deny(famRM, "cannot read the path %s that rm -r deletes", wordText(t))
	}

	if hasGlob(t.s) {
		return c.rmGlob(dir, t.s)
	}

	p := absPath(dir, t.s)
	if p == "" {
		return deny(famRM, "cannot read the directory rm -r %s runs in", t.s)
	}

	if why := c.rmWhy(p, dir); why != "" {
		return deny(famRM, "rm -r %s deletes %s", t.s, why)
	}

	return nil
}

// rsyncDelete blocks rsync --delete into a destination that holds too
// much: it deletes every file there that the source lacks.
func (c *checker) rsyncDelete(cmd *command, _ *state) error {
	a := parseArgs(cmd.args[1:], optSpec{short: "eBT", long: []string{
		"--exclude", "--include", "--filter", "--exclude-from", "--include-from", "--rsh", "--backup-dir", "--suffix",
		"--temp-dir", "--chmod", "--rsync-path", "--files-from", "--compare-dest", "--copy-dest", "--link-dest",
	}})

	deletes := slices.ContainsFunc(a.flags, func(f flagArg) bool { return f.name == "--del" || strings.HasPrefix(f.name, "--delete") })
	if !deletes || len(a.pos) < 2 {
		return nil
	}

	dest := a.pos[len(a.pos)-1]
	if isUnresolved(dest.s) {
		return deny(famRM, "cannot read the destination %s that rsync --delete empties", wordText(dest))
	}

	if host, _, ok := strings.Cut(dest.s, ":"); ok && !strings.Contains(host, "/") {
		return nil
	}

	p := absPath(cmd.dir, dest.s)
	if p == "" {
		return deny(famRM, "cannot read the directory rsync --delete %s runs in", dest.s)
	}

	if why := c.rmWhy(p, cmd.dir); why != "" {
		return deny(famRM, "rsync --delete into %s deletes files in %s", dest.s, why)
	}

	return nil
}

// scratchRoots are top-level directories whose children are scratch space.
var scratchRoots = []string{"tmp", "Volumes", "mnt", "media"}

// rmWhy says why deleting p recursively destroys too much, as written or
// with its symlinks resolved, or returns "".
func (c *checker) rmWhy(p, dir string) string {
	if why := c.wholeTree(p, dir); why != "" {
		return why
	}

	if real := resolveExisting(p); real != p {
		return c.wholeTree(real, dir)
	}

	return ""
}

// wholeTree says why deleting p recursively destroys too much, or returns
// "". dir is the shell's working directory, which cd may have changed.
func (c *checker) wholeTree(p, dir string) string {
	parent := filepath.Dir(p)

	switch {
	case parent == p:
		return "the filesystem root"
	case parent == "/":
		return "a top-level system directory"
	case holds(p, c.home):
		return "the home directory"
	case c.home != "" && (parent == c.home || parent == resolveExisting(c.home)):
		return "a top-level folder of the home directory"
	case holds(p, c.cwd) || holds(p, dir):
		return "the working directory or a parent of it"
	case filepath.Base(p) == ".git":
		return "the repository's .git directory"
	case filepath.Base(parent) == ".git" && (filepath.Base(p) == "objects" || filepath.Base(p) == "refs"):
		return "the repository's history"
	case filepath.Dir(parent) == "/" && !slices.Contains(scratchRoots, filepath.Base(parent)):
		return "a system directory"
	}

	return ""
}

// holds reports whether deleting p deletes anchor, as written or with its
// symlinks resolved.
func holds(p, anchor string) bool {
	return anchor != "" && (within(anchor, p) || within(resolveExisting(anchor), p))
}

func (c *checker) rmGlob(dir, pattern string) error {
	if absPath(dir, pattern) == "" {
		return deny(famRM, "cannot read the directory rm -r %s runs in", pattern)
	}

	parent := filepath.Dir(pattern)
	base := filepath.Base(pattern)

	if !hasGlob(parent) {
		if p := absPath(dir, parent); p != "" && c.wholeTree(p, dir) != "" && globMatch(base, "x") {
			return deny(famRM, "rm -r %s deletes everything in %s", pattern, p)
		}
	}

	if globMatch(base, ".git") {
		return deny(famRM, "rm -r %s deletes the repository's .git directory", pattern)
	}

	p := absPath(dir, pattern)
	if p == "" {
		return nil
	}

	// Glob fails only on a malformed pattern, which rm would not expand.
	if matches, err := filepath.Glob(goGlob(p)); err == nil {
		for _, m := range matches {
			if why := c.rmWhy(m, dir); why != "" && globMatch(base, filepath.Base(m)) {
				return deny(famRM, "rm -r %s deletes %s", pattern, why)
			}
		}
	}

	return nil
}

// findTests are the find primaries that narrow which files it acts on.
var findTests = []string{
	"-name", "-iname", "-path", "-ipath", "-wholename", "-iwholename", "-regex", "-iregex", "-type", "-newer",
	"-mtime", "-mmin", "-atime", "-amin", "-ctime", "-cmin", "-size", "-empty", "-user", "-group", "-perm",
	"-links", "-inum", "-samefile", "-lname", "-ilname", "-uid", "-gid",
}

// findReaders are programs that print the files find hands them.
var findReaders = []string{
	"cat", "head", "tail", "less", "more", "grep", "egrep", "fgrep", "rg", "strings", "xxd", "od", "hexdump",
	"base64", "cp", "tar", "zip", "sed", "awk", "jq", "yq", "bat", "nl", "cut", "sort", "uniq", "sh", "bash", "zsh",
	"python", "python3", "node", "perl", "ruby", "curl", "scp", "rsync", "dd",
}

type findExpr struct {
	roots    []string
	tests    bool
	delete   bool
	execs    [][]field
	names    []string
	notNames []string
	dirsOnly bool
}

func parseFind(args []field) findExpr {
	var e findExpr

	i := 0
	for i < len(args) && (args[i].s == "-H" || args[i].s == "-L" || args[i].s == "-P" || args[i].s == "-E" || args[i].s == "-x" || args[i].s == "-s") {
		i++
	}

	for i < len(args) && !strings.HasPrefix(args[i].s, "-") && args[i].s != "!" && args[i].s != "(" {
		e.roots = append(e.roots, args[i].s)
		i++
	}

	negate := false

	for i < len(args) {
		i = e.primary(args, i, &negate)
	}

	return e
}

func (e *findExpr) primary(args []field, i int, negate *bool) int {
	a := args[i].s

	switch {
	case a == "!" || a == "-not":
		*negate = true

		return i + 1
	case a == "-delete":
		e.delete = true
	case a == "-exec" || a == "-execdir" || a == "-ok" || a == "-okdir":
		j := i + 1
		for j < len(args) && args[j].s != ";" && args[j].s != "+" {
			j++
		}

		e.execs = append(e.execs, args[i+1:j])

		return j + 1
	case slices.Contains(findTests, a):
		e.test(a, args, i, *negate)
	}

	*negate = false

	if slices.Contains(findTests, a) && a != "-empty" && i+1 < len(args) {
		return i + 2
	}

	return i + 1
}

func (e *findExpr) test(a string, args []field, i int, negate bool) {
	value := ""
	if i+1 < len(args) {
		value = args[i+1].s
	}

	switch {
	case a == "-type":
		// -type alone still matches every file or every directory.
		e.dirsOnly = e.dirsOnly || value == "d" && !negate
	case a == "-name" || a == "-iname":
		if negate {
			e.notNames = append(e.notNames, value)
		} else {
			e.names = append(e.names, value)
		}

		e.tests = e.tests || negate || !matchesAll(value)
	case strings.HasSuffix(a, "path") || strings.HasSuffix(a, "wholename"):
		e.tests = e.tests || negate || !matchesAll(value)
	default:
		e.tests = true
	}
}

// matchesAll reports whether a name pattern matches any file name.
func matchesAll(pattern string) bool { return strings.Trim(pattern, "*") == "" }

// find blocks find -delete and find -exec rm on roots that hold too much,
// and find -exec running a program that prints secret files.
func (c *checker) find(cmd *command, st *state) error {
	e := parseFind(cmd.args[1:])
	if len(e.roots) == 0 {
		e.roots = []string{"."}
	}

	for _, root := range e.roots {
		if err := c.findRoot(cmd, st, e, root); err != nil {
			return err
		}
	}

	return nil
}

func (c *checker) findRoot(cmd *command, st *state, e findExpr, root string) error {
	if isUnresolved(root) {
		if e.delete || len(e.execs) > 0 {
			return deny(famRM, "cannot read the path find %s acts on", root)
		}

		return nil
	}

	deletes := e.delete || slices.ContainsFunc(e.execs, func(x []field) bool { return len(x) > 0 && baseName(x[0].s) == "rm" })

	p := absPath(cmd.dir, root)
	switch {
	case p == "" && deletes:
		return deny(famRM, "cannot read the directory find %s deletes in", root)
	case p == "":
		return nil
	}

	// A filtered find that deletes in the working directory, such as
	// find . -name '*.tmp' -delete, is ordinary cleanup.
	inWorkdir := within(c.cwd, p) || within(cmd.dir, p)
	if why := c.wholeTree(p, cmd.dir); deletes && why != "" && (!e.tests || !inWorkdir || within(c.home, p) || filepath.Dir(p) == p) {
		return deny(famRM, "find %s deletes files in %s", root, why)
	}

	found := p
	if e.tests {
		found = filepath.Join(p, "found")
	}

	for _, x := range e.execs {
		if err := c.findExec(cmd, st, e, root, p, found, x); err != nil {
			return err
		}
	}

	return nil
}

func (c *checker) findExec(cmd *command, st *state, e findExpr, root, p, found string, x []field) error {
	if len(x) == 0 {
		return nil
	}

	args := make([]field, len(x))
	for i, a := range x {
		args[i] = field{s: strings.ReplaceAll(a.s, "{}", found), w: a.w}
	}

	if slices.Contains(findReaders, baseName(args[0].s)) && !e.dirsOnly {
		scan := &treeScan{verb: "find -exec " + baseName(args[0].s), include: e.names, exclude: e.notNames}
		if hit, ok := c.reach(p, scan); ok {
			return deny(famSecrets, "%s on %s reaches the secret file %s; narrow the search or ask the user", scan.verb, root, displayPath(cmd.dir, hit))
		}
	}

	sub := cmd.with(args)
	sub.stdin = nil

	_, err := c.run(sub, st.clone())

	return err
}

// writeTargets lists the files a program writes, by its operands.
func writeTargets(name string, cmd *command) []string {
	args := cmd.args[1:]

	switch name {
	case "rm", "rmdir", "unlink", "shred", "truncate", "touch", "sudoedit", "tee", "mv":
		return operandStrings(args, optSpec{short: "srdt", long: []string{"--size", "--reference", "--date"}})
	case "chmod", "chown", "chgrp", "chflags", "setfacl", "xattr":
		ops := operandStrings(args, optSpec{})
		if name == "chmod" && slices.ContainsFunc(args, func(a field) bool { return chmodMode.MatchString(a.s) }) {
			return ops
		}

		if len(ops) > 0 {
			ops = ops[1:]
		}

		return ops
	case "cp", "install", "ln", "rsync", "scp", "ditto":
		return copyTargets(cmd.dir, args)
	case "sed", "perl":
		if isInPlace(name, cmd) {
			return inPlaceTargets(name, args)
		}
	case "dd":
		for _, a := range args {
			if v, ok := strings.CutPrefix(a.s, "of="); ok {
				return []string{v}
			}
		}
	case "curl", "wget":
		if t := downloadTarget(name, args); t != "" {
			return []string{t}
		}
	case "go":
		return goTargets(cmd)
	}

	return nil
}

// goBuild lists the go build and go install options that take a value.
var goBuild = optSpec{single: true, long: []string{
	"-o", "-C", "-p", "-asmflags", "-buildmode", "-buildvcs", "-compiler", "-gccgoflags", "-gcflags", "-installsuffix",
	"-ldflags", "-mod", "-modfile", "-overlay", "-pgo", "-pkgdir", "-tags", "-toolexec", "-covermode", "-coverpkg",
}}

// goTargets lists the binaries go build -o and go install write, each named
// after its package. go install writes to GOBIN, or else GOPATH/bin.
func goTargets(cmd *command) []string {
	a := parseArgs(cmd.args[1:], goBuild)
	pkgs := strs(a.pos[min(1, len(a.pos)):])

	if len(pkgs) == 0 {
		pkgs = []string{"."}
	}

	var dir string

	switch a.operand(0) {
	case "build":
		o, ok := a.value("-o")
		if !ok {
			return nil
		}

		if !strings.HasSuffix(o, "/") && !isDir(absPath(cmd.dir, o)) {
			return []string{o}
		}

		dir = o
	case "install":
		dir = cmd.env["GOBIN"]
		if dir == "" {
			dir = filepath.Join(cmd.env["GOPATH"], "bin")
		}
	default:
		return nil
	}

	out := make([]string, 0, len(pkgs))

	for _, p := range pkgs {
		p, _, _ = strings.Cut(p, "@")
		if p == "." {
			p = cmd.dir
		}

		out = append(out, filepath.Join(dir, path.Base(p)))
	}

	return out
}

// chmodMode matches a symbolic mode that starts with a dash, such as -x.
var chmodMode = regexp.MustCompile(`^-[rwxXst]+$`)

func operandStrings(args []field, spec optSpec) []string {
	return strs(parseArgs(args, spec).pos)
}

// copyTargets lists the paths a copy, move, or link writes. Into a
// directory, it writes each source's name there, not the directory itself.
func copyTargets(dir string, args []field) []string {
	a := parseArgs(args, optSpec{short: "tSmogB", long: []string{"--target-directory", "--suffix", "--mode", "--owner", "--group", "--exclude", "--include", "--filter", "--rsh"}})

	dest, toDir := a.value("-t", "--target-directory")
	sources := a.pos

	if !toDir {
		if len(a.pos) == 0 {
			return nil
		}

		dest = a.pos[len(a.pos)-1].s
		sources = a.pos[:len(a.pos)-1]
		toDir = strings.HasSuffix(dest, "/") || len(sources) > 1 || isDir(absPath(dir, dest))
	}

	switch {
	case len(sources) == 0:
		// ln with one operand links into the working directory.
		return []string{filepath.Base(dest)}
	case !toDir:
		return []string{dest}
	}

	out := make([]string, 0, len(sources))
	for _, s := range sources {
		if strings.HasSuffix(s.s, "/") {
			// A source that ends in a slash copies its contents into dest.
			out = append(out, dest)
		} else {
			out = append(out, filepath.Join(dest, filepath.Base(s.s)))
		}
	}

	return out
}

func isDir(p string) bool {
	fi, err := os.Stat(p)

	return err == nil && fi.IsDir()
}

func inPlaceTargets(name string, args []field) []string {
	var ops []string

	scripted := false

	for i := 0; i < len(args); i++ {
		a := args[i].s

		switch {
		case a == "-e" || a == "-f" || a == "--expression" || a == "--file":
			scripted = true
			i++
		case strings.HasPrefix(a, "-"):
			scripted = scripted || (name == "perl" && strings.Contains(a, "e"))
		case a != "":
			ops = append(ops, a)
		}
	}

	if !scripted && len(ops) > 0 {
		ops = ops[1:]
	}

	return ops
}

// protectedWrites blocks writes to the hooks, settings, and binary that
// enforce the guard.
func (c *checker) protectedWrites(name string, cmd *command, _ *state) error {
	for _, t := range writeTargets(name, cmd) {
		if t == "" || isUnresolved(t) {
			continue
		}

		p := absPath(cmd.dir, t)
		if what := c.protected(p); what != "" {
			return deny(famSelf, "%s writes %s (%s)", name, t, what)
		}
	}

	return nil
}

// passwords blocks reads from password managers.
func (c *checker) passwords(cmd *command, _ *state) error {
	name := baseName(cmd.args[0].s)
	a := parseArgs(cmd.args[1:], optSpec{long: []string{"--account", "--config", "--encoding", "--format", "--session", "--vault"}})

	switch name {
	case "op":
		sub := a.operand(0)
		if slices.Contains([]string{"read", "inject", "run"}, sub) ||
			((sub == "item" || sub == "document") && a.operand(1) == "get") {
			return deny(famSecrets, "op %s reads secrets from 1Password", sub)
		}
	case "security":
		if strings.HasPrefix(a.operand(0), "find-") && strings.HasSuffix(a.operand(0), "password") && a.has("-w", "-g") {
			return deny(famSecrets, "security %s prints a keychain password", a.operand(0))
		}

		if a.operand(0) == "dump-keychain" && a.has("-d") {
			return deny(famSecrets, "security dump-keychain -d prints keychain secrets")
		}
	}

	return nil
}
