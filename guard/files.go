package guard

import (
	_ "embed"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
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
	if what := cloudCredentials(name, cmd.args[1:]); what != "" {
		return deny(famSecrets, "%s prints credentials or secret values"+printSecretInstead, what)
	}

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

// credentialCommands are the cloud CLI subcommands that print credentials
// or secret values, by program: each entry is a run of operand words.
var credentialCommands = map[string][][]string{
	"aws": {
		{"configure", "export-credentials"},
		{"secretsmanager", "get-secret-value"},
		{"secretsmanager", "batch-get-secret-value"},
		{"sts", "get-session-token"},
		{"sts", "assume-role"},
		{"sts", "assume-role-with-web-identity"},
		{"sts", "assume-role-with-saml"},
		{"sts", "get-federation-token"},
	},
	"gcloud": {
		{"auth", "print-access-token"},
		{"auth", "print-identity-token"},
		{"auth", "application-default", "print-access-token"},
		{"secrets", "versions", "access"},
		{"config", "config-helper"},
	},
	"vault": {{"kv", "get"}, {"read"}, {"print", "token"}},
	"az":    {{"account", "get-access-token"}, {"keyvault", "secret", "show"}},
}

// cloudCredentials returns the cloud CLI command in args that prints
// credentials or secret values, or "". The words may follow global options,
// except vault's, which come first.
func cloudCredentials(name string, args []field) string {
	a := parseArgs(args, optSpec{})
	ops := strs(a.pos)

	for _, words := range credentialCommands[name] {
		for i := range ops {
			if (i == 0 || name != "vault") && len(ops)-i >= len(words) && slices.Equal(ops[i:i+len(words)], words) {
				return name + " " + strings.Join(words, " ")
			}
		}
	}

	if name != "aws" {
		return ""
	}

	for i, op := range ops {
		key := strings.ToLower(op)

		switch {
		case i > 1 && ops[i-2] == "configure" && ops[i-1] == "get" && (strings.Contains(key, "secret") || strings.Contains(key, "token")):
			return "aws configure get " + op
		case i > 0 && ops[i-1] == "ssm" && strings.HasPrefix(op, "get-parameter") && a.has("--with-decryption"):
			return "aws ssm " + op + " --with-decryption"
		}
	}

	return ""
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

		full := c.homePath(p)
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

	if strings.EqualFold(tool, "Grep") {
		return c.grepTool(paths, glob)
	}

	return nil
}

// grepTool blocks a Grep tool search of a directory that reaches a secret
// file. Grep is built on ripgrep and skips the files .gitignore lists
// (Claude Code tools reference, Grep tool behavior); the guard assumes it
// searches hidden files.
func (c *checker) grepTool(paths []string, glob string) error {
	roots := slices.DeleteFunc(slices.Clone(paths), func(p string) bool { return p == "" })
	if len(roots) == 0 {
		roots = []string{c.cwd}
	}

	scan := &treeScan{verb: "Grep", cwd: c.cwd, ignores: &ignoreSpec{vcs: true, dot: true, requireGit: true, parents: true}}
	if glob != "" {
		for _, g := range braces(glob) {
			scan.globs = append(scan.globs, newScanGlob(g, false, false))
		}
	}

	for _, r := range roots {
		root := absPath(c.cwd, c.homePath(r))
		if !isDir(root) {
			continue
		}

		if hit, ok := c.reach(root, scan); ok {
			if hit == "" {
				return c.unfinished("Grep", r)
			}

			return deny(famSecrets, "Grep on %s reaches the secret file %s; give a glob or path that leaves it out, or ask the user", r, displayPath(root, hit))
		}
	}

	return nil
}

// homePath expands a leading ~ to the home directory.
func (c *checker) homePath(p string) string {
	if rest, ok := strings.CutPrefix(p, "~"); ok && (rest == "" || rest[0] == '/') && c.home != "" {
		return c.home + rest
	}

	return p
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
var inPlaceStops = map[string]string{"sed": "efl", "perl": "eEMmIxCdDF"}

// digitValues are the letters, by program, whose option takes only the
// digits that follow it: perlrun documents -0[octal/hexadecimal] and
// -l[octnum], so -0pi is -0, -p, and -i.
var digitValues = map[string]string{"perl": "0l"}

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

		if clusterHasI(a.s[1:], stops, digitValues[name]) {
			return true
		}
	}

	return false
}

