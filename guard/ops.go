package guard

import (
	"regexp"
	"slices"
	"strings"
)

// opRule is a subcommand of an infrastructure, deploy, publish, or
// database tool that the guard blocks.
type opRule struct {
	// tools are the programs, space-separated.
	tools string
	// subs are the subcommands, as "a|b c" for a, or b then c; "" is any.
	subs string
	// need lists options one of which must be given, as "--prod".
	need string
	// unless lists options that make the command safe, as "--dry-run".
	unless string
	why    string
}

const (
	whyInfra   = "changes shared infrastructure; show the user the plan and let them apply it"
	whyDeploy  = "deploys to a live environment; ask the user to deploy"
	whyPublish = "publishes a release that others download; ask the user to publish"
	whyData    = "deletes or overwrites data; write a migration, or ask the user"
)

var opRules = []opRule{
	{"terraform tofu terragrunt", "apply|destroy|import|taint|force-unlock|state rm|state mv|state push|workspace delete|" +
		"run-all apply|run-all destroy", "", "", whyInfra},
	{
		"kubectl", "apply|create|delete|edit|patch|replace|scale|set|drain|cordon|exec|cp|run|debug|rollout restart|rollout undo",
		"", "--dry-run", whyInfra,
	},
	{"helm", "install|upgrade|uninstall|rollback|delete|del|un", "", "--dry-run", whyInfra},
	{"argocd", "app sync|app delete|app rollback|app set", "", "", whyInfra},
	{"cdk", "deploy|destroy", "", "", whyDeploy},
	{"pulumi", "up|update|destroy", "", "", whyDeploy},
	{"sam", "deploy", "", "", whyDeploy},
	{"serverless sls", "deploy", "", "", whyDeploy},
	{"fly flyctl", "deploy", "", "", whyDeploy},
	{"firebase", "deploy", "", "", whyDeploy},
	{"vercel", "", "--prod", "", whyDeploy},
	{"netlify", "deploy", "--prod", "", whyDeploy},
	{"railway", "up", "", "", whyDeploy},
	{"wrangler", "deploy|publish|secret put|pages deploy|versions deploy", "", "--dry-run", whyDeploy},
	{"wrangler", "d1 execute", "--remote", "", whyData},
	// The Cloudflare CLI names wrangler's deploy cf deploy and its secret
	// put cf workers secrets update, and runs cf d1 query, and cf d1 raw
	// without --local, on the remote database
	// (developers.cloudflare.com/cf/wrangler/reference and /cf/projects).
	{"cf", "deploy|workers secrets update", "", "--dry-run", whyDeploy},
	{"cf", "d1 query|d1 raw", "", "--local", whyData},
	{"npm pnpm bun", "publish", "", "--dry-run", whyPublish},
	{"yarn", "publish|npm publish", "", "--dry-run", whyPublish},
	{"cargo poetry", "publish", "", "--dry-run", whyPublish},
	{"twine", "upload", "", "", whyPublish},
	{"uv", "publish", "", "", whyPublish},
	{"gem", "push", "", "", whyPublish},
	{"docker", "push|image push", "", "", whyPublish},
	{"docker", "build|buildx build|image build", "--push", "", whyPublish},
	{"goreleaser", "release", "", "--snapshot", whyPublish},
	{"prisma", "migrate reset", "", "", whyData},
	{"prisma", "db push", "--force-reset|--accept-data-loss", "", whyData},
	{"drizzle-kit", "push", "", "", "pushes the schema straight to the database and can drop data; generate a migration with drizzle-kit generate"},
	{"supabase", "db reset", "--linked", "", whyData},
	{"supabase", "db push", "", "", "applies migrations to the linked remote database; ask the user to apply them"},
	{"rails rake", "db:drop|db:reset|db:schema:load", "", "", whyData},
	{"alembic", "downgrade", "", "", whyData},
	{"goose", "down|down-to|reset", "", "", whyData},
	{"migrate", "down|drop", "", "", whyData},
	{"dbmate", "drop|down|rollback", "", "", whyData},
	{"dropdb", "", "", "", whyData},
	{"redis-cli", "flushall|flushdb", "", "", whyData},
	{"docker docker-compose", "compose down|down", "-v|--volumes", "", "deletes the project's volumes and their data; run it without -v"},
	{"docker", "volume rm|volume prune|system prune", "", "", "deletes Docker volumes and their data; ask the user"},
}

