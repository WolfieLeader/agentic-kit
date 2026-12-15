// Command rulenames prints the name and version of a TFLint ruleset plugin,
// then the names of its rules, one per line and sorted. refresh-rules.sh runs
// it on each pinned ruleset to write testdata/rules.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"slices"

	"github.com/terraform-linters/tflint-plugin-sdk/plugin/host2plugin"
)

func main() {
	if len(os.Args) < 2 {
		fail(fmt.Errorf("usage: rulenames <plugin binary> [arguments]"))
	}

	client := host2plugin.NewClient(&host2plugin.ClientOpts{Cmd: exec.Command(os.Args[1], os.Args[2:]...)})
	defer client.Kill()

	rpc, err := client.Client()
	if err != nil {
		fail(err)
	}

	raw, err := rpc.Dispense("ruleset")
	if err != nil {
		fail(err)
	}

	ruleset := raw.(*host2plugin.Client)

	name, err := ruleset.RuleSetName()
	if err != nil {
		fail(err)
	}

	version, err := ruleset.RuleSetVersion()
	if err != nil {
		fail(err)
	}

	names, err := ruleset.RuleNames()
	if err != nil {
		fail(err)
	}

	slices.Sort(names)
	fmt.Printf("# %s %s\n", name, version)

	for _, n := range names {
		fmt.Println(n)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "rulenames:", err)
	os.Exit(1)
}