// clusterHasI reports whether a cluster of short options holds -i.
func clusterHasI(cluster, stops, digits string) bool {
	for j := 0; j < len(cluster); j++ {
		r := cluster[j]

		switch {
		case r == 'i':
			return true
		case strings.IndexByte(stops, r) >= 0:
			return false
		case strings.IndexByte(digits, r) >= 0:
			number := "01234567"
			if r == '0' && j+1 < len(cluster) && (cluster[j+1] == 'x' || cluster[j+1] == 'X') {
				number = "0123456789abcdefABCDEF"
				j++
			}

			for j+1 < len(cluster) && strings.IndexByte(number, cluster[j+1]) >= 0 {
				j++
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

			out = append(out, flagValueCandidates(name, a.s)...)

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

// flagValueCandidates lists the files an option may name in its own word:
// the value after = of a long option, and the rest of a cluster after each
// letter of a short one, as curl -d@.env and curl -T.env take it.
func flagValueCandidates(name, s string) []string {
	if strings.HasPrefix(s, "--") {
		_, value, ok := strings.Cut(s, "=")
		if !ok {
			return nil
		}

		return operandCandidates(value)
	}

	var out []string

	for i := 1; i+1 < len(s); i++ {
		if skipsValue(name, "-"+s[i:i+1]) {
			break
		}

		out = append(out, operandCandidates(s[i+1:])...)
	}

	return out
}

// operandCandidates lists the files an operand may name: itself, a file
// after @ (curl -d @file, --variable name@file, HTTPie and xh field@file),
// after = and any of =@< (name=@file, curl -F name=<file, HTTPie
// name:=@file and name==@file), each also without the ;type= and other
// options curl -F and HTTPie take after a file name (curl(1): -F,
// --variable; httpie.io/docs/cli/request-items).
func operandCandidates(s string) []string {
	out := []string{s}
	if _, file, ok := strings.Cut(s, "@"); ok {
		out = append(out, file)
	}

	if _, value, ok := strings.Cut(s, "="); ok {
		out = append(out, strings.TrimLeft(value, "=@<"))
	}

	for _, c := range out[1:] {
		if before, _, ok := strings.Cut(c, ";"); ok {
			out = append(out, before)
		}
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
func (c *checker) recursiveReads(name string, cmd *command, st *state) error {
	args := cmd.args[1:]

	if slices.Contains(grepChangers, name) {
		c.grepChanged = true
	}

	if name == "rg" {
		var err error
		if args, err = c.rgArgs(cmd, st); err != nil {
			return err
		}
	}

	scan := treeScanOf(name, args)
	if scan == nil || scan.none {
		return nil
	}

	scan.cwd = cmd.dir

	if scan.verb == "grep -r" && c.ugrep(cmd) {
		// ugrep reads the .gitignore files it meets from each root down.
		scan.ignores = &ignoreSpec{vcs: true}
		c.ugrepUsed = true
	}

	if name == "rg" {
		in, err := c.rgInputs(args, cmd, st)
		if err != nil {
			return err
		}

		scan.roots = append(scan.roots, in...)
	}

	return c.scanRoots(name, scan, cmd)
}

// scanRoots checks each root of a recursive read. When the command changes
// ignore files or makes a repository, ignore rules are left out, since the
// guard read them before the change.
func (c *checker) scanRoots(name string, scan *treeScan, cmd *command) error {
	changed := ""
	if scan.ignores != nil {
		c.ignoresUsed = true

		if c.noIgnores {
			scan.ignores = nil
			changed = "; the command changes which files ignore rules skip, so run the search as its own command"
		}
	}

	if len(scan.roots) == 0 {
		scan.roots = []string{"."}
	}

	for _, root := range scan.roots {
		if isUnresolved(root) || strings.Contains(root, ":") && name != "tar" {
			continue
		}

		for _, p := range expandRoot(absPath(cmd.dir, root)) {
			hit, ok := c.reach(p, scan)

			switch {
			case !ok:
			case hit == "":
				return c.unfinished(scan.verb, root)
			default:
				return deny(famSecrets, "%s reaches the secret file %s; exclude it, narrow the paths, or ask the user%s", scan.verb, displayPath(cmd.dir, hit), changed)
			}
		}
	}

	return nil
}

// unfinished blocks a recursive read of more files than the guard checks.
func (c *checker) unfinished(verb, root string) error {
	return deny(famSecrets, "%s on %s reads more than %d files and folders, too many to check for secret files; narrow the paths, or ask the user", verb, root, scanBudget)
}

// rgInputs returns the paths rg reads from the files --in and --in0 name,
// one per line or NUL-separated (rg --help: --in), or blocks a list the
// guard cannot read.
func (c *checker) rgInputs(args []field, cmd *command, st *state) ([]string, error) {
	var out []string

	for _, f := range parseArgs(args, rgValues).values("--in", "--in0") {
		s := stream{}

		switch {
		case f.value == "-" && cmd.stdin != nil:
			s = *cmd.stdin
		case f.value != "-":
			s = c.readStream(absPath(cmd.dir, f.value), st)
		}

		if !s.known {
			return nil, deny(famParse, "cannot read the paths rg %s=%s lists", f.name, f.value)
		}

		sep := "\n"
		if f.name == "--in0" {
			sep = "\x00"
		}

		for p := range strings.SplitSeq(s.text, sep) {
			if p = strings.TrimSuffix(p, "\r"); p != "" {
				out = append(out, p)
			}
		}
	}

	return out, nil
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

// rgValues are ripgrep's options that take a value (rg --help, ripgrep
// 16.0.0).
var rgValues = optSpec{short: "efEmjgGdtTABCMr", long: []string{
	"--regexp", "--file", "--in", "--in0", "--pre", "--pre-glob", "--dfa-size-limit", "--encoding", "--engine",
	"--max-bytes", "--max-count", "--regex-size-limit", "--threads", "--glob", "--glob-not", "--iglob",
	"--ignore-file", "--max-depth", "--max-filesize", "--type", "--type-not", "--type-add", "--type-clear",
	"--after-context", "--before-context", "--color", "--colors", "--context", "--context-separator",
	"--field-context-separator", "--field-match-separator", "--hostname-bin", "--hyperlink-format",
	"--max-columns", "--path-separator", "--replace", "--sort", "--sortr", "--generate",
}}

func rgScan(args []field) *treeScan {
	a := parseArgs(args, rgValues)

	if a.has("--files", "--type-list", "--generate") {
		return &treeScan{none: true}
	}

	unrestricted := 0

	for _, f := range a.flags {
		if f.name == "-u" || f.name == "--unrestricted" {
			unrestricted++
		}
	}

	scan := &treeScan{verb: "rg", noHidden: unrestricted < 2 && !a.has("--hidden", "-."), follow: a.has("-L", "--follow")}

	// rg honours .gitignore inside a git repository, also the ones in the
	// parent directories of each path it searches, and .ignore and .rgignore
	// files anywhere (rg --help: --no-ignore, --no-ignore-vcs,
	// --no-ignore-dot, --no-ignore-parent, --no-require-git).
	if unrestricted == 0 && !a.has("--no-ignore") {
		scan.ignores = &ignoreSpec{
			vcs: !a.has("--no-ignore-vcs"), dot: !a.has("--no-ignore-dot"),
			requireGit: !a.has("--no-require-git"), parents: !a.has("--no-ignore-parent"),
		}
	}

	fold := a.has("--glob-case-insensitive")

	for _, f := range a.values("-g", "--glob", "--iglob", "-G", "--glob-not") {
		rest, not := strings.CutPrefix(f.value, "!")
		if f.name == "-G" || f.name == "--glob-not" {
			rest, not = f.value, true
		}

		scan.globs = append(scan.globs, newScanGlob(rest, not, fold || f.name == "--iglob"))
	}

	scan.types = rgTypeSelections(a)

	scan.roots = strs(a.pos)
	if !a.has("-e", "-f", "--regexp", "--file") && len(scan.roots) > 0 {
		scan.roots = scan.roots[1:]
	}

	return scan
}

// rgTypeList is the output of rg --type-list at ripgrep 16.0.0: each line
// names a file type and the globs of the file names it matches.
//
//go:embed rgtypes.txt
var rgTypeList string

// rgTypes reads rgTypeList.
var rgTypes = sync.OnceValue(func() map[string][]string {
	types := map[string][]string{}

	for line := range strings.SplitSeq(rgTypeList, "\n") {
		name, globs, ok := strings.Cut(line, ": ")
		if ok {
			types[name] = strings.Split(globs, ", ")
		}
	}

	return types
})

// rgTypeSelections returns the -t and -T selections of an rg command, with
// the globs of each type after --type-add and --type-clear (rg --help:
// --type, --type-add). all selects every type; a type the guard does not
// know selects every file and negates none.
func rgTypeSelections(a argv) []typeSel {
	if !a.has("-t", "--type", "-T", "--type-not") {
		return nil
	}

	types := maps.Clone(rgTypes())

	var sels []flagArg

	for _, f := range a.flags {
		switch f.name {
		case "--type-clear":
			delete(types, f.value)
		case "--type-add":
			name, def, _ := strings.Cut(f.value, ":")
			if rest, ok := strings.CutPrefix(def, "include:"); ok {
				for t := range strings.SplitSeq(rest, ",") {
					types[name] = append(slices.Clip(types[name]), types[t]...)
				}
			} else {
				types[name] = append(slices.Clip(types[name]), def)
			}
		case "-t", "--type", "-T", "--type-not":
			sels = append(sels, f)
		}
	}

	out := make([]typeSel, 0, len(sels))

	for _, f := range sels {
		not := f.name == "-T" || f.name == "--type-not"
		globs, known := types[f.value]

		switch {
		case f.value == "all":
			globs = slices.Concat(slices.Collect(maps.Values(types))...)
		case !known && !not:
			globs = []string{"*"}
		}

		out = append(out, typeSel{globs: globs, not: not})
	}

	return out
}

// grepChangers are the builtins that can remove or replace a shell
// function such as Claude Code's grep (zshbuiltins(1): unset -f,
// unfunction, unhash -f, disable -f, functions -c, autoload with a path),
// alias, which can make grep run something else, and source and ., whose
// script can do either.
var grepChangers = []string{"unset", "unfunction", "unhash", "disable", "functions", "autoload", "alias", "source", "."}

// claudeCode returns the table without the grep and find aliases: Claude
// Code's shell snapshot runs unalias grep and unalias find after the user's
// startup files and then defines its own grep and find functions (Claude
// Code v2.1.346 shell snapshot).
func (s *Startup) claudeCode() *Startup {
	if s == nil {
		return nil
	}

	out := *s
	out.aliases = maps.Clone(s.aliases)

	for _, n := range []string{"grep", "find"} {
		delete(out.aliases, n)
	}

	return &out
}

// ugrep reports whether a grep runs Claude Code's grep function, which
// calls ugrep with --ignore-files --hidden: the shell calls grep by name in
// the top-level script, through no wrapper, and with none of the arguments
// for which the function runs the system grep instead (Claude Code
// v2.1.346 shell snapshot; ugrep 7.8.4 --help ignore).
func (c *checker) ugrep(cmd *command) bool {
	if !c.ugrepShell || c.depth != 1 || cmd != c.direct || cmd.args[0].s != "grep" {
		return false
	}

	return !slices.ContainsFunc(cmd.args[1:], func(f field) bool {
		a := f.s
		if !strings.HasPrefix(a, "-") || len(a) < 2 {
			return false
		}

		long := a[1:]

		return a == "--null" || a == "--null-data" || a == "--no-ignore-files" || strings.HasPrefix(a, "---") ||
			strings.HasPrefix(a, "-@") || a[1] != '-' && strings.ContainsAny(a[1:], "Zz") ||
			slices.ContainsFunc([]string{"-filter", "-pager", "-view", "-format-open", "-config"}, func(s string) bool {
				return strings.Contains(long, s)
			})
	})
}

// rgFilters are programs that only print a decoded copy of the one file
// they are given, so rg --pre may run them on every file it searches.
var rgFilters = []string{"cat", "zcat", "gzcat", "bzcat", "xzcat", "zstdcat", "lz4cat"}

// rgPre blocks rg --pre with a program other than a known filter: rg runs
// it with each file it searches as the argument (rg --help: --pre).
func rgPre(args []field) error {
	pre := ""

	for i, a := range args {
		switch {
		case a.s == "--":
			return nil
		case a.s == "--no-pre":
			pre = ""
		case a.s == "--pre" && i+1 < len(args):
			pre = args[i+1].s
		case strings.HasPrefix(a.s, "--pre="):
			pre = a.s[len("--pre="):]
		}
	}

	if pre == "" || slices.Contains(rgFilters, baseName(pre)) {
		return nil
	}

	return deny(famParse, "rg --pre runs %s on every file it searches; use a decompressor such as zcat, or run the program on the files you name", pre)
}

// rgArgs returns the arguments of an rg command after those in its config
// file, and blocks an rg --pre that runs a program on every file.
func (c *checker) rgArgs(cmd *command, st *state) ([]field, error) {
	args, err := c.rgConfig(cmd, st)
	if err != nil {
		return nil, err
	}

	args = append(args, cmd.args[1:]...)

	return args, rgPre(args)
}

// rgConfig returns the arguments rg reads from the file RIPGREP_CONFIG_PATH
// names, one per line, skipping # comments (rg(1): CONFIGURATION FILES).
// A file the command sets but the guard cannot read is blocked.
func (c *checker) rgConfig(cmd *command, st *state) ([]field, error) {
	p, set := cmd.env["RIPGREP_CONFIG_PATH"]
	if !set {
		p, set = st.vars["RIPGREP_CONFIG_PATH"]
	}

	text, known := "", false

	switch {
	case set && p == "":
	case set:
		s := c.readStream(absPath(cmd.dir, p), st)
		if !s.known {
			return nil, deny(famParse, "cannot read the ripgrep config file %s that RIPGREP_CONFIG_PATH names", p)
		}

		text, known = s.text, true
	default:
		if p := c.getenv("RIPGREP_CONFIG_PATH"); p != "" {
			text, known = readSmall(absPath(cmd.dir, p))
		}
	}

	if !known {
		return nil, nil
	}

	var out []field

	for line := range strings.SplitSeq(text, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, field{s: line})
		}
	}

	return out, nil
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
	case filepath.Base(parent) == ".git" && filepath.Base(p) == "refs", strings.Contains(filepath.ToSlash(p)+"/", "/.git/objects/"):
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
			if hit == "" {
				return c.unfinished(scan.verb, root)
			}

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
	case "rm", "rmdir", "unlink", "tee":
		return operandStrings(args, optSpec{})
	case "shred", "truncate", "touch", "sudoedit":
		return operandStrings(args, writerOptions[name])
	case "mv":
		// mv removes its sources and writes into a directory as cp does.
		return append(operandStrings(args, optSpec{short: "St", long: []string{"--suffix", "--target-directory"}}), copyTargets(cmd.dir, args)...)
	case "chmod", "chown", "chgrp", "chflags", "setfacl", "xattr":
		ops := operandStrings(args, optSpec{})
		if name == "chmod" && slices.ContainsFunc(args, func(a field) bool { return chmodMode.MatchString(a.s) }) {
			return ops
		}

		if len(ops) > 0 {
			ops = ops[1:]
		}

		return ops
	case "cp", "install", "ln", "scp", "ditto":
		return copyTargets(cmd.dir, args)
	case "rsync":
		return append(copyTargets(cmd.dir, args), rsyncWrites(args)...)
	case "sed":
		out := sedWrites(args)
		if isInPlace(name, cmd) {
			files := inPlaceTargets(name, args)
			out = slices.Concat(out, files, sedBackups(args, files))
		}

		return out
	case "perl":
		if isInPlace(name, cmd) {
			return inPlaceTargets(name, args)
		}
	case "find":
		return findWrites(args)
	case "tar", "gtar", "bsdtar":
		// GNU tar also writes the files --index-file, -g, and --volno-file
		// name (GNU tar manual, Option Summary).
		a := parseArgs(tarArgs(args), tarValues)
		out := vals(a.values("--index-file", "-g", "--listed-incremental", "--volno-file"))

		if !tarExtracts(args, a) {
			out = append(out, vals(a.values("-f", "--file"))...)
		}

		return out
	case "tree":
		return vals(parseArgs(args, optSpec{short: "oILPH", long: []string{"--filelimit", "--timefmt", "--charset"}}).values("-o"))
	case "gh":
		return ghWrites(args)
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
	}

	return nil
}

// goBuild lists the go build and go install options that take a value.
var goBuild = optSpec{single: true, long: []string{
	"-o", "-C", "-p", "-asmflags", "-buildmode", "-buildvcs", "-compiler", "-gccgoflags", "-gcflags", "-installsuffix",
	"-ldflags", "-mod", "-modfile", "-overlay", "-pgo", "-pkgdir", "-tags", "-toolexec", "-covermode", "-coverpkg",
}}

// goTargets lists the binaries go build -o and go install write. go install
// writes to GOBIN, or else GOPATH/bin, each binary named after the last
// element of its package's import path that is not a major version, or
// after the first file of a package given as .go files (go1.27.5,
// src/cmd/go/internal/load/pkg.go:1347 and 1753-1780).
func (c *checker) goTargets(name string, cmd *command, st *state) ([]string, error) {
	if name != "go" {
		return nil, nil
	}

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
			return nil, nil
		}

		if !strings.HasSuffix(o, "/") && !isDir(absPath(cmd.dir, o)) {
			return []string{o}, nil
		}

		dir = o
	case "install":
		dir = cmd.env["GOBIN"]
		if dir == "" {
			dir = filepath.Join(cmd.env["GOPATH"], "bin")
		}
	default:
		return nil, nil
	}

	var out []string

	for _, p := range pkgs {
		names, err := c.goBinaries(p, cmd, st)
		if err != nil {
			return nil, err
		}

		for _, n := range names {
			out = append(out, filepath.Join(dir, n))
		}
	}

	return out, nil
}

// goBinaries lists the names of the binaries go builds for a package
// argument. A pattern with ... builds every main package under it (go help
// packages); of those it lists the ones named as the guard is.
func (c *checker) goBinaries(pkg string, cmd *command, st *state) ([]string, error) {
	pkg, _, _ = strings.Cut(pkg, "@")

	if strings.HasSuffix(pkg, ".go") {
		return []string{strings.TrimSuffix(path.Base(pkg), ".go")}, nil
	}

	pattern := strings.Contains(pkg, "...")
	if pkg != "." && pkg != ".." && !strings.HasPrefix(pkg, "./") && !strings.HasPrefix(pkg, "../") && !filepath.IsAbs(pkg) {
		if pattern {
			return nil, deny(famSelf, "go %s may install a binary named as the guard is; name the packages, or ask the user", pkg)
		}

		return []string{goExecName(pkg)}, nil
	}

	dir := absPath(cmd.dir, strings.TrimSuffix(strings.TrimSuffix(pkg, "..."), "/"))
	if dir == "" {
		return []string{path.Base(pkg)}, nil
	}

	mod, root := c.goModule(dir, st)
	if !pattern {
		return []string{goExecName(goImportPath(mod, root, dir))}, nil
	}

	var names []string

	queue := []string{dir}
	for len(queue) > 0 {
		if c.budget <= 0 {
			return nil, c.unfinished("go "+pkg, pkg)
		}

		d := queue[0]
		queue = queue[1:]

		if n := goExecName(goImportPath(mod, root, d)); slices.ContainsFunc(c.guardNames(), func(g string) bool { return fold(n) == g }) {
			names = append(names, n)
		}

		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}

		for _, e := range entries {
			c.budget--

			sub := filepath.Join(d, e.Name())
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !strings.HasPrefix(e.Name(), "_") &&
				e.Name() != "vendor" && e.Name() != "testdata" && !exists(filepath.Join(sub, "go.mod")) {
				queue = append(queue, sub)
			}
		}
	}

	return names, nil
}

// guardNames are the names, as the file system compares them, a binary
// that replaces the guard has.
func (c *checker) guardNames() []string {
	out := []string{"agent-guard"}
	for _, g := range c.guard {
		out = append(out, fold(filepath.Base(g)))
	}

	return out
}

// goModule returns the path and folder of the module that holds dir: the
// one go mod init names in this command, or the go.mod above dir.
func (c *checker) goModule(dir string, st *state) (string, string) {
	for d := dir; ; d = filepath.Dir(d) {
		if m, ok := c.goModules[d]; ok {
			return m, d
		}

		if s := c.readStream(filepath.Join(d, "go.mod"), st); s.known {
			for line := range strings.SplitSeq(s.text, "\n") {
				if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module"); ok && rest != "" && (rest[0] == ' ' || rest[0] == '\t') {
					rest, _, _ = strings.Cut(rest, "//")

					return strings.Trim(strings.TrimSpace(rest), `"`), d
				}
			}
		}

		if filepath.Dir(d) == d {
			return "", ""
		}
	}
}

