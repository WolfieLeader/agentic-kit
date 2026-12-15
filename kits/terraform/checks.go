package terraform

import (
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

// LockFile is the dependency lock file of a root module.
const LockFile = ".terraform.lock.hcl"

// Finding is one thing a check or a rule reports.
type Finding struct {
	// Name is the check's id or the rule's name.
	Name string
	// File is the file's path, relative to agentic-kit.yaml.
	File    string
	Line    int
	Message string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s:%d: %s: %s", f.File, f.Line, f.Name, f.Message)
}

// Dir is a directory with configuration files.
type Dir struct {
	// Path is relative to agentic-kit.yaml, "." for its own folder.
	Path string
	// Backend is the type of the directory's backend, "cloud" for a cloud
	// block, or "" when it has none: then it is a module others call.
	Backend string
	// Lock says that the directory's lock file is tracked.
	Lock bool
	// NeedsProviders says that the configuration names a provider or calls
	// a module: init then writes a lock file.
	NeedsProviders bool

	backendFile  string
	backendLine  int
	backendAttrs hcl.Attributes
}

// Scan is what the kit's checks found in a project's files.
type Scan struct {
	Dirs     []*Dir
	Findings []Finding
}

// Configuration reports whether a file is one the engines read as
// configuration.
func Configuration(file string) bool {
	return strings.HasSuffix(file, ".tf") || strings.HasSuffix(file, ".tf.json")
}

// Formatted reports whether a file is one the engine's fmt formats.
func Formatted(file string) bool {
	return strings.HasSuffix(file, ".tf") || strings.HasSuffix(file, ".tfvars") || strings.HasSuffix(file, ".tftest.hcl")
}

// Skipped reports whether the kit leaves a file out: test data of a tool,
// which holds broken files on purpose.
func Skipped(file string) bool {
	return slices.Contains(strings.Split(path.Dir(file), "/"), "testdata")
}

// Inspect runs the kit's checks over the files of the project, paths
// relative to fsys, and lists its directories of configuration.
func (k *Kit) Inspect(fsys fs.FS, files []string, p *Project) (*Scan, error) {
	s := &Scan{}
	dirs := map[string]*Dir{}
	tracked := map[string]bool{}
	parser := hclparse.NewParser()

	for _, file := range files {
		if Skipped(file) {
			continue
		}

		tracked[file] = true

		if err := s.file(fsys, parser, file, dirs); err != nil {
			return nil, err
		}
	}

	for _, name := range slices.Sorted(maps.Keys(dirs)) {
		dir := dirs[name]
		dir.Lock = tracked[path.Join(name, LockFile)]
		s.Dirs = append(s.Dirs, dir)
	}

	for _, dir := range s.Dirs {
		if err := s.root(k, p, fsys, files, dir); err != nil {
			return nil, err
		}
	}

	slices.SortFunc(s.Findings, func(a, b Finding) int {
		return strings.Compare(fmt.Sprintf("%s\x00%09d\x00%s", a.File, a.Line, a.Name), fmt.Sprintf("%s\x00%09d\x00%s", b.File, b.Line, b.Name))
	})

	return s, nil
}

// file runs the checks of one file, and those of its blocks when it is
// configuration, which it adds to the directories.
func (s *Scan) file(fsys fs.FS, parser *hclparse.Parser, file string, dirs map[string]*Dir) error {
	s.stateInGit(file)

	if tofuFile(file) {
		s.add("tofu-files", file, 1, "OpenTofu reads this file and TFLint does not: rename it to "+tfName(file))
	}

	if !Configuration(file) && !strings.HasSuffix(file, ".tfvars") && !strings.HasSuffix(file, ".tftest.hcl") {
		return nil
	}

	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}

	if !strings.HasSuffix(file, ".json") {
		s.suppressions(file, data)
	}

	if !Configuration(file) {
		return nil
	}

	dir := dirs[path.Dir(file)]
	if dir == nil {
		dir = &Dir{Path: path.Dir(file)}
		dirs[dir.Path] = dir
	}

	parse := parser.ParseHCL
	if strings.HasSuffix(file, ".json") {
		parse = parser.ParseJSON
	}

	if parsed, diags := parse(data, file); !s.diagnostics(file, diags) {
		s.config(file, parsed.Body, dir)
	}

	return nil
}