// toolValues are the global options of a tool whose value is the next word.
var toolValues = map[string]string{
	"kubectl":        "-n --namespace --context --cluster --user --kubeconfig -s --server -l --selector -o --output -f --filename -c --container",
	"helm":           "-n --namespace --kube-context --kubeconfig -f --values --set --set-string --version --repo",
	"docker":         "-H --host --context --config -l --log-level -f --file -p --project-name --project-directory --env-file --profile",
	"docker-compose": "-f --file -p --project-name --project-directory --env-file --profile",
	"npm":            "-w --workspace --prefix", "pnpm": "-C --dir -F --filter", "yarn": "--cwd",
	"supabase": "--workdir --profile -o --output", "goose": "-dir -table", "migrate": "-path -database -source",
	"cdk": "-a --app -c --context --profile", "pulumi": "-s --stack -C --cwd", "firebase": "-P --project",
}

// opsRule returns the rule for an infrastructure, deploy, publish,
// database, or credential tool, or nil.
func opsRule(name string) func(*checker, *call) error {
	switch name {
	case "aws", "gcloud", "az":
		return (*checker).cloud
	case "kubectl":
		return (*checker).kubectl
	case "psql", "mysql":
		return (*checker).sql
	case "ssh":
		return (*checker).ssh
	case "op", "vault", "security":
		return (*checker).credential
	}

	if slices.ContainsFunc(opRules, func(r opRule) bool { return slices.Contains(strings.Fields(r.tools), name) }) {
		return (*checker).table
	}

	return nil
}

// table checks a tool against opRules.
func (c *checker) table(k *call) error {
	name, a := k.name(), k.args()

	ops := strings.Fields(strings.ToLower(knownWords(operands(a, toolValues[name]))))
	if name == "goreleaser" && len(ops) == 0 {
		ops = []string{"release"} // goreleaser alone runs release
	}

	for _, r := range opRules {
		sub := match(ops, r.subs, 5)

		switch {
		case !slices.Contains(strings.Fields(r.tools), name), r.subs != "" && sub == "",
			r.need != "" && !hasOpt(a, r.need), r.unless != "" && hasOpt(a, r.unless):
			continue
		}

		return deny(famOps, "%s %s", strings.TrimSpace(name+" "+sub), r.why)
	}

	return nil
}

// match returns the alternative of subs, "a|b c", whose words come in
// order in ops at the earliest place within the first n words, or "".
func match(ops []string, subs string, n int) string {
	for j := range min(n, len(ops)) {
		for alt := range strings.SplitSeq(subs, "|") {
			if want := strings.Fields(alt); len(want) > 0 && j+len(want) <= len(ops) && slices.Equal(ops[j:j+len(want)], want) {
				return alt
			}
		}
	}

	return ""
}

// seq reports whether ops starts with one of subs.
func seq(ops []string, subs string) bool { return match(ops, subs, 1) != "" }

// hasOpt reports whether a holds one of opts, "-v|--volumes", alone or
// with an attached =value.
func hasOpt(a []word, opts string) bool {
	return slices.ContainsFunc(strings.Split(opts, "|"), func(o string) bool {
		return hasWord(a, o) || hasPrefixWord(a, o+"=")
	})
}

// kubectl blocks kubectl get secret with an output that prints the
// values, and the commands in opRules.
func (c *checker) kubectl(k *call) error {
	a := k.args()
	ops := strings.Fields(strings.ToLower(knownWords(operands(a, toolValues["kubectl"]))))

	secret := slices.ContainsFunc(ops, func(s string) bool {
		return slices.ContainsFunc(strings.Split(s, ","), func(r string) bool {
			r, _, _ = strings.Cut(r, "/")

			return r == "secret" || r == "secrets"
		})
	})

	if len(ops) > 0 && ops[0] == "get" && secret {
		out := outputFormat(a)
		if hasOpt(a, "--template") || out == "yaml" || out == "json" || out == "template" ||
			slices.ContainsFunc([]string{"jsonpath", "go-template", "template=", "custom-columns"}, func(p string) bool { return strings.HasPrefix(out, p) }) {
			return deny(famSecrets, "kubectl get secret with -o %s prints the secret's values; use -o name, or ask the user", out)
		}
	}

	return c.table(k)
}

// outputFormat returns kubectl's -o value: -o yaml, -oyaml, -o=yaml, or
// --output yaml.
func outputFormat(a []word) string {
	for i, w := range a {
		switch {
		case (w.s == "-o" || w.s == "--output") && i+1 < len(a):
			return a[i+1].s
		case strings.HasPrefix(w.s, "--output="):
			return w.s[len("--output="):]
		case strings.HasPrefix(w.s, "-o") && len(w.s) > 2:
			return strings.TrimPrefix(w.s[2:], "=")
		}
	}

	return ""
}