// goImportPath is the import path of the package in dir, in the module mod
// at root, or dir's name outside a module.
func goImportPath(mod, root, dir string) string {
	if mod == "" {
		return filepath.Base(dir)
	}

	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == "." {
		return mod
	}

	return mod + "/" + filepath.ToSlash(rel)
}

// goExecName names a binary after an import path, skipping a last element
// such as v2 that is a major version (pkg.go:1347, isVersionElement).
func goExecName(importPath string) string {
	elem := path.Base(importPath)
	if elem != importPath && len(elem) > 1 && elem[0] == 'v' && elem != "v0" && elem != "v1" && elem[1] != '0' &&
		strings.Trim(elem[1:], "0123456789") == "" {
		return path.Base(path.Dir(importPath))
	}

	return elem
}

// chmodMode matches a symbolic mode that starts with a dash, such as -x.
var chmodMode = regexp.MustCompile(`^-[rwxXst]+$`)

func operandStrings(args []field, spec optSpec) []string {
	return strs(parseArgs(args, spec).pos)
}

// copyTargets lists the paths a copy, move, or link writes. Into a
// directory, it writes each source's name there, not the directory itself.
// copySpec tells the values of the options of cp, mv, ln, install, rsync,
// scp, and ditto from their operands.
var copySpec = optSpec{short: "tSmogB", long: []string{"--target-directory", "--suffix", "--mode", "--owner", "--group", "--exclude", "--include", "--filter", "--rsh"}}

