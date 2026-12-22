package poker

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	modulePath = "github.com/mathsant/pokerbagres-web"
	// enginePath prefixes the engine's own subpackages, the only project
	// packages the engine may import.
	enginePath = modulePath + "/internal/poker/"
)

// engineDirs are the engine packages checked by TestPurity, relative to this one.
var engineDirs = []string{".", "card", "eval"}

// forbiddenImport reports whether a non-test file of the engine may not import path.
func forbiddenImport(path string) bool {
	if strings.HasPrefix(path, enginePath) {
		return false
	}
	exact := []string{"net", "time", "log", "math/rand", "math/rand/v2", "crypto/rand", "os"}
	if slices.Contains(exact, path) {
		return true
	}
	prefixes := []string{"net/", "database/", "log/", modulePath}
	for _, p := range prefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

func TestPurity(t *testing.T) {
	var files []string
	for _, dir := range engineDirs {
		matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, matches...)
	}
	fset := token.NewFileSet()
	checked := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if forbiddenImport(path) {
				t.Errorf("%s imports %q: the poker engine must not depend on network, database, clock, log, randomness, os or project packages outside internal/poker", name, path)
			}
		}
	}
	if checked < len(engineDirs) {
		t.Fatalf("checked %d files, want at least one per engine package", checked)
	}
}
