package guard

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var fetchers = []string{"curl", "wget", "fetch", "http", "https", "xh", "aria2c", "nc", "ncat", "iwr", "irm"}

func isFetcher(name string) bool { return slices.Contains(fetchers, name) }

func isDecoderName(name string) bool {
	return slices.Contains([]string{"base64", "gbase64", "openssl", "xxd", "uudecode"}, name)
}

// decodes reports whether a decoder program runs in decode mode.
func decodes(name string, args []string) bool {
	switch name {
	case "uudecode":
		return true
	case "xxd":
		return slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, "-r") || a == "-revert" })
	}

	return slices.ContainsFunc(args, func(a string) bool {
		return a == "-d" || a == "-D" || a == "--decode" || (strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.ContainsAny(a, "dD") && name != "openssl")
	})
}

// opsRule returns the rule for infrastructure, deploy, database, and Docker
// programs.
func opsRule(name string) ruleFunc {
	switch name {
	case "terraform", "tofu", "terragrunt":
		return (*checker).terraform
	case "helm", "kubectl", "kubecolor", "argocd", "oc":
		return (*checker).cluster
	case "pulumi", "cdk", "aws", "sam", "serverless", "sls", "sst", "helmfile":
		return (*checker).cloud
	case "npm", "pnpm", "yarn", "bun", "cargo", "twine", "uv", "poetry", "gem", "goreleaser", "wrangler", "fly", "flyctl",
		"vercel", "changeset", "lerna", "firebase", "netlify", "ntl", "jsr", "semantic-release", "mvn", "mvnw", "gradle",
		"gradlew", "dotnet":
		return (*checker).publish
	case "buildah", "skopeo", "crane":
		return (*checker).images
	case "docker", "podman", "docker-compose", "podman-compose", "nerdctl":
		return (*checker).docker
	case "dropdb", "psql", "mysql", "mariadb", "prisma", "supabase", "drizzle-kit", "goose", "pg_restore", "mysqladmin",
		"migrate", "redis-cli", "sqlite3", "rails", "rake", "knex", "sequelize", "sequelize-cli", "manage.py",
		"django-admin", "artisan", "mix", "alembic", "flyway", "sqlx", "diesel", "typeorm", "typeorm-ts-node-commonjs",
		"typeorm-ts-node-esm":
		return (*checker).database
	case "pwsh", "powershell":
		return (*checker).powershell
	case "lefthook", "pre-commit":
		return (*checker).hookUninstall
	}

	return nil
}

// hookUninstall blocks lefthook uninstall and pre-commit uninstall, which
// remove the git hooks they installed (lefthook.dev, "lefthook uninstall";
// pre-commit.com, "pre-commit uninstall").
func (c *checker) hookUninstall(cmd *command, _ *state) error {
	name := baseName(cmd.args[0].s)

	sub := parseArgs(cmd.args[1:], optSpec{short: "c", long: []string{"--config", "--hook-type"}}).operand(0)
	if isUnresolved(sub) {
		return deny(famSelf, "cannot read the %s subcommand", name)
	}

	if sub == "uninstall" {
		return deny(famSelf, "%s uninstall removes the repository's git hooks; ask the user", name)
	}

	return nil
}

// dryRun reports whether a command only previews its change.
func dryRun(a argv) bool {
	for _, f := range a.flags {
		if f.name != "--dry-run" {
			continue
		}

		if !f.hasValue {
			return true
		}

		on, err := strconv.ParseBool(f.value)

		return f.value != "none" && (err != nil || on)
	}

	return false
}

var terraformWrites = []string{"apply", "destroy", "import", "taint", "untaint", "force-unlock", "refresh"}

func (c *checker) terraform(cmd *command, _ *state) error {
	name := baseName(cmd.args[0].s)
	a := parseArgs(cmd.args[1:], optSpec{single: true})

	if a.has("-auto-approve", "--auto-approve") {
		return deny(famInfra, "%s -auto-approve changes infrastructure without review", name)
	}

	pos := strs(a.pos)
	if len(pos) > 0 && (pos[0] == "run-all" || pos[0] == "run") {
		pos = pos[1:]
	}

	if len(pos) == 0 {
		return nil
	}

	if isUnresolved(pos[0]) {
		return deny(famInfra, "cannot read the %s subcommand", name)
	}

	if slices.Contains(terraformWrites, strings.TrimSuffix(pos[0], "-all")) {
		return deny(famInfra, "%s %s changes infrastructure; run plan and let a person apply", name, pos[0])
	}

	if pos[0] == "state" && len(pos) > 1 && pos[1] == "pull" {
		return deny(famSecrets, "%s state pull prints the state, which holds secrets; ask the user", name)
	}

	if pos[0] == "state" && len(pos) > 1 && slices.Contains([]string{"rm", "mv", "push", "replace-provider"}, pos[1]) {
		return deny(famInfra, "%s state %s rewrites infrastructure state", name, pos[1])
	}

	if pos[0] == "workspace" && len(pos) > 1 && pos[1] == "delete" {
		return deny(famInfra, "%s workspace delete removes a workspace's state", name)
	}

	return nil
}

