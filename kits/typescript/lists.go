package typescript

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// The lists the completeness tests hold the rules files to, as the pinned
// tools give them, and where the tests and the refresh command install those
// tools: pnpm install --frozen-lockfile in testdata/tools.
const (
	OxlintRulesFile       = "testdata/oxlint-rules.jsonl"
	EffectDiagnosticsFile = "testdata/effect-tsgo-diagnostics.txt"
	ToolsModules          = "testdata/tools/node_modules"
)

// oxlintRule is the part of `oxlint --rules -f json` the kit keeps.
type oxlintRule struct {
	Scope     string `json:"scope"`
	Value     string `json:"value"`
	Category  string `json:"category"`
	TypeAware bool   `json:"type_aware"`
}

// ListOxlintRules lists every rule of the oxlint installed in modules, one
// JSON object per line, sorted by plugin and name. That oxlint must be the
// version toolchain.yaml pins.
func (k *Kit) ListOxlintRules(ctx context.Context, modules string) ([]byte, error) {
	if err := k.installed(modules, "oxlint"); err != nil {
		return nil, err
	}

	var stderr bytes.Buffer

	cmd := exec.CommandContext(ctx, filepath.Join(modules, ".bin", "oxlint"), "--rules", "-f", "json")
	cmd.Stderr = &stderr

	listed, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("oxlint --rules: %w\n%s", err, stderr.String())
	}

	var rules []oxlintRule
	if err = json.Unmarshal(listed, &rules, json.RejectUnknownMembers(false)); err != nil {
		return nil, fmt.Errorf("read oxlint's rules: %w", err)
	}

	slices.SortFunc(rules, func(a, b oxlintRule) int {
		return cmp.Or(strings.Compare(a.Scope, b.Scope), strings.Compare(a.Value, b.Value))
	})

	var out bytes.Buffer

	for _, r := range rules {
		line, marshalErr := json.Marshal(r)
		if marshalErr != nil {
			return nil, marshalErr
		}

		out.Write(append(line, '\n'))
	}

	return out.Bytes(), nil
}

// ListEffectDiagnostics lists every diagnostic of the @effect/tsgo installed
// in modules, one name per line, sorted, from the severities its tsconfig
// schema accepts. That @effect/tsgo must be the version toolchain.yaml pins.
func (k *Kit) ListEffectDiagnostics(modules string) ([]byte, error) {
	if err := k.installed(modules, ToolEffect); err != nil {
		return nil, err
	}

	data, err := readModule(modules, ToolEffect+"/schema.json")
	if err != nil {
		return nil, err
	}

	var schema struct {
		Definitions struct {
			Severity struct {
				Properties map[string]any `json:"properties"`
			} `json:"effectLanguageServicePluginDiagnosticSeverityDefinition"`
		} `json:"definitions"`
	}

	if err = json.Unmarshal(data, &schema, json.RejectUnknownMembers(false)); err != nil {
		return nil, fmt.Errorf("read @effect/tsgo's schema: %w", err)
	}

	names := slices.Sorted(maps.Keys(schema.Definitions.Severity.Properties))
	if len(names) == 0 {
		return nil, errors.New("@effect/tsgo's schema names no diagnostic")
	}

	return []byte(strings.Join(names, "\n") + "\n"), nil
}

// installed fails unless modules holds the package at its pinned version.
func (k *Kit) installed(modules, name string) error {
	i := slices.IndexFunc(k.Toolchain.Packages, func(p Package) bool { return p.Name == name })
	if i < 0 {
		return fmt.Errorf("toolchain.yaml pins no %s", name)
	}

	data, err := readModule(modules, name+"/package.json")
	if err != nil {
		return err
	}

	var manifest struct {
		Version string `json:"version"`
	}

	if err = json.Unmarshal(data, &manifest, json.RejectUnknownMembers(false)); err != nil {
		return fmt.Errorf("read %s's package.json: %w", name, err)
	}

	if want := k.Toolchain.Packages[i].Version; manifest.Version != want {
		return fmt.Errorf("%s %s is installed, and toolchain.yaml pins %s: pin it in testdata/tools and run pnpm install", name, manifest.Version, want)
	}

	return nil
}

func readModule(modules, file string) ([]byte, error) {
	root, err := os.OpenRoot(modules)
	if err != nil {
		return nil, fmt.Errorf("the TypeScript tools are not installed: %w", err)
	}

	data, err := root.ReadFile(file)

	return data, errors.Join(err, root.Close())
}
