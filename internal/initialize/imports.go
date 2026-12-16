package initialize

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"strconv"
)

// packageNames lists the packages in the templates whose name is not the last
// part of their path.
var packageNames = map[string]string{
	"github.com/wneessen/go-mail":             "mail",
	"github.com/jackc/pgx/v5":                 "pgx",
	"cloud.google.com/go/secretmanager/apiv1": "secretmanager",
}

// removeUnusedImports drops the imports that a Go file does not use, so that a
// template can list all of its imports without conditions.
//
// goimports runs too late for this: go mod tidy comes first, and fails on a
// package that the project does not have.
func removeUnusedImports(filename string, src []byte) ([]byte, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		return nil, err
	}

	used := map[string]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok {
			// Obj is set for a name that the file declares, such as a variable
			// that shares its name with a package.
			if ident, ok := selector.X.(*ast.Ident); ok && ident.Obj == nil {
				used[ident.Name] = true
			}
		}
		return true
	})

	unused := map[int]bool{}
	for _, spec := range file.Imports {
		name, err := importName(spec)
		if err != nil {
			return nil, err
		}
		if name != "_" && name != "." && !used[name] {
			unused[fset.Position(spec.Pos()).Line] = true
		}
	}
	if len(unused) == 0 {
		return src, nil
	}

	var kept []byte
	line := 0
	for text := range bytes.Lines(src) {
		line++
		if !unused[line] {
			kept = append(kept, text...)
		}
	}
	return kept, nil
}

var majorVersion = regexp.MustCompile(`^v[0-9]+$`)

// importName returns the name that a file uses for an import.
func importName(spec *ast.ImportSpec) (string, error) {
	if spec.Name != nil {
		return spec.Name.Name, nil
	}
	importPath, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return "", err
	}
	if name, ok := packageNames[importPath]; ok {
		return name, nil
	}
	name := path.Base(importPath)
	if majorVersion.MatchString(name) {
		name = path.Base(path.Dir(importPath))
	}
	return name, nil
}
