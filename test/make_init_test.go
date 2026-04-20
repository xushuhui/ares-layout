package test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestSliceMapInitializationUsesMake(t *testing.T) {
	violations := make([]string, 0)
	fset := token.NewFileSet()

	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		node, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}

		ast.Inspect(node, func(n ast.Node) bool {
			compositeLit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}

			switch compositeLit.Type.(type) {
			case *ast.ArrayType, *ast.MapType:
				pos := fset.Position(compositeLit.Pos())
				violations = append(violations, fmt.Sprintf("%s:%d:%d", path, pos.Line, pos.Column))
			}

			return true
		})

		return nil
	})
	if err != nil {
		t.Fatalf("walk source files failed: %v", err)
	}

	if len(violations) > 0 {
		t.Fatalf("found slice/map composite literals, please use make instead:\n%s", strings.Join(violations, "\n"))
	}
}