func copyTargets(dir string, args []field) []string {
	a := parseArgs(args, copySpec)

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
		default:
			ops = append(ops, a)
		}
	}

	if !scripted && len(ops) > 0 {
		ops = ops[1:]
	}

	return ops
}

// fileChecks checks what a program does to files besides reading them, and
// remembers what it changes that later reads depend on.
func (c *checker) fileChecks(name string, cmd *command, st *state) error {
	if err := c.shellPatch(name, cmd); err != nil {
		return err
	}

	if err := c.optionCommands(name, cmd, st); err != nil {
		return err
	}

	if err := c.hookInstallers(name, cmd, st); err != nil {
		return err
	}

	if err := c.protectedWrites(name, cmd, st); err != nil {
		return err
	}

	c.fileEffects(name, cmd)

	return nil
}

// protectedWrites blocks writes to the hooks, settings, and binary that
// enforce the guard. A program writeTargets knows writes the paths it
// lists; any other program that names a protected path, as an operand, an
// option value, or a string in its code, may write it, unless it only reads.
func (c *checker) protectedWrites(name string, cmd *command, st *state) error {
	built, err := c.goTargets(name, cmd, st)
	if err != nil {
		return err
	}

	targets := slices.Concat(writeTargets(name, cmd), c.patchTargets(name, cmd, st), built)
	for _, t := range targets {
		if t == "" || isUnresolved(t) {
			continue
		}

		p := absPath(cmd.dir, t)
		c.noteWrite(p)

		if what := c.protected(p); what != "" {
			return deny(famSelf, "%s writes %s (%s)", name, t, what)
		}

		if err := c.hookWrite(name, cmd, st, t, p); err != nil {
			return err
		}
	}

	if slices.Contains(pathReaders, name) || exactWriter(name, cmd) {
		return nil
	}

	for _, t := range namedPaths(name, cmd) {
		p := absPath(cmd.dir, t)
		c.noteWrite(p)

		if what := c.protected(p); what != "" {
			return deny(famSelf, "%s can write %s (%s); read it with cat, grep, or jq, or ask the user to change it", name, t, what)
		}

		if tree, md := hookTree(p); tree && (md || isDir(p) || filepath.Ext(p) == "") {
			return deny(famSelf, "%s can write %s in Claude Code's agents, commands, or skills, whose files can declare hooks the guard cannot read; use the Write or Edit tool, or ask the user", name, t)
		}
	}

	return nil
}