var (
	clusterSpec = optSpec{short: "nsclfov", long: []string{
		"--namespace", "--context", "--cluster", "--user", "--kubeconfig", "--server", "--token", "--as", "--as-group",
		"--request-timeout", "--kube-context", "--kube-apiserver", "--kube-token", "--registry-config",
		"--repository-config", "--repository-cache", "--burst-limit", "--qps", "--kube-as-user", "--kube-as-group",
		"--kube-ca-file", "--cache-dir", "--certificate-authority", "--client-certificate", "--client-key",
		"--tls-server-name", "--grpc-web-root-path", "--auth-token", "--config", "--port-forward-namespace",
		"--selector", "--filename", "--output", "--values", "--set", "--set-string", "--version", "--timeout",
	}}
	helmWrites    = []string{"install", "upgrade", "uninstall", "delete", "del", "un", "rollback"}
	kubectlWrites = []string{
		"apply", "create", "delete", "patch", "replace", "scale", "edit", "drain", "cordon", "uncordon", "taint", "label",
		"annotate", "autoscale", "expose", "run", "set", "exec", "attach", "cp", "debug",
	}
	argocdWrites = []string{"sync", "delete", "rollback", "set", "unset", "patch", "create", "terminate-op", "edit"}
)

// cluster covers helm, kubectl, oc, and argocd.
func (c *checker) cluster(cmd *command, _ *state) error {
	name := baseName(cmd.args[0].s)
	if name == "kubecolor" {
		// kubecolor runs kubectl and colors its output (its README).
		name = "kubectl"
	}
	a := parseArgs(cmd.args[1:], clusterSpec)

	sub, sub2 := a.operand(0), a.operand(1)
	if isUnresolved(sub) || isUnresolved(sub2) {
		return deny(famInfra, "cannot read the %s subcommand", name)
	}

	if dryRun(a) {
		return nil
	}

	if what := clusterSecrets(name, sub, sub2, a); what != "" {
		return deny(famSecrets, "%s prints cluster credentials or secret values; ask the user", what)
	}

	switch name {
	case "helm":
		if slices.Contains(helmWrites, sub) {
			return deny(famInfra, "helm %s changes a cluster release", sub)
		}
	case "kubectl", "oc":
		if slices.Contains(kubectlWrites, sub) {
			return deny(famInfra, "%s %s changes or enters cluster resources", name, sub)
		}

		if sub == "rollout" && slices.Contains([]string{"restart", "undo", "pause", "resume"}, sub2) {
			return deny(famInfra, "%s rollout %s changes a running workload", name, sub2)
		}
	case "argocd":
		if (sub == "app" || sub == "appset") && slices.Contains(argocdWrites, sub2) {
			return deny(famInfra, "argocd %s %s changes a deployed application", sub, sub2)
		}
	}

	return nil
}

// clusterSecrets names a kubectl command that prints credentials or secret
// values, or returns "".
func clusterSecrets(name, sub, sub2 string, a argv) string {
	if name != "kubectl" && name != "oc" {
		return ""
	}

	secrets := slices.ContainsFunc(strings.Split(sub2, ","), func(k string) bool {
		k, _, _ = strings.Cut(k, "/")

		return k == "secret" || k == "secrets"
	})

	switch {
	case sub == "config" && sub2 == "view" && a.has("--raw", "--flatten"):
		return name + " config view --raw"
	case sub == "get" && secrets && a.has("-o", "--output", "--template"):
		return name + " get secret -o"
	}

	return ""
}

// cloudWrites are the subcommands, by tool, that change cloud resources.
var cloudWrites = map[string][]string{
	"pulumi":     {"up", "update", "destroy", "import", "refresh", "cancel"},
	"cdk":        {"deploy", "destroy", "bootstrap", "import", "rollback", "watch"},
	"sam":        {"deploy", "delete", "sync"},
	"serverless": {"deploy", "remove", "rollback"},
	"sls":        {"deploy", "remove", "rollback"},
	"sst":        {"deploy", "remove"},
	"helmfile":   {"apply", "sync", "destroy", "delete"},
}

// cloud covers Pulumi, the AWS CDK, and the AWS CLI's CloudFormation and S3
// deletes.
func (c *checker) cloud(cmd *command, _ *state) error {
	name := baseName(cmd.args[0].s)
	a := parseArgs(cmd.args[1:], optSpec{short: "sCaeflr", long: []string{
		"--stack", "--cwd", "--profile", "--region", "--app", "--context", "--output", "--stack-name", "--template-file",
		"--endpoint-url", "--parameter-overrides", "--capabilities",
	}})
	sub, sub2 := a.operand(0), a.operand(1)

	if isUnresolved(sub) || isUnresolved(sub2) {
		return deny(famInfra, "cannot read the %s subcommand", name)
	}

	switch {
	case slices.Contains(cloudWrites[name], sub):
		return deny(famInfra, "%s %s changes infrastructure; preview it and let a person apply", name, sub)
	case name == "aws" && sub == "cloudformation" && slices.ContainsFunc([]string{"deploy", "create-", "update-", "delete-", "execute-", "rollback-"}, func(p string) bool { return strings.HasPrefix(sub2, p) }):
		return deny(famInfra, "aws cloudformation %s changes infrastructure; let a person apply", sub2)
	case name == "aws" && sub == "s3" && (sub2 == "rb" || sub2 == "rm" && a.has("--recursive")):
		return deny(famInfra, "aws s3 %s deletes bucket data", sub2)
	case name == "aws" && sub == "s3api" && (sub2 == "delete-bucket" || sub2 == "delete-objects"):
		return deny(famInfra, "aws s3api %s deletes bucket data", sub2)
	case name == "pulumi" && sub == "stack" && (sub2 == "rm" || sub2 == "remove"):
		// pulumi stack rm removes a stack and its state (pulumi stack remove).
		return deny(famInfra, "pulumi stack %s removes the stack and its state; let a person do it", sub2)
	}

	return nil
}

