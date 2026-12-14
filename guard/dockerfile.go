package guard

import (
	"cmp"
	"encoding/json/v2"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// buildSpec lists the value options of docker buildx build, which docker
// build, docker image build, and docker builder build are aliases of
// (docker buildx build --help at buildx v0.37.1).
var buildSpec = optSpec{short: "oft", long: []string{
	"--add-host", "--allow", "--annotation", "--attest", "--build-arg", "--build-context", "--builder", "--cache-from",
	"--cache-to", "--call", "--cgroup-parent", "--file", "--iidfile", "--label", "--metadata-file", "--network",
	"--no-cache-filter", "--output", "--platform", "--policy", "--progress", "--provenance", "--resource", "--sbom",
	"--secret", "--shm-size", "--ssh", "--tag", "--target", "--ulimit",
}}

// buildArgs returns the arguments of an image build after its subcommand
// words: docker build, buildx build (or b), image build, and builder build.
func buildArgs(rest []field) ([]field, bool) {
	switch {
	case len(rest) == 0:
		return nil, false
	case rest[0].s == "build":
		return rest[1:], true
	case rest[0].s != "buildx" && rest[0].s != "image" && rest[0].s != "builder":
		return nil, false
	}

	i := slices.IndexFunc(rest[1:], func(f field) bool { return !strings.HasPrefix(f.s, "-") })
	if i < 0 {
		return nil, false
	}

	if w := rest[1+i].s; w == "build" || w == "b" && rest[0].s == "buildx" {
		return rest[2+i:], true
	}

	return nil, false
}

// imageBuild blocks an image build that puts a secret file where a RUN
// step or the image can print it: one a COPY or ADD names, a folder
// holding one that .dockerignore leaves in, a RUN --mount bind of either,
// or a --secret src (Dockerfile reference, "COPY", "ADD", "RUN --mount";
// "Build context" and "Build secrets" in Docker's build docs).
func (c *checker) imageBuild(name string, args []field, cmd *command, st *state) error {
	a := parseArgs(args, buildSpec)

	for _, s := range a.values("--secret") {
		kv := mountOptions(s.value)
		if src := cmp.Or(kv["src"], kv["source"]); src != "" && c.isSecret(absPath(cmd.dir, src)) {
			return deny(famSecrets, "%s build --secret hands the secret file %s to the build's RUN steps; ask the user", name, src)
		}
	}

	ctx := "."
	if len(a.pos) > 0 {
		ctx = a.pos[len(a.pos)-1].s
	}

	b, err := buildContexts(name, ctx, a, cmd.dir)
	if err != nil {
		return err
	}

	file, named := a.value("-f", "--file")

	switch {
	case named && file != "-":
		file = absPath(cmd.dir, file)
	case named || ctx == "-":
		file = "-"
	case b.contexts[""] != "":
		file = filepath.Join(b.contexts[""], "Dockerfile")
		if !exists(file) && exists(filepath.Join(b.contexts[""], "Containerfile")) {
			file = filepath.Join(b.contexts[""], "Containerfile")
		}
	}

	text, ok := "", true

	switch {
	case file == "-" && cmd.stdin != nil:
		text, ok = cmd.stdin.text, cmd.stdin.known
	case file != "" && file != "-":
		s := c.readStream(file, st)
		text, ok = s.text, s.known || !c.wrote(file, st)
	}

	if !ok || isUnresolved(text) {
		return deny(famSecrets, "cannot read the Dockerfile %s build runs", name)
	}

	b.ignore = c.dockerIgnore(file, b.contexts[""], st)

	return c.buildSecret(b, text, cmd.dir)
}

// build is what an image build copies from: its contexts by name, "" for
// the main one, and the .dockerignore patterns of the main one.
type build struct {
	name     string
	contexts map[string]string
	ignore   []string
}

// buildContexts returns the local folders a build copies from: its
// context, unless it is stdin or fetched, and each --build-context
// name=path (docker buildx build --help).
func buildContexts(name, ctx string, a argv, dir string) (*build, error) {
	b := &build{name: name, contexts: map[string]string{}}

	if isUnresolved(ctx) {
		return nil, deny(famSecrets, "cannot read the build context of %s build", name)
	}

	if ctx != "-" && !remoteContext(ctx) {
		b.contexts[""] = absPath(dir, ctx)
	}

	for _, v := range a.values("--build-context") {
		k, src, _ := strings.Cut(v.value, "=")
		if isUnresolved(src) {
			return nil, deny(famSecrets, "cannot read the build context %s of %s build", k, name)
		}

		if !remoteContext(src) && !strings.HasPrefix(src, "target:") {
			b.contexts[k] = absPath(dir, src)
		}
	}

	return b, nil
}

// remoteContext reports whether a build context is fetched, not a local
// folder (docker buildx build --help: PATH | URL | -).
func remoteContext(s string) bool {
	return strings.Contains(s, "://") || strings.HasPrefix(s, "git@")
}

// mountOptions splits key=value,key=value options, as --mount and --secret
// take them.
func mountOptions(s string) map[string]string {
	out := map[string]string{}

	for kv := range strings.SplitSeq(s, ",") {
		k, v, _ := strings.Cut(kv, "=")
		out[strings.TrimSpace(k)] = v
	}

	return out
}

// dockerIgnore returns the patterns of the ignore file the build reads: the
// Dockerfile's own <name>.dockerignore, else the context's .dockerignore.
// An ignore file this command wrote without known text counts as none.
func (c *checker) dockerIgnore(file, ctx string, st *state) []string {
	var text string

	for _, p := range []string{file + ".dockerignore", filepath.Join(ctx, ".dockerignore")} {
		if file == "-" && p == file+".dockerignore" || ctx == "" && p == filepath.Join(ctx, ".dockerignore") {
			continue
		}

		if s := c.readStream(p, st); s.known || exists(p) {
			text = s.text

			break
		}
	}

	var out []string

	for line := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}

		neg := strings.HasPrefix(strings.TrimSpace(line), "!")
		p := strings.TrimPrefix(strings.TrimSpace(line), "!")
		p = strings.Trim(filepath.ToSlash(filepath.Clean(strings.TrimSpace(p))), "/")

		if p == "" || p == "." {
			continue
		}

		if neg {
			p = "!" + p
		}

		out = append(out, p)
	}

	return out
}