// noteWrite remembers a write to an ignore file, or of a .git, which makes
// a folder a repository: recursive reads later in the command are judged
// without the ignore files on disk.
func (c *checker) noteWrite(p string) {
	base := fold(filepath.Base(p))
	if slices.Contains(ignoreNames[:], base) || base == ".git" {
		c.ignoresChanged = true
	}
}

// treeChangers are the git subcommands that change files in the working
// tree, a .gitignore among them, or make a repository.
var treeChangers = []string{
	"checkout", "switch", "restore", "reset", "merge", "pull", "rebase", "cherry-pick", "revert", "am", "apply",
	"rm", "mv", "clone", "init", "read-tree", "checkout-index", "stash", "worktree", "submodule",
}

// fileEffects remembers the symlinks a command makes, the ignore files and
// repositories git may change, and the module go mod init names.
func (c *checker) fileEffects(name string, cmd *command) {
	switch name {
	case "ln":
		c.trackLinks(cmd)
	case "git":
		a := parseArgs(cmd.args[1:], optSpec{short: "Cc", long: []string{"--git-dir", "--work-tree", "--namespace", "--config-env"}})
		if slices.Contains(treeChangers, a.operand(0)) {
			c.ignoresChanged = true
		}
	case "go":
		a := parseArgs(cmd.args[1:], goBuild)
		if a.operand(0) == "mod" && a.operand(1) == "init" && cmd.dir != "" {
			c.goModules[cmd.dir] = a.operand(2)
		}
	}
}