var publishSpec = optSpec{short: "wCFp", long: []string{"--workspace", "--dir", "--filter", "--prefix", "--cwd", "--tag", "--access", "--otp", "--registry", "--env", "--config", "--target", "--app", "--scope", "--token", "--name", "--project"}}

// publish covers package publishing and deploys.
func (c *checker) publish(cmd *command, _ *state) error {
	name := baseName(cmd.args[0].s)
	a := parseArgs(cmd.args[1:], publishSpec)

	if name == "cargo" && strings.HasPrefix(a.operand(0), "+") {
		// cargo +toolchain picks the Rust toolchain.
		a.pos = a.pos[1:]
	}

	sub, sub2 := a.operand(0), a.operand(1)

	if isUnresolved(sub) {
		return deny(famDeploy, "cannot read the %s subcommand", name)
	}

	if dryRun(a) || a.has("-n") && (name == "cargo" || name == "poetry") || a.has("--version", "-v", "--help", "-h") && sub == "" {
		return nil
	}

	if name == "wrangler" && sub == "d1" && sub2 == "execute" && a.has("--remote") {
		texts := strs(a.pos)
		for _, f := range a.flags {
			texts = append(texts, f.value)
		}

		for _, t := range texts {
			if m := sqlDrop(t); m != "" {
				return deny(famDatabase, "wrangler d1 execute --remote runs %s, which deletes data", m)
			}
		}
	}

	if what := publishes(name, sub, sub2, a); what != "" {
		return deny(famDeploy, "%s publishes or deploys; a person releases", what)
	}

	return nil
}

// packageBins maps the npm packages whose program has another name to that
// program, so that npx aws-cdk deploy is checked as cdk deploy (the bin
// field of each package's package.json on the npm registry).
var packageBins = map[string]string{
	"aws-cdk":         "cdk",
	"netlify-cli":     "netlify",
	"firebase-tools":  "firebase",
	"@changesets/cli": "changeset",
}

// craneWrites are the crane subcommands that write to a registry
// (go-containerregistry cmd/crane/doc/crane.md; cp is copy's alias).
var craneWrites = []string{"append", "copy", "cp", "delete", "flatten", "index", "mutate", "push", "rebase", "tag"}

var imageSpec = optSpec{short: "sdf", long: []string{
	"--platform", "--src", "--dest", "--format", "--authfile", "--src-authfile", "--dest-authfile", "--src-creds",
	"--dest-creds", "--creds", "--sign-by", "--additional-tag", "--override-arch", "--override-os", "--override-variant",
	"--registries-conf", "--tmpdir", "--retry-times", "--digestfile", "--compression-format", "--label", "--tag",
}}

// images covers the registry writes of crane, skopeo, and buildah.
func (c *checker) images(cmd *command, st *state) error {
	name := baseName(cmd.args[0].s)
	a := parseArgs(cmd.args[1:], imageSpec)
	sub, sub2 := a.operand(0), a.operand(1)

	if isUnresolved(sub) {
		return deny(famDeploy, "cannot read the %s subcommand", name)
	}

	if i := slices.IndexFunc(cmd.args, func(f field) bool { return f.s == sub }); name == "buildah" && (sub == "bud" || sub == "build") {
		if err := c.imageBuild(name, cmd.args[i+1:], cmd, st); err != nil {
			return err
		}
	}

	dest := ""
	if len(a.pos) > 2 || len(a.pos) == 2 && sub != "manifest" {
		dest = a.pos[len(a.pos)-1].s
	}

	what := ""

	switch {
	case name == "crane" && slices.Contains(craneWrites, sub):
		what = "crane " + sub
	case name == "skopeo" && sub == "delete":
		// skopeo delete removes an image from a registry (skopeo(1)).
		what = "skopeo delete"
	case name == "skopeo" && sub == "copy" && registryDest(dest):
		what = "skopeo copy"
	case name == "skopeo" && sub == "sync":
		// sync --dest docker writes to a registry (skopeo-sync(1)).
		if d, _ := a.value("--dest", "-d"); d == "docker" {
			what = "skopeo sync"
		}
	case name == "buildah" && sub == "push" && registryDest(dest):
		what = "buildah push"
	case name == "buildah" && sub == "manifest" && sub2 == "push" && registryDest(dest):
		what = "buildah manifest push"
	}

	if what != "" {
		return deny(famDeploy, "%s publishes or deploys; a person releases", what)
	}

	return nil
}

// registryDest reports whether an image destination is a registry: the
// docker:// transport, or no transport, which buildah push reads as one
// (buildah-push(1), containers-transports(5)).
func registryDest(dest string) bool {
	for _, local := range []string{"containers-storage:", "dir:", "docker-archive:", "docker-daemon:", "oci:", "oci-archive:"} {
		if strings.HasPrefix(dest, local) {
			return false
		}
	}

	return true
}

