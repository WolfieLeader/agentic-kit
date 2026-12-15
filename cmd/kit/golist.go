package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// goPackage is what go list -json says of a package of the module.
type goPackage struct {
	// Dir is the package's folder, relative to go.mod with forward slashes
	// once goPackages returns it.
	Dir        string `json:"Dir"`
	ImportPath string `json:"ImportPath"`
	// GoFiles and CgoFiles are the files the build compiles, TestGoFiles and
	// XTestGoFiles the test files, and IgnoredGoFiles those a build
	// constraint leaves out with the tags of the listing.
	GoFiles        []string `json:"GoFiles"`
	CgoFiles       []string `json:"CgoFiles"`
	TestGoFiles    []string `json:"TestGoFiles"`
	XTestGoFiles   []string `json:"XTestGoFiles"`
	IgnoredGoFiles []string `json:"IgnoredGoFiles"`
	Imports        []string `json:"Imports"`
	TestImports    []string `json:"TestImports"`
	XTestImports   []string `json:"XTestImports"`
}

// sources returns the files the build compiles.
func (p *goPackage) sources() []string { return append(slices.Clip(p.GoFiles), p.CgoFiles...) }

// testFiles returns the test files the listing builds.
func (p *goPackage) testFiles() []string {
	return append(slices.Clip(p.TestGoFiles), p.XTestGoFiles...)
}

// goPackages lists the packages of the module, with the build tags given:
// what ./... matches, which leaves out testdata folders, folders whose name
// begins with _ or a dot, and modules of their own. A package that does not
// build is listed too.
func (c *checker) goPackages(ctx context.Context, tags string) ([]goPackage, error) {
	stdout, stderr, err := execute(ctx, c.module, "", nil, "go", "list", "-e", "-tags="+tags,
		"-json=Dir,ImportPath,GoFiles,CgoFiles,TestGoFiles,XTestGoFiles,IgnoredGoFiles,Imports,TestImports,XTestImports", "./...")
	if err != nil {
		return nil, failure(stdout, stderr, err)
	}

	var packages []goPackage

	decoder := jsontext.NewDecoder(strings.NewReader(stdout))

	for {
		var p goPackage
		if err = json.UnmarshalDecode(decoder, &p); errors.Is(err, io.EOF) {
			return packages, nil
		} else if err != nil {
			return nil, fmt.Errorf("read go list: %w", err)
		}

		rel, err := filepath.Rel(c.module, p.Dir)
		if err != nil {
			return nil, fmt.Errorf("read go list: %w", err)
		}

		p.Dir = filepath.ToSlash(rel)
		packages = append(packages, p)
	}
}

// parseGo parses a file of a listed package, relative to go.mod, and returns
// the file set its positions are in. Positions name the file relative to
// go.mod.
func (c *checker) parseGo(dir, name string) (*ast.File, *token.FileSet, error) {
	rel := filepath.ToSlash(filepath.Join(dir, name))

	source, err := c.readModule(rel)
	if err != nil {
		return nil, nil, err
	}

	files := token.NewFileSet()

	file, err := parser.ParseFile(files, rel, source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", rel, err)
	}

	return file, files, nil
}

// readModule reads a file of the project, relative to go.mod.
func (c *checker) readModule(name string) ([]byte, error) {
	root, err := os.OpenRoot(c.module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	data, err := root.ReadFile(name)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("read %s: %w", name, err), root.Close())
	}

	return data, root.Close()
}

// imported returns the name a file calls an import by, or "" when the file
// does not import the path. A dot or blank import has no name to call.
func imported(file *ast.File, importPath string) string {
	for _, spec := range file.Imports {
		if strings.Trim(spec.Path.Value, `"`) != importPath {
			continue
		}

		if spec.Name != nil {
			return spec.Name.Name
		}

		return assumedName(importPath)
	}

	return ""
}

// assumedName is the name goimports assumes a package of the path has: its
// last element, or the one before a major version, less a go- prefix and
// everything from the first character an identifier cannot hold, so
// testcontainers-go is testcontainers (x/tools v0.54.0,
// internal/imports/fix.go:1380-1395).
func assumedName(importPath string) string {
	base := path.Base(importPath)
	if version, isVersion := strings.CutPrefix(base, "v"); isVersion && path.Dir(importPath) != "." {
		if _, err := strconv.Atoi(version); err == nil {
			base = path.Base(path.Dir(importPath))
		}
	}

	base = strings.TrimPrefix(base, "go-")
	if i := strings.IndexFunc(base, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' }); i >= 0 {
		base = base[:i]
	}

	return base
}