// trackLinks remembers the symlinks ln -s makes. A relative target is
// taken from the link's folder.
func (c *checker) trackLinks(cmd *command) {
	a := parseArgs(cmd.args[1:], optSpec{short: "tS", long: []string{"--target-directory", "--suffix"}})
	if !a.has("-s", "--symbolic") || cmd.dir == "" {
		return
	}

	sources := strs(a.pos)
	if _, toDir := a.value("-t", "--target-directory"); !toDir && len(sources) > 1 {
		sources = sources[:len(sources)-1]
	}

	for i, dest := range copyTargets(cmd.dir, cmd.args[1:]) {
		if i >= len(sources) || isUnresolved(dest) || isUnresolved(sources[i]) {
			continue
		}

		link := absPath(cmd.dir, dest)
		target := sources[i]

		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(link), target)
		}

		c.links[link] = filepath.Clean(c.homePath(target))
		clear(c.real)
	}
}

// pathReaders are programs that only read, list, or test the paths they
// are given: none has an option that writes a file.
var pathReaders = []string{
	// POSIX cat, head, tail, wc, cmp, and diff print or compare; none has
	// an output-file option.
	"cat", "head", "tail", "wc", "cmp", "diff",
	// grep and rg print matches and have no output-file option; rg --pre is
	// checked with the recursive reads.
	"grep", "egrep", "fgrep", "rg",
	// jq prints JSON; --from-file, --slurpfile, and --rawfile read.
	"jq",
	// These list, describe, or test paths.
	"ls", "stat", "du", "realpath", "readlink", "basename", "dirname", "test", "[", "[[",
	// Shell builtins that print, look up names, or change the directory.
	"echo", "printf", "type", "which", "cd", "pushd", "popd",
	// mkdir only makes directories that do not exist yet.
	"mkdir",
	// Checksum tools print digests.
	"md5", "md5sum", "shasum", "sha1sum", "sha256sum", "sha512sum", "cksum",
}

// exactWriter reports whether writeTargets lists every path a program
// writes, so its other paths are reads: the file tools, copies, find, git,
// gh, a tar that does not extract, tree, fd without -x, and the shells and
// builtins whose code the guard checks as commands. ln and cp -l or -s are
// not: a later write through the link they make changes its source.
func exactWriter(name string, cmd *command) bool {
	switch name {
	case "rm", "rmdir", "unlink", "shred", "truncate", "touch", "sudoedit", "tee", "mv", "chmod", "chown", "chgrp",
		"chflags", "setfacl", "xattr", "install", "rsync", "scp", "ditto", "sed", "dd", "find", "git", "gh",
		"tree", "eval", "source", ".", "trap", "alias", "watch":
		return true
	case "cp":
		return !slices.ContainsFunc(cmd.args[1:], func(a field) bool {
			return a.s == "--link" || a.s == "--symbolic-link" ||
				len(a.s) > 1 && a.s[0] == '-' && a.s[1] != '-' && strings.ContainsAny(a.s[1:], "ls")
		})
	case "tar", "gtar", "bsdtar":
		return !tarExtracts(cmd.args[1:], parseArgs(cmd.args[1:], optSpec{short: "fCTXbHL"}))
	case "fd", "fdfind":
		return !slices.ContainsFunc(cmd.args[1:], func(a field) bool {
			return a.s == "-x" || a.s == "-X" || a.s == "--exec" || a.s == "--exec-batch"
		})
	}

	return isShell(name)
}