func publishes(name, sub, sub2 string, a argv) string {
	switch name {
	case "npm":
		return npmPublish(sub)
	case "pnpm", "bun", "cargo", "poetry", "changeset", "lerna", "jsr":
		if sub == "publish" || sub == "unpublish" {
			return name + " " + sub
		}
	case "yarn":
		if sub == "publish" || (sub == "npm" && sub2 == "publish") {
			return "yarn publish"
		}

		if sub == "workspaces" && sub2 == "foreach" && slices.ContainsFunc(a.pos, func(f field) bool { return f.s == "publish" }) {
			return "yarn workspaces foreach publish"
		}
	case "uv", "twine", "gem":
		if sub == "publish" || sub == "upload" || sub == "push" {
			return name + " " + sub
		}
	case "goreleaser":
		if (sub == "" || sub == "release") && !a.has("--snapshot") && !skipsPublish(a) {
			return "goreleaser release"
		}
	}

	if what := buildPublish(name, sub, sub2, a); what != "" {
		return what
	}

	return deploys(name, sub, sub2, a)
}

// buildPublish names the publish a build tool or release tool runs, or "".
func buildPublish(name, sub, sub2 string, a argv) string {
	goals := strs(a.pos)

	switch name {
	case "semantic-release":
		if !a.has("-d") {
			return name
		}
	case "mvn", "mvnw":
		if slices.Contains(goals, "deploy") || slices.Contains(goals, "release:perform") {
			return name + " deploy"
		}
	case "gradle", "gradlew":
		if slices.ContainsFunc(goals, func(g string) bool { return strings.HasPrefix(g, "publish") && g != "publishToMavenLocal" }) {
			return name + " publish"
		}
	case "dotnet":
		if sub == "nuget" && sub2 == "push" {
			return "dotnet nuget push"
		}
	}

	return ""
}

// deploys names the hosting deploy a command runs, or "".
func deploys(name, sub, sub2 string, a argv) string {
	switch name {
	case "wrangler":
		if slices.Contains([]string{"deploy", "publish", "rollback", "delete"}, sub) ||
			((sub == "pages" || sub == "versions") && (sub2 == "deploy" || sub2 == "publish")) {
			return "wrangler " + strings.TrimSpace(sub+" "+sub2)
		}
	case "fly", "flyctl":
		if sub == "deploy" || sub == "destroy" || ((sub == "apps" || sub == "app") && (sub2 == "destroy" || sub2 == "delete")) {
			return name + " " + sub
		}
	case "vercel":
		return vercelDeploy(sub, a)
	case "firebase":
		if sub == "deploy" || strings.HasSuffix(sub, ":delete") || sub == "hosting:disable" {
			return "firebase " + sub
		}
	case "netlify", "ntl":
		if sub == "deploy" && a.has("--prod", "--prod-if-unlocked") {
			return "netlify deploy --prod"
		}
	}

	return ""
}

// npmPublish names the publish an npm subcommand runs, or returns "". npm
// runs any unambiguous prefix of a command: pu is publish, and unp is
// unpublish, since un is uninstall (npm 11.20.0 lib/utils/cmd-list.js
// deref).
func npmPublish(sub string) string {
	for full, shortest := range map[string]int{"publish": len("pu"), "unpublish": len("unp")} {
		if len(sub) >= shortest && strings.HasPrefix(full, sub) {
			return "npm " + full
		}
	}

	return ""
}

func skipsPublish(a argv) bool {
	for _, v := range a.values("--skip") {
		if strings.Contains(v.value, "publish") {
			return true
		}
	}

	return a.has("--skip-publish")
}

func vercelDeploy(sub string, a argv) string {
	if slices.Contains([]string{"promote", "rollback", "remove", "rm"}, sub) {
		return "vercel " + sub
	}

	prod := a.has("--prod", "--production")
	if t, ok := a.value("--target"); ok && t == "production" {
		prod = true
	}

	if prod && (sub == "" || sub == "deploy" || !strings.HasPrefix(sub, "-")) {
		return "vercel --prod"
	}

	return ""
}

var (
	// dropSQL matches a statement that deletes data. TRUNCATE( is MySQL's
	// number function, not the statement.
	dropSQL = regexp.MustCompile(`(?i)\b(drop\s+(?:database|schema|table|owned)|truncate|flushall|flushdb)\b(?:\s*[^\s(]|\s*$)`)
	// sqlNoise matches SQL comments and string literals, which hold text, not
	// statements.
	sqlNoise   = regexp.MustCompile(`(?s)/\*.*?\*/|--[^\n]*|'(?:[^']|'')*'`)
	dockerSpec = optSpec{short: "Hcl", long: []string{"--host", "--context", "--config", "--log-level", "--tlscacert", "--tlscert", "--tlskey"}}
)

