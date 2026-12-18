// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validation

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestStringMatchPatternsCompile compiles every pattern written into a StringMatch or StringDoesNotMatch call in the provider. Those patterns are
// only compiled the first time a value is checked, so without this test a broken one would only show up when someone used that field.
func TestStringMatchPatternsCompile(t *testing.T) {
	fset := token.NewFileSet()
	checked, skipped := 0, 0

	err := filepath.WalkDir("../..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}

		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if !bytes.Contains(src, []byte("StringMatch(")) && !bytes.Contains(src, []byte("StringDoesNotMatch(")) {
			return nil
		}

		f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
		if err != nil {
			return err
		}

		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 2 {
				return true
			}

			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "StringMatch" && sel.Sel.Name != "StringDoesNotMatch") {
				return true
			}

			pattern, ok := literalString(call.Args[0])
			if !ok {
				skipped++
				return true
			}

			checked++
			if _, err := regexp.Compile(pattern); err != nil {
				t.Errorf("%s: %v", fset.Position(call.Pos()), err)
			}

			return true
		})

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("compiled %d patterns, skipped %d that are not written out in full", checked, skipped)
}

// literalString returns the text of a string literal, or of string literals joined with +.
func literalString(expr ast.Expr) (string, bool) {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}

		s, err := strconv.Unquote(e.Value)

		return s, err == nil
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}

		left, ok := literalString(e.X)
		if !ok {
			return "", false
		}

		right, ok := literalString(e.Y)

		return left + right, ok
	case *ast.ParenExpr:
		return literalString(e.X)
	}

	return "", false
}