// namedPaths lists the strings in a command that may name a file: its
// operands, the values of its options, the rest of each short-option
// cluster, and the string literals in its code. URLs and the values of
// exclude and ignore options are left out.
func namedPaths(name string, cmd *command) []string {
	var out []string

	for _, a := range cmd.args[1:] {
		out = append(out, wordPaths(a.s)...)
	}

	if isInterpreter(name) && cmd.stdin != nil && cmd.stdin.known {
		out = append(out, codePaths(cmd.stdin.text)...)
	}

	return slices.DeleteFunc(out, func(p string) bool { return p == "" || isUnresolved(p) || strings.Contains(p, "://") })
}

func wordPaths(s string) []string {
	out := codePaths(s)

	switch {
	case strings.HasPrefix(s, "--"):
		flag, value, ok := strings.Cut(s, "=")
		if ok && !strings.Contains(flag, "exclude") && !strings.Contains(flag, "ignore") {
			out = append(out, operandCandidates(value)...)
		}
	case strings.HasPrefix(s, "-"):
		for i := 2; i < len(s); i++ {
			out = append(out, operandCandidates(s[i:])...)
		}
	default:
		out = append(out, operandCandidates(s)...)
	}

	return out
}

// codePaths lists the string literals in code, without the mode prefix of
// a Perl or shell-style open such as ">file".
func codePaths(code string) []string {
	var out []string
	for _, m := range quotedText.FindAllStringSubmatch(code, -1) {
		out = append(out, strings.TrimLeft(m[1]+m[2], "<>+|& "))
	}

	return out
}

// sedWrites lists the files sed scripts write with the w and W commands
// and the w flag of s, which take the rest of the line as a file name. Of
// a script the guard cannot follow, the rest of the line after each w or W
// counts.
func sedWrites(args []field) []string {
	a := parseArgs(args, sedValues)

	scripts := vals(a.values("-e", "--expression"))
	if len(scripts) == 0 && !a.has("-f", "--file") && len(a.pos) > 0 {
		scripts = []string{a.pos[0].s}
	}

	script := strings.Join(scripts, "\n")
	if sc := parseSed(script); !sc.unread {
		return sc.writes
	}

	var out []string

	for line := range strings.SplitSeq(script, "\n") {
		for i := range len(line) {
			if line[i] == 'w' || line[i] == 'W' {
				out = append(out, strings.TrimSpace(line[i+1:]))
			}
		}
	}

	return out
}

// findWrites lists the paths find writes: its roots with -delete, and the
// files -fprint, -fprint0, -fprintf, and -fls write.
func findWrites(args []field) []string {
	e := parseFind(args)

	var out []string
	if e.delete {
		out = append(out, e.roots...)
	}

	for i, a := range args {
		if (a.s == "-fprint" || a.s == "-fprint0" || a.s == "-fprintf" || a.s == "-fls") && i+1 < len(args) {
			out = append(out, args[i+1].s)
		}
	}

	return out
}

// tarExtracts reports whether tar extracts files, writing them.
func tarExtracts(args []field, a argv) bool {
	if len(args) > 0 && !strings.HasPrefix(args[0].s, "-") && strings.ContainsAny(args[0].s, "x") {
		return true
	}

	return a.has("-x", "--extract", "--get")
}

// ghWrites lists the files gh release download and gh run download write,
// and the folder gh repo clone and gh gist clone fill: the one named after
// the repository or gist, or the one given.
func ghWrites(args []field) []string {
	a := parseArgs(args, optSpec{short: "RDOpAnu", long: []string{"--repo", "--dir", "--output", "--pattern", "--archive", "--name", "--upstream-remote-name"}})

	switch {
	case a.operand(1) == "download":
		return vals(a.values("-D", "--dir", "-O", "--output"))
	case (a.operand(0) == "repo" || a.operand(0) == "gist") && a.operand(1) == "clone" && len(a.pos) > 2:
		if len(a.pos) > 3 && (a.dashdash < 0 || a.dashdash > 3) {
			return []string{a.pos[3].s}
		}

		return []string{path.Base(strings.TrimSuffix(a.pos[2].s, ".git"))}
	}

	return nil
}

