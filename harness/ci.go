package harness

import (
	"bytes"
	"fmt"
	"slices"
	"text/template"
)

const (
	checkWorkflowFile = ".github/workflows/kit.yml"
	auditWorkflowFile = ".github/workflows/audit.yml"
	rulesetFile       = ".github/rulesets/main.json"

	// CheckJob is the name of the job that runs kit check: the one status
	// the branch rules require.
	CheckJob = "Check"
	// actionsApp is the GitHub Actions app, the only source the required
	// status is taken from: a status another app or a token posts under the
	// same name does not count (docs.github.com/en/rest/repos/rules).
	actionsApp = 15368

	// The actions the workflows use, pinned to the commit of a release
	// (github.com/actions/checkout/releases/tag/v7.0.1,
	// github.com/actions/setup-go/releases/tag/v7.1.0).
	checkoutAction = "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1"
	setupGoAction  = "actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0"
)

// The workflows use [[ ]] so that GitHub's ${{ }} needs no escape.
var workflows = template.Must(template.New("").Delims("[[", "]]").Parse(`
[[- define "head" -]]
# [[ .Marker ]]
[[ end ]]

[[- define "setup-go" ]]
      # Only to run go: the tools step installs the Go that tools.tsv pins.
      - uses: [[ .SetupGo ]]
        with:
          go-version-file: go.mod
          cache: false
[[- end ]]

[[- define "install" ]]
      # The tools the kit runs, each at the release and sha256 its
      # tools/tools.tsv pins, from the kit's module at the version go.mod pins.
      - name: Install the tools
[[- if .Skippable ]]
        if: steps.tree.outputs.checked != 'true'
[[- end ]]
        run: |
          go mod download [[ .Module ]]
          dir="$(go list -m -f '{{.Dir}}' [[ .Module ]])"
          PREFIX="$RUNNER_TEMP/tools" sh "$dir/tools/ubuntu.sh"
          echo "$RUNNER_TEMP/tools/bin" >> "$GITHUB_PATH"
[[- end ]]

[[- define "check" -]]
[[ template "head" . ]]
name: Kit

# The one status the branch rules require. No paths filter: a required
# check that does not run leaves the pull request waiting forever. A label
# runs it again, for the critical label.
on:
  pull_request:
    types: [opened, synchronize, reopened, labeled, unlabeled]
  merge_group:
  push:
    branches: [main]

permissions: {}

concurrency:
  group: kit-${{ github.ref }}
  cancel-in-progress: true

jobs:
  check:
    name: [[ .Job ]]
    runs-on: ubuntu-24.04
    timeout-minutes: 30
    permissions:
      contents: read # the repository, to check it
      actions: read # the passing runs of this workflow, for their trees
      checks: read # the checks of a stacked pull request's base commit
    steps:
      - uses: [[ .Checkout ]]
        with:
          # A pull request's own commit, whose tree a later run can reuse.
          ref: ${{ github.event.pull_request.head.sha || github.sha }}
          persist-credentials: false
          # The secret scan reads every commit, and the contract diffs
          # against the base.
          fetch-depth: 0
[[- template "setup-go" . ]]
      - name: Pull request contract
        if: github.event_name == 'pull_request'
        run: go tool kit ci contract
      - name: Stacked base
        if: github.event_name == 'pull_request'
        run: go tool kit ci base
        env:
          GH_TOKEN: ${{ github.token }}
      - name: Same tree checked
        id: tree
        run: go tool kit ci tree
        env:
          GH_TOKEN: ${{ github.token }}
[[- template "install" . ]]
[[- range .Pnpm ]]
      # The npm tools the kits run, at the versions the lockfile pins.
      - name: Install the npm tools in [[ . ]]
        if: steps.tree.outputs.checked != 'true'
        run: pnpm install --frozen-lockfile
        working-directory: [[ . ]]
[[- end ]]
      - name: Check
        if: steps.tree.outputs.checked != 'true'
        run: go tool kit check
[[ end ]]

[[- define "audit" -]]
[[ template "head" . ]]
name: Audit

# The checks that ask the network: their answer changes when a vulnerability
# database or an MCP server does, so they run every day and when a
# dependency changes, not as a required check.
on:
  schedule:
    - cron: "17 5 * * *"
  workflow_dispatch:
  pull_request:
    paths:
[[- range .Paths ]]
      - "[[ . ]]"
[[- end ]]

permissions: {}

concurrency:
  group: audit-${{ github.ref }}
  cancel-in-progress: true

jobs:
  audit:
    name: Audit
    runs-on: ubuntu-24.04
    timeout-minutes: 30
    permissions:
      contents: read
    steps:
      - uses: [[ .Checkout ]]
        with:
          persist-credentials: false
[[- template "setup-go" . ]]
[[- template "install" . ]]
      - name: Audit
        run: go tool kit audit
        env:
          # zizmor online and release age ask the GitHub API.
          GH_TOKEN: ${{ github.token }}
[[ end ]]
`))