// dockerIgnored reports whether the last .dockerignore pattern that
// matches rel, or a folder above it, excludes it (moby/patternmatcher
// MatchesOrParentMatches).
func dockerIgnored(patterns []string, rel string) bool {
	out := false

	for _, p := range patterns {
		pat, neg := strings.CutPrefix(p, "!")
		segs := strings.Split(rel, "/")

		for i := len(segs); i > 0; i-- {
			if globSegs(strings.Split(pat, "/"), segs[:i]) {
				out = !neg

				break
			}
		}
	}

	return out
}

// globSegs matches path segments against pattern segments, where ** stands
// for any number of segments.
func globSegs(pat, name []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			for i := 0; i <= len(name); i++ {
				if globSegs(pat[1:], name[i:]) {
					return true
				}
			}

			return false
		}

		if len(name) == 0 {
			return false
		}

		if ok, err := path.Match(pat[0], name[0]); err != nil || !ok {
			return false
		}

		pat, name = pat[1:], name[1:]
	}

	return len(name) == 0
}

// directive matches a parser directive at the top of a Dockerfile; escape
// changes the escape character (Dockerfile reference, "Parser directives").
var directive = regexp.MustCompile(`^#\s*([A-Za-z]+)\s*=\s*(\S*)\s*$`)

// buildSecret blocks a COPY, ADD, or RUN --mount bind that takes a secret
// file from a local build context.
func (c *checker) buildSecret(b *build, text, dir string) error {
	for _, step := range dockerSteps(text) {
		words := strings.Fields(step)
		if len(words) == 0 {
			continue
		}

		// Flags come first, as --name=value (Dockerfile reference).
		flags := words[1:]
		n := slices.IndexFunc(flags, func(w string) bool { return !strings.HasPrefix(w, "--") })
		if n < 0 {
			n = len(flags)
		}

		var err error

		switch strings.ToUpper(words[0]) {
		case "RUN":
			err = c.runMounts(b, flags[:n], dir)
		case "COPY", "ADD":
			err = c.copySources(b, flags[:n], flags[n:], dir)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

// runMounts checks the bind mounts of a RUN step, which take the build
// context unless from names another (Dockerfile reference, "RUN --mount").
func (c *checker) runMounts(b *build, flags []string, dir string) error {
	for _, f := range flags {
		v, ok := strings.CutPrefix(f, "--mount=")
		if !ok {
			continue
		}

		kv := mountOptions(v)
		if t := kv["type"]; t != "" && t != "bind" {
			continue
		}

		if err := c.contextSecret(b, kv["from"], cmp.Or(kv["source"], kv["src"]), dir); err != nil {
			return err
		}
	}

	return nil
}

// copySources checks the sources of a COPY or ADD: every argument but the
// destination, in shell or JSON form, taken from the build context unless
// --from names another. A here-document or a URL copies no local file.
func (c *checker) copySources(b *build, flags, args []string, dir string) error {
	from := ""

	for _, f := range flags {
		if v, ok := strings.CutPrefix(f, "--from="); ok {
			from = v
		}
	}

	if rest := strings.Join(args, " "); strings.HasPrefix(rest, "[") {
		if err := json.Unmarshal([]byte(rest), &args); err != nil {
			return deny(famSecrets, "cannot read the sources of %s in the Dockerfile %s build runs", rest, b.name)
		}
	}

	for _, s := range args[:max(0, len(args)-1)] {
		if strings.HasPrefix(s, "<<") || remoteContext(s) {
			continue
		}

		if err := c.contextSecret(b, from, s, dir); err != nil {
			return err
		}
	}

	return nil
}

// dockerSteps splits a Dockerfile into instructions, with comment lines
// dropped and continued lines joined. The lines of a here-document read as
// instructions too, which may only refuse more.
func dockerSteps(text string) []string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	esc := "\\"

	for _, l := range lines {
		m := directive.FindStringSubmatch(l)
		if m == nil {
			break
		}

		if strings.EqualFold(m[1], "escape") && m[2] != "" {
			esc = m[2]
		}
	}

	var (
		steps []string
		cur   strings.Builder
	)

	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}

		if body, ok := strings.CutSuffix(strings.TrimRight(l, " \t"), esc); ok {
			cur.WriteString(body + " ")

			continue
		}

		cur.WriteString(l)
		steps = append(steps, cur.String())
		cur.Reset()
	}

	return append(steps, cur.String())
}

