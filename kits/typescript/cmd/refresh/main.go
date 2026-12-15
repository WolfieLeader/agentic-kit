// Command refresh rewrites the files the TypeScript kit takes from its tools
// and its decisions: the rule list of the pinned oxlint, the diagnostic list
// of the pinned @effect/tsgo, and each rules/<set>.yaml from
// decisions/<set>.txt. After a pin changes in toolchain.yaml and
// testdata/tools, run it from kits/typescript:
//
//	pnpm install --dir testdata/tools
//	go run ./cmd/refresh
//
// then decide each rule the completeness tests name in its decisions file,
// and run it again.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	typescript "github.com/WolfieLeader/agentic-kit/kits/typescript"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "refresh:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	k, err := typescript.Built()
	if err != nil {
		return err
	}

	modules, err := filepath.Abs(typescript.ToolsModules)
	if err != nil {
		return err
	}

	out, err := os.OpenRoot(".")
	if err != nil {
		return fmt.Errorf("open the kit folder: %w", err)
	}

	return errors.Join(lists(ctx, k, modules, out), rules(out), out.Close())
}

// lists writes what the pinned tools list.
func lists(ctx context.Context, k *typescript.Kit, modules string, out *os.Root) error {
	rules, err := k.ListOxlintRules(ctx, modules)
	if err != nil {
		return err
	}

	diagnostics, err := k.ListEffectDiagnostics(modules)
	if err != nil {
		return err
	}

	return errors.Join(
		write(out, typescript.OxlintRulesFile, rules),
		write(out, typescript.EffectDiagnosticsFile, diagnostics),
	)
}

// rules renders each rules file from its decisions.
func rules(out *os.Root) error {
	files, err := fs.Glob(out.FS(), typescript.Decisions+"/*.txt")
	if err != nil {
		return err
	}

	if len(files) == 0 {
		return errors.New("no decisions here: run refresh from kits/typescript")
	}

	for _, file := range files {
		src, readErr := out.ReadFile(file)
		if readErr != nil {
			return readErr
		}

		set := strings.TrimSuffix(path.Base(file), ".txt")

		data, renderErr := typescript.RenderDecisions(set, src)
		if renderErr != nil {
			return renderErr
		}

		if err = write(out, "rules/"+set+".yaml", data); err != nil {
			return err
		}
	}

	return nil
}

func write(out *os.Root, name string, data []byte) error {
	fmt.Println("wrote", name)

	return out.WriteFile(name, data, 0o644)
}
