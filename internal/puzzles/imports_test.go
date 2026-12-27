package puzzles_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Puzzles share components, never each other's modules (ADR 0006). Every
// package under internal/puzzles/<module> belongs to that Puzzle's module,
// apart from this registry and gendefs, which reach every module by design.
// Code more than one Puzzle uses lives outside internal/puzzles, in a shared
// component such as the engine, internal/cube or the Stage library.

// TestNoPuzzleModuleImportsAnother fails if a Puzzle's module, in its code or
// in its tests, imports another Puzzle's module, as go list reports its
// imports.
func TestNoPuzzleModuleImportsAnother(t *testing.T) {
	if got := siblingImports(t, nil); len(got) > 0 {
		t.Errorf("Puzzle modules import each other's, where they should share a component (ADR 0006):\n%s", strings.Join(got, "\n"))
	}
}

// TestTheImportRuleCatchesAPlantedSiblingImport is a test of the test
// above: a file planted in a Puzzle module that imports another Puzzle's
// module, in its code or in its tests, breaks the rule.
func TestTheImportRuleCatchesAPlantedSiblingImport(t *testing.T) {
	got := siblingImports(t, map[string]string{
		"pyraminx/planted.go":     "package pyraminx\n\nimport _ \"github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3\"\n",
		"cube2x2/planted_test.go": "package cube2x2_test\n\nimport _ \"github.com/stevemiketa/rubiks-tutor/internal/puzzles/pyraminx\"\n",
	})
	want := []string{
		"cube2x2 imports github.com/stevemiketa/rubiks-tutor/internal/puzzles/pyraminx",
		"pyraminx imports github.com/stevemiketa/rubiks-tutor/internal/puzzles/cube3x3",
	}
	if !slices.Equal(got, want) {
		t.Errorf("with sibling imports planted, the rule found %q; want %q", got, want)
	}
}

// puzzlesPath is the import path of this registry, under which each Puzzle's
// module is a directory.
const puzzlesPath = "github.com/stevemiketa/rubiks-tutor/internal/puzzles"

// exempt lists the directories under internal/puzzles that aren't a
// Puzzle's module: the registry itself, "", and gendefs.
var exempt = []string{"", "gendefs"}

// moduleOf returns the directory under internal/puzzles that holds the
// package with this import path, such as "cube3x3", and whether it is under
// internal/puzzles at all. The registry's directory is "".
func moduleOf(importPath string) (string, bool) {
	if importPath == puzzlesPath {
		return "", true
	}
	rest, ok := strings.CutPrefix(importPath, puzzlesPath+"/")
	if !ok {
		return "", false
	}
	module, _, _ := strings.Cut(rest, "/")
	return module, true
}

// siblingImports lists each import of one Puzzle's module by another's,
// sorted, as "cube2x2 imports <path>". It reads the imports from go list run
// over internal/puzzles, with any planted files added: each is a path
// relative to internal/puzzles and its content, added through go list's
// overlay so that nothing on disk changes.
func siblingImports(t *testing.T, planted map[string]string) []string {
	t.Helper()
	args := []string{"list", "-e", "-json=ImportPath,Imports,TestImports,XTestImports,Error"}
	if len(planted) > 0 {
		args = append(args, "-overlay="+overlay(t, planted))
	}
	out, err := exec.Command("go", append(args, "./...")...).Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	var found []string
	for dec := json.NewDecoder(bytes.NewReader(out)); ; {
		var pkg struct {
			ImportPath                         string
			Imports, TestImports, XTestImports []string
			Error                              *struct{ Err string }
		}
		if err := dec.Decode(&pkg); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if pkg.Error != nil {
			t.Fatalf("go list %s: %s", pkg.ImportPath, pkg.Error.Err)
		}
		module, _ := moduleOf(pkg.ImportPath)
		if slices.Contains(exempt, module) {
			continue
		}
		for _, imp := range slices.Concat(pkg.Imports, pkg.TestImports, pkg.XTestImports) {
			if other, ok := moduleOf(imp); ok && other != module && !slices.Contains(exempt, other) {
				found = append(found, module+" imports "+imp)
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// overlay writes the planted files, and an overlay for go list that adds
// each one to internal/puzzles, to a temporary directory, and returns the
// overlay's path.
func overlay(t *testing.T, planted map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	replace := map[string]string{}
	for i, name := range slices.Sorted(maps.Keys(planted)) {
		file := filepath.Join(dir, fmt.Sprintf("planted%d.go", i))
		if err := os.WriteFile(file, []byte(planted[name]), 0o644); err != nil {
			t.Fatal(err)
		}
		replace[filepath.Join(here, filepath.FromSlash(name))] = file
	}
	data, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