func (s *Scan) add(name, file string, line int, message string) {
	s.Findings = append(s.Findings, Finding{name, file, line, message})
}

// diagnostics adds the errors of the diagnostics as findings, and reports
// whether there were any.
func (s *Scan) diagnostics(file string, diags hcl.Diagnostics) bool {
	for _, d := range diags {
		if d.Severity != hcl.DiagError {
			continue
		}

		line := 1
		if d.Subject != nil {
			line = d.Subject.Start.Line
		}

		s.add("syntax", file, line, d.Summary+": "+d.Detail)
	}

	return diags.HasErrors()
}

func tofuFile(file string) bool {
	for _, ext := range []string{".tofu", ".tofu.json", ".tofutest.hcl", ".tofutest.json"} {
		if strings.HasSuffix(file, ext) {
			return true
		}
	}

	return false
}

func tfName(file string) string {
	base := path.Base(file)
	base = strings.Replace(base, ".tofutest.", ".tftest.", 1)

	return strings.Replace(base, ".tofu", ".tf", 1)
}

// stateInGit finds state, its backups and the engine's working folder among
// the tracked files.
func (s *Scan) stateInGit(file string) {
	base := path.Base(file)

	switch {
	case slices.Contains(strings.Split(path.Dir(file), "/"), ".terraform"):
		s.add("state-in-git", file, 1, "a file of the engine's working folder .terraform is tracked: remove it from git and ignore .terraform/")
	case strings.HasSuffix(base, ".tfstate") || strings.Contains(base, ".tfstate.") && strings.HasSuffix(base, ".backup"):
		s.add("state-in-git", file, 1, "state is tracked, with every secret it holds: remove it from git and its history, rotate what it held, and keep state in a backend")
	}
}

// suppressionComment matches the comments that turn a scanner's finding off
// in place: TFLint's, Trivy's (and tfsec's before it), Checkov's (checkov:, bridgecrew:
// and cortex:skip, common/comment/enum.py:3 at 3.4.15) and KICS's.
var suppressionComment = regexp.MustCompile(`(?i)(tflint-ignore(?:-file)?\b|trivy:ignore|tfsec:ignore|checkov:skip|bridgecrew:skip|cortex:skip|kics-scan\b)`)

// suppressions finds the suppression comments of a file in HCL's native
// syntax. A comment's text is read, not a string's.
func (s *Scan) suppressions(file string, data []byte) {
	tokens, diags := hclsyntax.LexConfig(data, file, hcl.InitialPos)
	if s.diagnostics(file, diags) {
		return
	}

	for _, t := range tokens {
		if t.Type != hclsyntax.TokenComment {
			continue
		}

		if m := suppressionComment.FindString(string(t.Bytes)); m != "" {
			s.add("inline-suppression", file, t.Range.Start.Line,
				"inline "+m+" comment: lift the finding with an exception in the terraform section of agentic-kit.yaml, with its reason")
		}
	}
}

var configSchema = &hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{
	{Type: "terraform"},
	{Type: "module", LabelNames: []string{"name"}},
	{Type: "variable", LabelNames: []string{"name"}},
	{Type: "provider", LabelNames: []string{"name"}},
	{Type: "resource", LabelNames: []string{"type", "name"}},
	{Type: "data", LabelNames: []string{"type", "name"}},
	{Type: "ephemeral", LabelNames: []string{"type", "name"}},
}}

var terraformSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{{Name: "required_version"}},
	Blocks: []hcl.BlockHeaderSchema{
		{Type: "required_providers"},
		{Type: "backend", LabelNames: []string{"type"}},
		{Type: "cloud"},
	},
}

