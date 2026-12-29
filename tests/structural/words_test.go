package structural

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"remarkablepro-common/archtest"
)

// grades are words that give a strength a grade. How strong the computer is against people was not measured, so the
// app may name them only to say that there are none (FR-085).
var grades = regexp.MustCompile(`(?i)\b(?:kyu|dan)\b`)

// allowed is the one sentence with them.
const allowed = "They are no kyu or dan grades."

// graded are the texts of Go files that give one.
func graded(root fs.FS) (out []string, err error) {
	err = fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		body, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, body, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING && grades.MatchString(strings.ReplaceAll(l.Value, allowed, "")) {
				out = append(out, path+": "+l.Value)
			}
			return true
		})
		return nil
	})
	return out, err
}

// FR-085: no text of the app gives the computer a grade.
func TestNoGrades(t *testing.T) {
	t.Parallel()
	found, err := graded(os.DirFS(filepath.Join("..", "..", "internal")))
	if err != nil || len(found) != 0 {
		t.Errorf("found %q, %v", found, err)
	}
}

// NFR-NET-001.
func TestNoNetwork(t *testing.T) {
	t.Parallel()
	archtest.Offline(t, filepath.Join("..", ".."), "./cmd/inkgo")
}

// The guard finds what is planted for it.
func TestTheGuardBites(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		text string
		want int
	}{
		"a grade":            {"package a\nconst s = \"About 9 kyu.\"\n", 1},
		"that there is none": {"package a\nconst s = \"" + allowed + "\"\n", 0},
		"in a comment":       {"// a dan\npackage a\n", 0},
		"in another word":    {"package a\nconst s = \"No danger.\"\n", 0},
	} {
		found, err := graded(fstest.MapFS{"a.go": {Data: []byte(c.text)}})
		if err != nil || len(found) != c.want {
			t.Errorf("%s: %q, %v", name, found, err)
		}
	}
}