// database blocks commands that drop or reset a database.
func (c *checker) database(cmd *command, st *state) error {
	name := baseName(cmd.args[0].s)

	switch name {
	case "dropdb":
		return deny(famDatabase, "dropdb deletes a database")
	case "psql", "mysql", "mariadb":
		return c.sqlClient(name, cmd, st)
	case "redis-cli":
		return c.redis(cmd)
	case "sqlite3":
		return c.sqlite(cmd)
	}

	if what := frameworkReset(name, strs(cmd.args[1:])); what != "" {
		return deny(famDatabase, "%s drops or empties the database", what)
	}

	a := parseArgs(cmd.args[1:], optSpec{short: "dhpuU", long: []string{
		"--schema", "--config", "--db-url", "--dir", "--table", "--file", "--url", "--dbname", "--host", "--port",
		"--username", "--path", "--database", "-path", "-database", "-source",
	}})
	sub, sub2 := a.operand(0), a.operand(1)
	words := strs(a.pos)

	if m := sqlDrop(c.executedSQL(name, sub, sub2, a, cmd, st)); m != "" {
		return deny(famDatabase, "%s runs %s, which deletes data", name, m)
	}

	switch {
	case name == "pg_restore" && a.has("-c", "--clean"):
		return deny(famDatabase, "pg_restore --clean drops the database objects before restoring")
	case name == "mysqladmin" && slices.ContainsFunc(a.pos, func(f field) bool { return strings.EqualFold(f.s, "drop") }):
		return deny(famDatabase, "mysqladmin drop deletes a database")
	case name == "migrate" && slices.ContainsFunc(a.pos, func(f field) bool { return f.s == "drop" || f.s == "down" }):
		return deny(famDatabase, "migrate drop or down deletes data")
	case name == "prisma" && a.has("--accept-data-loss"):
		return deny(famDatabase, "prisma --accept-data-loss applies changes that delete data")
	case name == "prisma" && hasRun(words, "migrate", "reset"):
		return deny(famDatabase, "prisma migrate reset drops the database")
	case name == "prisma" && hasRun(words, "db", "push") && a.has("--force-reset"):
		return deny(famDatabase, "prisma db push --force-reset drops the database")
	case name == "supabase" && hasRun(words, "db", "reset") && a.has("--linked", "--db-url"):
		return deny(famDatabase, "supabase db reset against a linked or remote database deletes its data")
	case name == "drizzle-kit" && (strings.HasPrefix(sub, "push") || strings.HasPrefix(sub, "drop")):
		return deny(famDatabase, "drizzle-kit %s changes the database schema without a migration", sub)
	case name == "goose" && slices.ContainsFunc(a.pos, func(f field) bool { return slices.Contains([]string{"down", "down-to", "reset", "redo"}, f.s) }):
		return deny(famDatabase, "goose down or reset rolls back migrations and drops data")
	}

	return nil
}

// sqlDrop returns the statement in SQL text that deletes data, outside
// comments, or "".
func sqlDrop(text string) string {
	return dropKeyword(sqlNoise.ReplaceAllString(text, " "))
}

// dropKeyword returns the statement dropSQL finds in text, upper-cased, or
// "".
func dropKeyword(text string) string {
	m := dropSQL.FindStringSubmatch(text)
	if m == nil {
		return ""
	}

	return strings.ToUpper(strings.Join(strings.Fields(m[1]), " "))
}

// executedSQL returns the SQL that prisma db execute runs, when the guard
// can read it.
func (c *checker) executedSQL(name, sub, sub2 string, a argv, cmd *command, st *state) string {
	if name != "prisma" || sub != "db" || sub2 != "execute" {
		return ""
	}

	if f, ok := a.value("--file"); ok {
		return c.readStream(absPath(cmd.dir, f), st).text
	}

	if cmd.stdin != nil && cmd.stdin.known {
		return cmd.stdin.text
	}

	return ""
}

// sqlite blocks sqlite3 SQL, from operands or standard input, that deletes
// data.
func (c *checker) sqlite(cmd *command) error {
	texts := strs(parseArgs(cmd.args[1:], optSpec{single: true, long: []string{"-cmd", "-separator", "-newline", "-nullvalue"}}).pos)
	if cmd.stdin != nil && cmd.stdin.known {
		texts = append(texts, cmd.stdin.text)
	}

	for _, t := range texts {
		if m := sqlDrop(t); m != "" {
			return deny(famDatabase, "sqlite3 runs %s, which deletes data", m)
		}
	}

	return nil
}

// frameworkTasks are, by tool, the tasks that drop or empty a database:
// Laravel's migrate:fresh, migrate:refresh, migrate:reset (Laravel 12
// "Database: Migrations") and db:wipe (WipeCommand: "Drop all tables,
// views, and types"), Ecto's ecto.drop and Phoenix's ecto.reset alias
// (ecto.drop, then ecto.setup), Flyway's clean ("Drops all objects in the
// configured schemas"), and TypeORM's schema:drop.
var frameworkTasks = map[string][]string{
	"rails":                    {"db:drop", "db:reset", "db:purge", "db:schema:load", "db:migrate:reset", "db:seed:replant"},
	"rake":                     {"db:drop", "db:reset", "db:purge", "db:schema:load", "db:migrate:reset", "db:seed:replant"},
	"sequelize":                {"db:drop", "db:migrate:undo:all", "db:seed:undo:all"},
	"sequelize-cli":            {"db:drop", "db:migrate:undo:all", "db:seed:undo:all"},
	"manage.py":                {"flush", "reset_db", "sqlflush"},
	"django-admin":             {"flush", "reset_db", "sqlflush"},
	"artisan":                  {"migrate:fresh", "migrate:refresh", "migrate:reset", "db:wipe"},
	"mix":                      {"ecto.drop", "ecto.reset"},
	"flyway":                   {"clean"},
	"typeorm":                  {"schema:drop"},
	"typeorm-ts-node-commonjs": {"schema:drop"},
	"typeorm-ts-node-esm":      {"schema:drop"},
}

