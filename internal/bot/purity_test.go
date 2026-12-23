package bot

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
	// enginePath prefixes the only project packages a bot may import.
	enginePath = modulePath + "/internal/poker"
)

// forbiddenImport reports whether a non-test file of this package may not
// import path. math/rand/v2 is allowed: the generator comes in as a parameter.
func forbiddenImport(path string) bool {
	if path == enginePath || strings.HasPrefix(path, enginePath+"/") {
		return false
	}
	exact := []string{"net", "time", "log", "math/rand", "crypto/rand", "os"}
	if slices.Contains(exact, path) {
		return true
	}
	prefixes := []string{"net/", "database/", "log/", "os/", modulePath}
	for _, p := range prefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

func TestPurity(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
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
				t.Errorf("%s imports %q: bots must not depend on network, database, clock, log, os or project packages outside internal/poker", name, path)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no source file checked")
	}
}

func TestForbiddenImport(t *testing.T) {
	for path, want := range map[string]bool{
		"github.com/mathsant/pokerbagres-web/internal/poker":      false,
		"github.com/mathsant/pokerbagres-web/internal/poker/eval": false,
		"math/rand/v2": false,
		"time":         true,
		"crypto/rand":  true,
		"log/slog":     true,
		"github.com/mathsant/pokerbagres-web/internal/table":  true,
		"github.com/mathsant/pokerbagres-web/internal/pokerx": true,
	} {
		if got := forbiddenImport(path); got != want {
			t.Errorf("forbiddenImport(%q) = %v, want %v", path, got, want)
		}
	}
}