var (
	// mutating and reading are the verbs of aws, gcloud, and az
	// commands, which start an aws operation such as put-object.
	mutating = strings.Fields("create delete put update modify terminate run start stop reboot deploy set add remove " +
		"attach detach invoke publish register deregister associate disassociate enable disable import restore reset " +
		"revoke authorize tag untag send execute cancel copy upload rotate change apply release allocate purge promote " +
		"reject accept replace rollback submit resize patch move rename destroy write upgrade up")
	reading = strings.Fields("list describe get show read print tail logs ls search query scan lookup head filter " +
		"preview validate estimate check test download export wait")
	// localGroups only change the tool's own settings.
	localGroups = map[string][]string{
		"aws": {"configure"}, "gcloud": {"config", "auth", "components"}, "az": {"config", "account", "extension", "login", "logout"},
	}
)

// cloud checks aws, gcloud, and az: commands that print credentials, and
// commands whose verb changes cloud resources.
func (c *checker) cloud(k *call) error {
	name := k.name()
	values := "--profile --region --output --endpoint-url --query --project --format --subscription -g --resource-group --account --zone"
	ops := strings.Fields(strings.ToLower(knownWords(operands(k.args(), values))))

	for len(ops) > 0 && (ops[0] == "alpha" || ops[0] == "beta") {
		ops = ops[1:]
	}

	if printsCredential(name, ops) {
		return deny(famSecrets, "%s %s prints a credential; use it without printing it, or ask the user", name, strings.Join(ops[:min(3, len(ops))], " "))
	}

	if len(ops) < 2 || slices.Contains(localGroups[name], ops[0]) {
		return nil
	}

	end := min(len(ops), 6)

	switch {
	case name == "aws" && ops[0] == "s3":
		if hasAny(ops[1:2], "rm", "mv", "rb", "mb") || hasAny(ops[1:2], "cp", "sync") && strings.HasPrefix(ops[len(ops)-1], "s3://") {
			return deny(famOps, "aws s3 %s changes a bucket; show the user the command and let them run it", ops[1])
		}

		return nil
	case name == "aws":
		end = 2 // aws <service> <operation>
	}

	for i, w := range ops[1:end] {
		verb, _, _ := strings.Cut(w, "-")
		if slices.Contains(reading, verb) {
			return nil
		}

		if slices.Contains(mutating, verb) {
			return deny(famOps, "%s %s changes cloud resources; show the user the command and let them run it", name, strings.Join(ops[:i+2], " "))
		}
	}

	return nil
}

// printsCredential reports whether a cloud CLI command prints a token or
// a secret's value.
func printsCredential(name string, ops []string) bool {
	switch name {
	case "aws":
		return seq(ops, "configure export-credentials|secretsmanager get-secret-value")
	case "gcloud":
		return seq(ops, "secrets versions access") || hasAny(ops, "print-access-token", "print-identity-token")
	}

	return seq(ops, "keyvault secret show|account get-access-token")
}

func hasAny(ops []string, names ...string) bool {
	return slices.ContainsFunc(ops, func(s string) bool { return slices.Contains(names, s) })
}

// dropSQL finds the statements that delete a database, schema, or table,
// or empty a table. TRUNCATE( is MySQL's number function.
var dropSQL = regexp.MustCompile("(?i)\\b(drop\\s+(?:database|schema|table)|truncate)\\s+(?:table\\s+)?[\\w\"`]")

// sql checks the SQL psql and mysql run from -c, -e, and a here-document.
func (c *checker) sql(k *call) error {
	text, a := k.input, k.args()

	for i, w := range a {
		switch {
		case hasAny([]string{w.s}, "-c", "--command", "-e", "--execute") && i+1 < len(a):
			text += "\n" + a[i+1].s
		case strings.HasPrefix(w.s, "--command=") || strings.HasPrefix(w.s, "--execute="):
			_, v, _ := strings.Cut(w.s, "=")
			text += "\n" + v
		case strings.HasPrefix(w.s, "-c") || strings.HasPrefix(w.s, "-e"):
			text += "\n" + w.s[2:]
		}
	}

	if m := dropSQL.FindStringSubmatch(text); m != nil {
		return deny(famOps, "%s runs %s, which %s", k.name(), strings.ToUpper(strings.Join(strings.Fields(m[1]), " ")), whyData)
	}

	return nil
}

// ssh blocks a remote command, which the guard cannot see the effect of.
func (c *checker) ssh(k *call) error {
	if ops := operands(k.args(), "-b -c -D -E -e -F -I -i -J -L -l -m -O -o -p -Q -R -S -W -w -B -P"); len(ops) > 1 {
		return deny(famOps, "ssh %s runs a command on another machine; ask the user to run it", ops[0].s)
	}

	return nil
}