// frameworkReset names a framework task that drops or empties a database,
// or returns "".
func frameworkReset(name string, args []string) string {
	for _, a := range args {
		if slices.Contains(frameworkTasks[name], a) {
			return name + " " + a
		}
	}

	if name == "knex" && slices.Contains(args, "migrate:rollback") && slices.Contains(args, "--all") {
		return "knex migrate:rollback --all"
	}

	// alembic downgrade base undoes every migration (Alembic tutorial,
	// "Downgrading"); sqlx and diesel database reset and drop drop the
	// database (sqlx-cli opt.rs, db is an alias; diesel database --help).
	pos := slices.DeleteFunc(slices.Clone(args), func(a string) bool { return strings.HasPrefix(a, "-") })
	switch {
	case name == "alembic" && hasRun(pos, "downgrade", "base"):
		return "alembic downgrade base"
	case (name == "sqlx" || name == "diesel") && len(pos) >= 2 && (pos[0] == "database" || pos[0] == "db" && name == "sqlx") &&
		(pos[1] == "reset" || pos[1] == "drop"):
		return name + " " + pos[0] + " " + pos[1]
	}

	return ""
}

// hasRun reports whether words holds run as consecutive words, as a
// subcommand path does after global options whose values the guard does
// not list.
func hasRun(words []string, run ...string) bool {
	for i := 0; i+len(run) <= len(words); i++ {
		if slices.Equal(words[i:i+len(run)], run) {
			return true
		}
	}

	return false
}

// redis blocks redis-cli commands that delete every key.
func (c *checker) redis(cmd *command) error {
	a := parseArgs(cmd.args[1:], optSpec{short: "hpnaurd", long: []string{"--user", "--pass", "--tls", "--cacert", "--cert", "--key"}})
	for _, f := range a.pos {
		if m := dropKeyword(f.s); m != "" {
			return deny(famDatabase, "redis-cli %s deletes every key", strings.ToUpper(m))
		}
	}

	return nil
}

func (c *checker) sqlClient(name string, cmd *command, st *state) error {
	a := parseArgs(cmd.args[1:], optSpec{short: "cefdhpUuPDF", long: []string{"--command", "--execute", "--file", "--dbname", "--host", "--port", "--username", "--user", "--password", "--database"}})

	var texts []string

	for _, f := range a.values("-c", "--command", "-e", "--execute") {
		if (name == "psql") != (f.name == "-c" || f.name == "--command") {
			continue
		}

		if isUnresolved(f.value) {
			return deny(famDatabase, "cannot read the SQL %s runs", name)
		}

		texts = append(texts, f.value)
	}

	for _, f := range a.values("-f", "--file") {
		if name == "psql" {
			if s := c.readStream(absPath(cmd.dir, f.value), st); s.known {
				texts = append(texts, s.text)
			}
		}
	}

	if cmd.stdin != nil && cmd.stdin.known {
		texts = append(texts, cmd.stdin.text)
	}

	for _, t := range texts {
		if m := sqlDrop(t); m != "" {
			return deny(famDatabase, "%s runs %s, which deletes data", name, m)
		}
	}

	return nil
}

// docker blocks pushes, prunes and volume deletes, and containers that get
// the host.
func (c *checker) docker(cmd *command, st *state) error {
	name := baseName(cmd.args[0].s)
	args := cmd.args[1:]

	if name == "docker-compose" || name == "podman-compose" {
		return c.compose(name, cmd, args, st)
	}

	_, _, rest := leading(args, dockerSpec, false)
	if len(rest) == 0 {
		return nil
	}

	sub := rest[0].s
	if isUnresolved(sub) {
		return deny(famDocker, "cannot read the %s subcommand", name)
	}

	if b, ok := buildArgs(rest); ok {
		if err := c.imageBuild(name, b, cmd, st); err != nil {
			return err
		}
	}

	a := parseArgs(rest[1:], optSpec{short: "ftvepwu", long: []string{"--filter", "--tag", "--file", "--platform", "--volume", "--mount", "--env", "--name", "--network", "--user", "--workdir", "--entrypoint"}})

	switch sub {
	case "push":
		return deny(famDeploy, "%s push publishes an image", name)
	case "image", "manifest":
		if a.operand(0) == "push" {
			return deny(famDeploy, "%s %s push publishes an image", name, sub)
		}
	case "build", "buildx":
		if a.has("--push") || slices.ContainsFunc(a.values("--output", "-o"), func(f flagArg) bool { return strings.Contains(f.value, "registry") }) {
			return deny(famDeploy, "%s %s --push publishes an image", name, sub)
		}
	case "system":
		if a.operand(0) == "prune" {
			return deny(famDocker, "%s system prune deletes containers, images, networks, and build cache", name)
		}
	case "volume":
		if slices.Contains([]string{"rm", "remove", "prune"}, a.operand(0)) {
			return deny(famDocker, "%s volume %s deletes volume data", name, a.operand(0))
		}
	case "compose":
		return c.compose(name+" compose", cmd, rest[1:], st)
	case "exec":
		return c.inContainer(cmd, rest[1:], optSpec{short: "euw", long: []string{"--env", "--env-file", "--user", "--workdir", "--detach-keys"}}, st)
	case "run", "create", "container":
		if err := c.hostAccess(name, rest[1:], runSpec, cmd.dir); err != nil {
			return err
		}

		return envPrints(name, rest[1:])
	}

	return nil
}