// config runs the checks of one configuration file's blocks.
func (s *Scan) config(file string, body hcl.Body, dir *Dir) {
	content, _, diags := body.PartialContent(configSchema)
	if s.diagnostics(file, diags) {
		return
	}

	for _, block := range content.Blocks {
		switch block.Type {
		case "terraform":
			s.terraformBlock(file, block.Body, dir)
		case "module":
			dir.NeedsProviders = true
			s.moduleCall(file, block)
		case "variable":
			s.variable(file, block)
		case "provider":
			dir.NeedsProviders = true
		case "resource", "data", "ephemeral":
			if !strings.HasPrefix(block.Labels[0], "terraform_") {
				dir.NeedsProviders = true
			}
		}
	}
}

func (s *Scan) terraformBlock(file string, body hcl.Body, dir *Dir) {
	content, _, diags := body.PartialContent(terraformSchema)
	if s.diagnostics(file, diags) {
		return
	}

	if attr := content.Attributes["required_version"]; attr != nil {
		s.literal(file, attr.Expr, "required_version")
	}

	for _, block := range content.Blocks {
		switch block.Type {
		case "required_providers":
			attrs, diags := block.Body.JustAttributes()
			s.diagnostics(file, diags)

			for _, name := range slices.Sorted(maps.Keys(attrs)) {
				dir.NeedsProviders = true
				s.literal(file, attrs[name].Expr, "the requirement of provider "+name)
			}
		case "backend":
			dir.Backend = block.Labels[0]
			dir.backendFile, dir.backendLine = file, block.DefRange.Start.Line
			dir.backendAttrs = s.attributes(file, block.Body, "use_lockfile", "lock_address", "tablestore_table", "lock")
			s.backend(file, block.Labels[0], dir.backendAttrs, block.DefRange.Start.Line)
		case "cloud":
			dir.Backend = "cloud"
		}
	}
}

// literal reports an expression that is not a constant: a variable, a local
// or a function call.
func (s *Scan) literal(file string, expr hcl.Expression, what string) bool {
	if _, diags := expr.Value(nil); diags.HasErrors() {
		s.add("literal-pins", file, expr.Range().Start.Line,
			what+" is not a literal: write the value itself, so the pin is in the code a review reads")

		return false
	}

	return true
}

var moduleSchema = &hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "source"}, {Name: "version"}}}

var commitID = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// moduleCall checks a module's source and version: literal, and a commit for
// a source in git or Mercurial.
func (s *Scan) moduleCall(file string, block *hcl.Block) {
	content, _, diags := block.Body.PartialContent(moduleSchema)
	if s.diagnostics(file, diags) {
		return
	}

	if attr := content.Attributes["version"]; attr != nil {
		s.literal(file, attr.Expr, "the version of module "+block.Labels[0])
	}

	attr := content.Attributes["source"]
	if attr == nil || !s.literal(file, attr.Expr, "the source of module "+block.Labels[0]) {
		return
	}

	value, diags := attr.Expr.Value(nil)
	if diags.HasErrors() || value.Type() != cty.String || value.IsNull() {
		return
	}

	source := value.AsString()
	if !vcsSource(source) {
		return
	}

	ref := ""
	if _, query, ok := strings.Cut(source, "?"); ok {
		if values, err := url.ParseQuery(query); err == nil {
			ref = values.Get("ref")
			if ref == "" {
				ref = values.Get("rev")
			}
		}
	}

	if !commitID.MatchString(ref) {
		s.add("module-source-pin", file, attr.Expr.Range().Start.Line, fmt.Sprintf(
			"module %s takes %s at %s, which can move: pin the full commit ID with ?ref=<40 hex characters>, and name the tag in a comment",
			block.Labels[0], strings.SplitN(source, "?", 2)[0], cmpOr(ref, "its default branch")))
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}

	return b
}

// vcsSource reports whether a module source is a git or Mercurial
// repository, as go-getter detects one: a forced getter, the GitHub and
// Bitbucket shorthands, or an SSH address.
func vcsSource(source string) bool {
	for _, prefix := range []string{"git::", "hg::", "github.com/", "bitbucket.org/", "git@"} {
		if strings.HasPrefix(source, prefix) {
			return true
		}
	}

	return false
}