// rsyncWrites lists the folders and files rsync writes besides its
// destination: backups, temporary and partial files, a log, and a batch
// with its script (rsync(1)). A relative --backup-dir, --temp-dir, or
// --partial-dir is taken from the destination as well.
func rsyncWrites(args []field) []string {
	a := parseArgs(args, optionSpecs["rsync"])

	dest := ""
	if len(a.pos) > 0 {
		dest = a.pos[len(a.pos)-1].s
	}

	var out []string

	for _, f := range a.values("--backup-dir", "--temp-dir", "-T", "--partial-dir") {
		out = append(out, f.value)
		if !filepath.IsAbs(f.value) && dest != "" {
			out = append(out, filepath.Join(dest, f.value))
		}
	}

	for _, f := range a.values("--log-file", "--write-batch", "--only-write-batch") {
		out = append(out, f.value)
		if f.name != "--log-file" {
			out = append(out, f.value+".sh")
		}
	}

	return out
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

// writerOptions are the options that take a value, by program, of the
// programs whose operands are the files they write: GNU coreutils shred,
// truncate, and touch (coreutils manual), macOS touch -A and truncate, and
// sudo(8). rm, rmdir, unlink, and tee take none.
var writerOptions = map[string]optSpec{
	"shred":    {short: "ns", long: []string{"--iterations", "--size", "--random-source"}},
	"truncate": {short: "sr", long: []string{"--size", "--reference"}},
	"touch":    {short: "Ardt", long: []string{"--reference", "--date"}},
	"sudoedit": {short: "CDghpRrtTUu", long: []string{
		"--close-from", "--chdir", "--group", "--host", "--prompt", "--chroot", "--role", "--type", "--command-timeout",
		"--other-user", "--user",
	}},
}

// patchTargets lists the files that patch, git apply, and git am change:
// the paths named in the diff they read from a file or standard input.
func (c *checker) patchTargets(name string, cmd *command, st *state) []string {
	var files []string

	switch name {
	case "patch", "gpatch":
		a := parseArgs(cmd.args[1:], optSpec{short: "pioBdDFrVYzg", long: []string{
			"--input", "--output", "--prefix", "--directory", "--ifdef", "--fuzz", "--strip", "--reject-file",
			"--version-control", "--basename-prefix", "--suffix", "--get", "--quoting-style",
		}})
		files = vals(a.values("-i", "--input"))
		if len(files) == 0 && len(a.pos) > 1 {
			files = []string{a.pos[1].s}
		}
	case "git":
		a := parseArgs(cmd.args[1:], optSpec{short: "Cc", long: []string{"--git-dir", "--work-tree", "--namespace", "--config-env"}})
		if sub := a.operand(0); sub != "apply" && sub != "am" {
			return nil
		}

		ops := parseArgs(a.pos[1:], optSpec{short: "pC", long: []string{"--directory", "--exclude", "--include", "--whitespace", "--build-fake-ancestor"}})
		files = strs(ops.pos)
	default:
		return nil
	}

	var texts []string

	for _, f := range files {
		if s := c.readStream(absPath(cmd.dir, f), st); s.known {
			texts = append(texts, s.text)
		}
	}

	if len(files) == 0 && cmd.stdin != nil && cmd.stdin.known {
		texts = append(texts, cmd.stdin.text)
	}

	var out []string
	for _, t := range texts {
		out = append(out, diffPaths(t)...)
	}

	return out
}

// diffPaths lists the paths a unified or git diff changes, as written and
// without the a/ or b/ prefix patch -p1 strips.
func diffPaths(text string) []string {
	var out []string

	for line := range strings.SplitSeq(text, "\n") {
		var p string

		switch {
		case strings.HasPrefix(line, "+++ "), strings.HasPrefix(line, "--- "):
			p, _, _ = strings.Cut(line[4:], "\t")
		case strings.HasPrefix(line, "rename to "), strings.HasPrefix(line, "copy to "):
			_, p, _ = strings.Cut(line, " to ")
		case strings.HasPrefix(line, "diff --git "):
			out = append(out, strings.Fields(line)[2:]...)
		case strings.HasPrefix(line, "Index: "):
			p = line[len("Index: "):]
		}

		if p = strings.Trim(strings.TrimSpace(p), `"`); p != "" && p != "/dev/null" {
			out = append(out, p)
		}
	}

	stripped := make([]string, 0, len(out))
	for _, p := range out {
		if _, rest, ok := strings.Cut(strings.Trim(p, `"`), "/"); ok {
			stripped = append(stripped, rest)
		}
	}

	return append(out, stripped...)
}

// patchMarkers start the lines of a Codex patch that name a file: the
// apply_patch grammar in codex-rs/apply-patch/src/parser.rs (rust-v0.177.4)
// trims each line and takes the rest of the line as the path.
var patchMarkers = []string{"*** Add File: ", "*** Update File: ", "*** Delete File: ", "*** Move to: "}

// applyPatch checks the files a Codex apply_patch call changes, which it
// takes from dir.
func (c *checker) applyPatch(dir, patch string) error {
	paths, added := c.patchFiles(dir, patch)
	if len(paths) == 0 {
		return deny(famParse, "cannot read the files apply_patch changes; the patch names none")
	}

	if err := c.fileTool("apply_patch", paths, ""); err != nil {
		return err
	}

	for _, p := range paths {
		if err := c.patchHooks(absPath(c.cwd, c.homePath(p)), added[p]); err != nil {
			return err
		}
	}

	return nil
}

// patchFiles returns the files a patch names, in order, and the lines it
// adds to each; a move adds the file's frontmatter to its new name.
func (c *checker) patchFiles(dir, patch string) ([]string, map[string]string) {
	var paths []string

	added := map[string]string{}

	for line := range strings.SplitSeq(patch, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "+"); ok && len(paths) > 0 {
			added[paths[len(paths)-1]] += rest + "\n"
		}

		for _, m := range patchMarkers {
			p, ok := strings.CutPrefix(line, m)
			if !ok {
				continue
			}

			if !filepath.IsAbs(p) && dir != c.cwd {
				p = filepath.Join(dir, p)
			}

			if m == "*** Move to: " && len(paths) > 0 {
				from := paths[len(paths)-1]
				text, _ := readSmall(absPath(c.cwd, c.homePath(from)))
				added[p] += added[from] + frontmatter(text)
			}

			paths = append(paths, p)
		}
	}

	return paths, added
}

// shellPatch checks the files Codex's apply_patch program changes when a
// shell command runs it. Codex puts apply_patch and applypatch on the
// shell's PATH, and codex --codex-run-as-apply-patch does the same; each
// takes the patch as its one argument or on standard input (codex-rs at
// rust-v0.177.4: arg0/src/lib.rs:26-27 and 126,
// apply-patch/src/standalone_executable.rs:16-38).
func (c *checker) shellPatch(name string, cmd *command) error {
	args := cmd.args[1:]

	switch {
	case name == "apply_patch" || name == "applypatch":
	case name == "codex" && len(args) > 1 && args[0].s == "--codex-run-as-apply-patch":
		args = args[1:]
	default:
		return nil
	}

	text := ""

	switch {
	case len(args) > 0 && !isUnresolved(args[0].s):
		text = args[0].s
	case len(args) == 0 && cmd.stdin != nil && cmd.stdin.known:
		text = cmd.stdin.text
	default:
		return deny(famParse, "cannot read the patch %s applies; pass it as text the guard can read", name)
	}

	if cmd.dir == "" {
		return deny(famParse, "cannot read the folder %s runs in", name)
	}

	return c.applyPatch(cmd.dir, text)
}