// compose blocks image pushes and volume deletes, and checks the commands
// compose exec and compose run start in a container.
func (c *checker) compose(name string, cmd *command, args []field, st *state) error {
	_, _, rest := leading(args, optSpec{short: "fp", long: []string{"--file", "--project-name", "--profile", "--env-file", "--project-directory", "--ansi", "--parallel", "--progress"}}, false)
	if len(rest) == 0 {
		return nil
	}

	a := parseArgs(rest[1:], optSpec{short: "t", long: []string{"--rmi", "--timeout"}})

	switch rest[0].s {
	case "push":
		return deny(famDeploy, "%s push publishes images", name)
	case "build":
		if a.has("--push") {
			return deny(famDeploy, "%s build --push publishes images", name)
		}
	case "down":
		if a.has("-v", "--volumes") {
			return deny(famDocker, "%s down -v deletes the project's volumes", name)
		}
	case "exec":
		return c.inContainer(cmd, rest[1:], optSpec{short: "euw", long: []string{"--env", "--user", "--workdir", "--index"}}, st)
	case "run":
		if err := c.hostAccess(name, rest[1:], composeRunSpec, cmd.dir); err != nil {
			return err
		}

		return c.inContainer(cmd, rest[1:], composeRunSpec, st)
	}

	return nil
}

// composeRunSpec lists the docker compose run options that take a value
// (docker compose run --help, Compose v5.5.1).
var composeRunSpec = optSpec{short: "eluvwp", long: []string{
	"--cap-add", "--cap-drop", "--entrypoint", "--env", "--env-from-file", "--label", "--name", "--publish", "--pull",
	"--user", "--volume", "--workdir",
}}

// inContainer checks the command docker exec, compose exec, or compose run
// starts after the container or service name: dropping a database inside a
// container drops it all the same.
func (c *checker) inContainer(cmd *command, args []field, spec optSpec, st *state) error {
	_, _, rest := leading(args, spec, false)
	if len(rest) < 2 {
		return nil
	}

	_, err := c.run(cmd.with(rest[1:]), st.clone())

	return err
}

// envPrints blocks a container that loads a secret env file and runs env or
// printenv, which prints it.
func envPrints(name string, args []field) error {
	opts, _, rest := leading(args, runSpec, false)
	if len(rest) < 2 || !slices.Contains([]string{"env", "printenv"}, baseName(rest[1].s)) {
		return nil
	}

	for _, f := range opts.values("--env-file") {
		if isSecretName(filepath.Base(f.value)) {
			return deny(famSecrets, "%s run --env-file %s %s prints values loaded from a secret file; ask the user", name, f.value, rest[1].s)
		}
	}

	return nil
}

// runSpec lists the docker run options that take a value.
var runSpec = optSpec{short: "acehlmpuvw", long: []string{
	"--add-host", "--annotation", "--attach", "--blkio-weight", "--blkio-weight-device", "--cap-add", "--cap-drop",
	"--cgroup-parent", "--cgroupns", "--cidfile", "--cpu-period", "--cpu-quota", "--cpu-rt-period", "--cpu-rt-runtime",
	"--cpu-shares", "--cpus", "--cpuset-cpus", "--cpuset-mems", "--device", "--device-cgroup-rule", "--device-read-bps",
	"--device-read-iops", "--device-write-bps", "--device-write-iops", "--dns", "--dns-option", "--dns-search",
	"--domainname", "--entrypoint", "--env", "--env-file", "--expose", "--gpus", "--group-add", "--health-cmd",
	"--health-interval", "--health-retries", "--health-start-period", "--health-timeout", "--hostname", "--ip", "--ip6",
	"--ipc", "--isolation", "--kernel-memory", "--label", "--label-file", "--link", "--link-local-ip", "--log-driver",
	"--log-opt", "--mac-address", "--memory", "--memory-reservation", "--memory-swap", "--memory-swappiness", "--mount",
	"--name", "--network", "--net", "--network-alias", "--oom-score-adj", "--pid", "--pids-limit", "--platform",
	"--publish", "--pull", "--restart", "--runtime", "--security-opt", "--shm-size", "--stop-signal", "--stop-timeout",
	"--storage-opt", "--sysctl", "--tmpfs", "--ulimit", "--user", "--userns", "--uts", "--volume", "--volume-driver",
	"--volumes-from", "--workdir",
}}

// hostAccess blocks containers that run privileged, mount the host's root
// or the Docker socket, add every capability, or see a secret file under
// another name.
func (c *checker) hostAccess(name string, args []field, spec optSpec, dir string) error {
	if len(args) > 0 && (args[0].s == "run" || args[0].s == "create") {
		args = args[1:]
	}

	opts, _, _ := leading(args, spec, false)
	for _, f := range opts.flags {
		value := strings.TrimPrefix(f.value, "=")

		switch f.name {
		case "--privileged":
			if on, err := strconv.ParseBool(value); !f.hasValue || err != nil || on {
				return deny(famDocker, "%s run --privileged gives the container the host", name)
			}
		case "-v", "--volume", "--mount":
			if why := hostMount(f.name, value); why != "" {
				return deny(famDocker, "%s run %s %s %s", name, f.name, value, why)
			}

			if err := c.secretMount(name, f.name, value, dir); err != nil {
				return err
			}
		case "--cap-add":
			if strings.EqualFold(value, "ALL") || strings.EqualFold(strings.TrimPrefix(strings.ToUpper(value), "CAP_"), "SYS_ADMIN") {
				return deny(famDocker, "%s run --cap-add %s gives the container the host", name, value)
			}
		}
	}

	return nil
}