// contextSecret blocks a source that names or holds a secret file in the
// build context from names: "" for the main one, not a stage or an image.
func (c *checker) contextSecret(b *build, from, src, dir string) error {
	root, ok := b.contexts[from]
	if !ok || root == "" {
		return nil
	}

	if strings.Contains(src, "$") {
		return deny(famSecrets, "cannot read the source %s in the Dockerfile %s build runs", src, b.name)
	}

	full := filepath.Join(root, filepath.Clean("/"+filepath.FromSlash(src)))

	matches := []string{full}
	if strings.ContainsAny(src, "*?[") {
		var err error
		if matches, err = filepath.Glob(full); err != nil {
			return deny(famSecrets, "cannot read the source %s in the Dockerfile %s build runs", src, b.name)
		}
	}

	var ignore []string
	if from == "" {
		ignore = b.ignore
	}

	for _, m := range matches {
		hit, done := c.treeSecret(root, m, ignore)

		switch {
		case !done:
			return deny(famSecrets, "%s build copies %s, too large to check for secret files; ask the user", b.name, displayPath(dir, m))
		case hit != "":
			return deny(famSecrets, "%s build copies the secret file %s into the image, where a RUN step or a container prints it; list it in .dockerignore, or ask the user", b.name, displayPath(dir, hit))
		}
	}

	return nil
}

// treeSecret returns a secret file at p or under it that ignore leaves in
// the context at root. It reports false when the scan budget runs out
// first.
func (c *checker) treeSecret(root, p string, ignore []string) (string, bool) {
	fi, err := os.Stat(p)
	switch {
	case err != nil:
		return "", true
	case fi.IsDir():
		return c.dirSecret(root, p, ignore)
	case !dockerIgnored(ignore, relSlash(root, p)) && c.isSecret(p):
		return p, true
	}

	return "", true
}

// dirSecret walks the folder p for a secret file that ignore leaves in the
// context at root. Below an ignored folder an exception (!) may bring a
// file back, so it walks those too when the ignore file has one.
func (c *checker) dirSecret(root, p string, ignore []string) (string, bool) {
	exceptions := slices.ContainsFunc(ignore, func(s string) bool { return strings.HasPrefix(s, "!") })

	queue := []string{p}
	for len(queue) > 0 {
		if c.budget <= 0 {
			return "", false
		}

		dir := queue[0]
		queue = queue[1:]

		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, e := range entries {
			c.budget--
			full := filepath.Join(dir, e.Name())
			ignored := dockerIgnored(ignore, relSlash(root, full))

			switch {
			case !e.IsDir():
				if !ignored && c.secretPath(full) {
					return full, true
				}
			case e.Name() != ".git" && e.Name() != "node_modules" && (!ignored || exceptions):
				queue = append(queue, full)
			}
		}
	}

	return "", true
}

// relSlash returns p relative to root with forward slashes.
func relSlash(root, p string) string {
	r, err := filepath.Rel(root, p)
	if err != nil {
		return filepath.ToSlash(p)
	}

	return filepath.ToSlash(r)
}