var variableSchema = &hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "default"}, {Name: "sensitive"}, {Name: "ephemeral"}}}

// secretName matches a variable named for a secret.
var secretName = regexp.MustCompile(`(?:^|_)(?:password|passwd|secret|token|api_key|apikey|private_key|access_key|secret_key|client_secret)$`)

func (s *Scan) variable(file string, block *hcl.Block) {
	content, _, diags := block.Body.PartialContent(variableSchema)
	if s.diagnostics(file, diags) {
		return
	}
	name := block.Labels[0]

	marked := isTrue(content.Attributes["sensitive"]) || isTrue(content.Attributes["ephemeral"])

	if def := content.Attributes["default"]; marked && def != nil {
		if value, diags := def.Expr.Value(nil); diags.HasErrors() || !value.IsNull() {
			s.add("secret-variables", file, def.Range.Start.Line,
				"variable "+name+" holds a secret and has a default, which puts the secret in the code: remove the default and pass the value at plan time")
		}
	}

	if !marked && secretName.MatchString(strings.ToLower(name)) {
		s.add("secret-variables", file, block.DefRange.Start.Line,
			"variable "+name+" is named like a secret and the plan prints its value: set sensitive = true, or ephemeral = true when no resource stores it")
	}
}

func isTrue(attr *hcl.Attribute) bool {
	if attr == nil {
		return false
	}

	value, diags := attr.Expr.Value(nil)

	return !diags.HasErrors() && value.Type() == cty.Bool && value.IsKnown() && !value.IsNull() && value.True()
}

// lockSetting is the setting that turns a backend's lock on, for the
// backends that lock only when told to.
var lockSetting = map[string]string{
	"s3":   "use_lockfile",
	"http": "lock_address",
	"oss":  "tablestore_table",
}

// attributes returns the named attributes of a body, whatever else it holds.
func (s *Scan) attributes(file string, body hcl.Body, names ...string) hcl.Attributes {
	schema := &hcl.BodySchema{}
	for _, name := range names {
		schema.Attributes = append(schema.Attributes, hcl.AttributeSchema{Name: name})
	}

	content, _, diags := body.PartialContent(schema)
	if s.diagnostics(file, diags) {
		return hcl.Attributes{}
	}

	return content.Attributes
}

// backend refuses a backend that keeps state on one machine, and consul's
// lock turned off. The settings of s3, http and oss are checked with the
// backend configuration files of their directory, in root.
func (s *Scan) backend(file, kind string, attrs hcl.Attributes, line int) {
	switch kind {
	case "local", "inmem":
		s.add("state-locking", file, line,
			"backend "+kind+" keeps state on one machine, where nobody else sees it or its lock: use a remote backend that locks")
	case "consul":
		if attr := attrs["lock"]; attr != nil {
			if value, diags := attr.Expr.Value(nil); !diags.HasErrors() && value.Type() == cty.Bool && value.False() {
				s.add("state-locking", file, attr.Range.Start.Line, "lock = false lets two applies write the same state: remove it")
			}
		}
	}
}

// root runs the checks of a directory as a whole: its lock file, and the
// lock settings of its backend.
func (s *Scan) root(k *Kit, p *Project, fsys fs.FS, files []string, dir *Dir) error {
	if dir.Backend == "" {
		return nil
	}

	lock := path.Join(dir.Path, LockFile)

	if !dir.Lock && dir.NeedsProviders {
		s.add("lock-file", lock, 1, "the root module "+dir.Path+" has no tracked lock file: run init, then providers lock for each platform, and commit "+LockFile)
	}

	if dir.Lock {
		if err := s.lockFile(k, p, fsys, lock); err != nil {
			return err
		}
	}

	setting := lockSetting[dir.Backend]
	if setting == "" {
		return nil
	}

	return s.lockSettings(fsys, files, dir, setting)
}