// mountPaths returns the host path and the container path of a -v,
// --volume, or --mount value (docker run --help, "Bind mounts" in Docker's
// storage docs).
func mountPaths(flag, value string) (string, string) {
	if flag != "--mount" {
		src, rest, _ := strings.Cut(value, ":")
		dst, _, _ := strings.Cut(rest, ":")

		return src, dst
	}

	src, dst := "", ""

	for kv := range strings.SplitSeq(value, ",") {
		k, v, _ := strings.Cut(kv, "=")

		switch k {
		case "source", "src":
			src = v
		case "target", "dst", "destination":
			dst = v
		}
	}

	return src, dst
}

// secretMount blocks a bind mount that shows the container a secret file
// under a name that no longer marks it, as copying it to such a name does: a
// secret file mounted at another name, the home directory, or a directory
// holding a file that is secret by its path, such as ~/.aws/credentials.
func (c *checker) secretMount(name, flag, value, dir string) error {
	src, dst := mountPaths(flag, value)

	// The source may be the home directory: bash expands -v ~:/h, ending
	// the tilde prefix at the colon (bash(1), "Tilde Expansion").
	if isUnresolved(src) {
		return deny(famSecrets, "cannot read the folder %s run %s mounts; name it as a plain path", name, flag)
	}

	isPath := strings.HasPrefix(src, "/") || strings.HasPrefix(src, ".") || strings.HasPrefix(src, "~")
	if !isPath || dst == "" || isUnresolved(dst) {
		return nil
	}

	p := absPath(dir, src)

	switch {
	case p == "":
		return nil
	case within(c.home, p):
		return deny(famSecrets, "%s run %s mounts the home directory, secrets included; mount only what the container needs", name, flag)
	}

	hit, done := c.renamedSecret(p, dst)

	switch {
	case !done:
		return deny(famSecrets, "%s run %s mounts %s, too large to check for secret files; mount only what the container needs", name, flag, displayPath(dir, p))
	case hit != "":
		return deny(famSecrets, "%s run %s shows the container the secret file %s under another name; ask the user", name, flag, displayPath(dir, hit))
	}

	return nil
}

// renamedSecret returns a secret file at src, or under it, that is no
// longer secret by name at the matching path under dst. The mount source
// itself follows symlinks; files inside it are read as they are stored. It
// reports false when the scan budget runs out first.
func (c *checker) renamedSecret(src, dst string) (string, bool) {
	fi, err := os.Stat(src)
	if err != nil {
		return "", true
	}

	if !fi.IsDir() {
		if c.isSecret(src) && !c.secretPath(dst) {
			return src, true
		}

		return "", true
	}

	queue := []string{""}
	for len(queue) > 0 {
		if c.budget <= 0 {
			return "", false
		}

		rel := queue[0]
		queue = queue[1:]

		entries, err := os.ReadDir(filepath.Join(src, rel))
		if err != nil {
			continue
		}

		for _, e := range entries {
			c.budget--
			r := filepath.Join(rel, e.Name())

			switch {
			case e.IsDir() && e.Name() != ".git" && e.Name() != "node_modules":
				queue = append(queue, r)
			case !e.IsDir() && c.secretPath(filepath.Join(src, r)) && !c.secretPath(path.Join(dst, filepath.ToSlash(r))):
				return filepath.Join(src, r), true
			}
		}
	}

	return "", true
}

// hostMount says what a volume or mount gives the container of the host, or
// returns "".
func hostMount(flag, value string) string {
	src, _ := mountPaths(flag, value)

	switch {
	case strings.HasSuffix(src, "docker.sock") || filepath.Clean(src) == "/var/run" || filepath.Clean(src) == "/run":
		return "mounts the Docker socket, which controls the host"
	case filepath.Clean(src) == "/" && strings.HasPrefix(src, "/"):
		return "mounts the host's root filesystem"
	}

	return ""
}

var (
	// psRuns and psFetches match PowerShell that runs text as code and that
	// downloads.
	psRuns    = regexp.MustCompile(`(?i)\b(iex|invoke-expression|invoke-command|icm)\b|\[scriptblock\]::create|\.invoke\(`)
	psFetches = regexp.MustCompile(`(?i)\b(iwr|irm|invoke-webrequest|invoke-restmethod|downloadstring|downloadfile|downloaddata|net\.webclient|start-bitstransfer|wget|curl)\b`)
)

// powershell blocks PowerShell code that runs a script it downloads.
func (c *checker) powershell(cmd *command, st *state) error {
	name := baseName(cmd.args[0].s)
	if code := strings.Join(strs(cmd.args[1:]), " "); psRuns.MatchString(code) && psFetches.MatchString(code) {
		return deny(famRemote, "%s runs a script downloaded from the network", name)
	}

	return c.interpreter(name, cmd, st)
}