type workflowData struct {
	Marker, Checkout, SetupGo, Module, Job string
	// Skippable says that the steps after the tree step run only when no
	// passing run checked the same tree.
	Skippable   bool
	Paths, Pnpm []string
}

func newWorkflowData() workflowData {
	return workflowData{Marker: Marker, Checkout: checkoutAction, SetupGo: setupGoAction, Module: KitModule, Job: CheckJob}
}

// checkData is for the workflow that runs kit check on every pull request
// and push to main.
func checkData(p *Project) workflowData {
	data := newWorkflowData()
	data.Skippable = true

	if slices.ContainsFunc(p.Kits, func(k Kit) bool { return k.Node }) {
		data.Pnpm = append(data.Pnpm, ".")
	}

	for _, f := range p.Own.Pnpm {
		if !slices.Contains(data.Pnpm, f) {
			data.Pnpm = append(data.Pnpm, f)
		}
	}

	return data
}

// auditData is for the workflow that runs kit audit every day and when a
// lockfile of a kit in use changes.
func auditData(p *Project) workflowData {
	data := newWorkflowData()

	for _, k := range p.Kits {
		for _, l := range k.Lockfiles {
			if !slices.Contains(data.Paths, l) {
				data.Paths = append(data.Paths, l)
			}
		}
	}

	data.Paths = append(data.Paths, auditWorkflowFile)

	return data
}

func execute(name string, data workflowData) ([]byte, error) {
	var b bytes.Buffer
	if err := workflows.ExecuteTemplate(&b, name, data); err != nil {
		return nil, fmt.Errorf("render the %s workflow: %w", name, err)
	}

	return b.Bytes(), nil
}

type ruleset struct {
	Comment     string     `json:"//"`
	Name        string     `json:"name"`
	Target      string     `json:"target"`
	Enforcement string     `json:"enforcement"`
	Conditions  conditions `json:"conditions"`
	Rules       []ruleItem `json:"rules"`
}

type conditions struct {
	RefName refName `json:"ref_name"`
}

type refName struct {
	Include []string `json:"include"`
	Exclude []string `json:"exclude"`
}

type ruleItem struct {
	Type       string `json:"type"`
	Parameters any    `json:"parameters,omitempty"`
}

type pullRequestRule struct {
	MergeMethods     []string `json:"allowed_merge_methods"`
	Approvals        int      `json:"required_approving_review_count"`
	DismissStale     bool     `json:"dismiss_stale_reviews_on_push"`
	CodeOwners       bool     `json:"require_code_owner_review"`
	LastPushApproval bool     `json:"require_last_push_approval"`
	ThreadResolution bool     `json:"required_review_thread_resolution"`
}

type statusRule struct {
	Strict bool          `json:"strict_required_status_checks_policy"`
	Checks []statusCheck `json:"required_status_checks"`
}

type statusCheck struct {
	Context       string `json:"context"`
	IntegrationID int    `json:"integration_id"`
}

// branchRules renders the ruleset for the default branch: changes only
// through a pull request whose kit check passed, no force-push, no deletion,
// and no one who may go around it. The owner applies it by hand, as the
// README says: the kit never calls GitHub.
func branchRules() ([]byte, error) {
	return marshal(ruleset{
		Comment:     Marker,
		Name:        "main",
		Target:      "branch",
		Enforcement: "active",
		Conditions:  conditions{RefName: refName{Include: []string{"~DEFAULT_BRANCH"}, Exclude: []string{}}},
		Rules: []ruleItem{
			{Type: "deletion"},
			{Type: "non_fast_forward"},
			// No required approval: a project with one maintainer could not
			// merge. The pull request is what runs the check.
			// Merge only: the commits that passed the check land as they are,
			// and the merge commit keeps the tree a passing run checked.
			{Type: "pull_request", Parameters: pullRequestRule{MergeMethods: []string{"merge"}}},
			{Type: "required_status_checks", Parameters: statusRule{
				Checks: []statusCheck{{Context: CheckJob, IntegrationID: actionsApp}},
			}},
		},
	})
}