// lockSettings checks that the backend's block sets its lock, or else every
// backend configuration file (*.tfbackend) of the directory does: init takes
// the rest of a partial backend block from one of them.
func (s *Scan) lockSettings(fsys fs.FS, files []string, dir *Dir, setting string) error {
	if setsLock(dir.backendAttrs[setting], setting) {
		return nil
	}

	partial := 0

	for _, file := range files {
		if path.Dir(file) != dir.Path || !strings.HasSuffix(file, ".tfbackend") || Skipped(file) {
			continue
		}

		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}

		f, diags := hclparse.NewParser().ParseHCL(data, file)
		if s.diagnostics(file, diags) {
			continue
		}

		if partial++; !setsLock(s.attributes(file, f.Body, setting)[setting], setting) {
			s.add("state-locking", file, 1, lockMessage(dir.Backend, setting))
		}
	}

	if partial == 0 {
		s.add("state-locking", dir.backendFile, dir.backendLine, lockMessage(dir.Backend, setting))
	}

	return nil
}

func lockMessage(backend, setting string) string {
	switch setting {
	case "use_lockfile":
		return "backend s3 locks state only with use_lockfile = true (dynamodb_table is deprecated): set it"
	default:
		return "backend " + backend + " locks state only when " + setting + " is set: set it"
	}
}

func setsLock(attr *hcl.Attribute, setting string) bool {
	if attr == nil {
		return false
	}

	value, diags := attr.Expr.Value(nil)
	if diags.HasErrors() || value.IsNull() {
		return false
	}

	if setting == "use_lockfile" {
		return value.Type() == cty.Bool && value.True()
	}

	return value.Type() == cty.String && value.AsString() != ""
}

var lockSchema = &hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{{Type: "provider", LabelNames: []string{"address"}}}}

// lockFile checks a lock file's providers: from the project's engine's
// registry, with an h1: checksum for each platform.
func (s *Scan) lockFile(k *Kit, p *Project, fsys fs.FS, lock string) error {
	data, err := fs.ReadFile(fsys, lock)
	if err != nil {
		return fmt.Errorf("read %s: %w", lock, err)
	}

	f, diags := hclparse.NewParser().ParseHCL(data, lock)
	if s.diagnostics(lock, diags) {
		return nil
	}

	content, _, diags := f.Body.PartialContent(lockSchema)
	if s.diagnostics(lock, diags) {
		return nil
	}

	platforms := k.PlatformsOf(p)
	binary := k.Engines[p.Engine].Binary

	for _, block := range content.Blocks {
		address, line := block.Labels[0], block.DefRange.Start.Line
		host, _, _ := strings.Cut(address, "/")

		for name, e := range k.Engines {
			if name != p.Engine && host == e.Registry {
				s.add("lock-file", lock, line, fmt.Sprintf(
					"%s comes from %s's registry, and the project's engine is %s: run %s init -upgrade and commit the lock file it writes",
					address, name, p.Engine, binary))
			}
		}

		if h1 := s.h1Checksums(lock, block.Body); h1 < len(platforms) {
			s.add("lock-file", lock, line, fmt.Sprintf(
				"%s has %d h1: checksums and the project runs on %d platforms, so init on another one fails: run %s providers lock %s",
				address, h1, len(platforms), binary, platformFlags(platforms)))
		}
	}

	return nil
}

// h1Checksums counts the h1: checksums of a provider in a lock file.
func (s *Scan) h1Checksums(lock string, body hcl.Body) int {
	attr := s.attributes(lock, body, "hashes")["hashes"]
	if attr == nil {
		return 0
	}

	value, diags := attr.Expr.Value(nil)
	if diags.HasErrors() || !value.CanIterateElements() {
		return 0
	}

	h1 := 0

	for it := value.ElementIterator(); it.Next(); {
		if _, v := it.Element(); v.Type() == cty.String && strings.HasPrefix(v.AsString(), "h1:") {
			h1++
		}
	}

	return h1
}

func platformFlags(platforms []string) string {
	flags := make([]string, len(platforms))
	for i, platform := range platforms {
		flags[i] = "-platform=" + platform
	}

	return strings.Join(flags, " ")
}
