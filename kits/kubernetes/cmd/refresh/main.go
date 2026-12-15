// Command refresh rewrites the files the Kubernetes kit takes from its tools:
// kube-linter's list of built-in checks, from the kube-linter on PATH, and
// the archive of kubeconform schemas, from the repository and commit
// decisions.yaml names. Run it from kits/kubernetes after a pin changes:
//
//	go run ./cmd/refresh
//
// The schemas need the network and git.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"

	kubernetes "github.com/WolfieLeader/agentic-kit/kits/kubernetes"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "refresh:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	k, err := kubernetes.Load()
	if err != nil {
		return err
	}

	out, err := os.OpenRoot(".")
	if err != nil {
		return fmt.Errorf("open the kit folder: %w", err)
	}

	return errors.Join(checks(ctx, k, out), schemas(ctx, k, out), out.Close())
}

// checks writes the built-in checks of the kube-linter release decisions.yaml
// pins, sorted by name, as kube-linter prints them.
func checks(ctx context.Context, k *kubernetes.Kit, out *os.Root) error {
	version, err := exec.CommandContext(ctx, "kube-linter", "version").Output()
	if err != nil {
		return fmt.Errorf("kube-linter version: %w", err)
	}

	if got := "v" + strings.TrimSpace(string(version)); got != k.KubeLinter {
		return fmt.Errorf("kube-linter on PATH is %s, decisions.yaml pins %s", got, k.KubeLinter)
	}

	listed, err := exec.CommandContext(ctx, "kube-linter", "checks", "list", "--format", "json").Output()
	if err != nil {
		return fmt.Errorf("kube-linter checks list: %w", err)
	}

	var list []map[string]any
	if err = json.Unmarshal(listed, &list); err != nil {
		return fmt.Errorf("read kube-linter's checks: %w", err)
	}

	slices.SortFunc(list, func(a, b map[string]any) int { return strings.Compare(fmt.Sprint(a["name"]), fmt.Sprint(b["name"])) })

	data, err := json.Marshal(list, json.Deterministic(true))
	if err != nil {
		return err
	}

	return out.WriteFile(kubernetes.LinterChecksFile, append(data, '\n'), 0o644)
}

// schemas writes the archive of the schemas kubeconform validates against
// from a checkout of the folder decisions.yaml names.
func schemas(ctx context.Context, k *kubernetes.Kit, out *os.Root) error {
	dir, err := os.MkdirTemp("", "kubernetes-schemas-")
	if err != nil {
		return err
	}

	archive, kept, err := checkout(ctx, k, dir)
	if err = errors.Join(err, os.RemoveAll(dir)); err != nil {
		return err
	}

	if err = out.MkdirAll(path.Dir(k.Schemas.Archive), 0o755); err != nil {
		return err
	}

	fmt.Printf("%s: %d kinds, %d bytes\n", k.Schemas.Archive, kept, len(archive))

	return out.WriteFile(k.Schemas.Archive, archive, 0o644)
}

// checkout fetches the schema folder at the pinned commit into dir, and
// returns its archive and the number of kinds in it.
func checkout(ctx context.Context, k *kubernetes.Kit, dir string) ([]byte, int, error) {
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"remote", "add", "origin", k.Schemas.Repository},
		{"sparse-checkout", "set", "--no-cone", "/" + k.Schemas.Folder + "/"},
		{"fetch", "--quiet", "--depth=1", "--filter=blob:none", "origin", k.Schemas.Commit},
		{"checkout", "--quiet", "FETCH_HEAD"},
	} {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = dir

		if said, err := cmd.CombinedOutput(); err != nil {
			return nil, 0, fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, said)
		}
	}

	folder, err := os.OpenRoot(dir + "/" + k.Schemas.Folder)
	if err != nil {
		return nil, 0, err
	}

	archive, kept, err := pack(folder)

	return archive, kept, errors.Join(err, folder.Close())
}

// pack archives every kind of the folder, lists and the shared meta types
// left out, in a gzip'd tar with fixed times, so the same commit gives the
// same bytes.
func pack(folder *os.Root) ([]byte, int, error) {
	entries, err := fsReadDir(folder)
	if err != nil {
		return nil, 0, err
	}

	var buf bytes.Buffer

	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, 0, err
	}

	tw := tar.NewWriter(zw)
	kept := 0

	for _, name := range entries {
		var data []byte

		if data, err = folder.ReadFile(name); err != nil {
			return nil, 0, err
		}

		// A kind's schema names its group, version and kind; the schemas of
		// the types they share, such as a probe, do not.
		if !kubernetes.VendoredSchema(name) || !bytes.Contains(data, []byte("x-kubernetes-group-version-kind")) {
			continue
		}

		header := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(data)), Typeflag: tar.TypeReg, Format: tar.FormatPAX}
		if err = tw.WriteHeader(header); err != nil {
			return nil, 0, err
		}

		if _, err = tw.Write(data); err != nil {
			return nil, 0, err
		}

		kept++
	}

	if kept == 0 {
		return nil, 0, errors.New("the schema folder holds no kind")
	}

	if err = errors.Join(tw.Close(), zw.Close()); err != nil {
		return nil, 0, err
	}

	return buf.Bytes(), kept, nil
}

// fsReadDir lists the files of a folder, sorted.
func fsReadDir(folder *os.Root) ([]string, error) {
	f, err := folder.Open(".")
	if err != nil {
		return nil, err
	}

	names, err := f.Readdirnames(-1)
	slices.Sort(names)

	return names, errors.Join(err, f.Close())
}
