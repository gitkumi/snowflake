package initialize_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gitkumi/snowflake/internal/initialize"
)

// combinations returns every set of parts that the generator should accept.
func combinations() []initialize.Config {
	var configs []initialize.Config
	for _, cloud := range initialize.AllClouds {
		for _, database := range cloud.Databases() {
			for _, jobs := range initialize.AllJobProcessors {
				if jobs != initialize.JobProcessorNone && database != initialize.DatabasePostgres {
					continue
				}
				for bits := range 16 {
					smtp, storage, templ, dashboards := bits&1 != 0, bits&2 != 0, bits&4 != 0, bits&8 != 0
					cfg := initialize.Config{
						Quiet:               true,
						Name:                "acme",
						Module:              "github.com/you/acme",
						Cloud:               cloud,
						Database:            database,
						JobProcessor:        jobs,
						SMTP:                smtp,
						Storage:             storage,
						Templ:               templ,
						DevDBDashboard:      dashboards && database != initialize.DatabaseNone,
						DevMailboxDashboard: dashboards && smtp,
						DevStorageDashboard: dashboards && storage,
						DevJobsDashboard:    dashboards && jobs != initialize.JobProcessorNone,
					}
					// A dashboard turns on templ, and needs a part to show, so
					// these two would repeat another set.
					if cfg.HasDashboard() != dashboards || dashboards && templ {
						continue
					}
					configs = append(configs, cfg)
				}
			}
		}
	}
	return configs
}

// The smoke test compiles a few sets of parts. This looks at all of them for what
// goes wrong most when a template has many conditions: a file that does not
// parse, an import that nothing uses, and a package that nothing imports.
func TestEveryCombination(t *testing.T) {
	for _, cfg := range combinations() {
		name := fmt.Sprintf("%s/%s/jobs=%s/smtp=%t/storage=%t/templ=%t/dashboards=%t",
			cfg.Cloud, cfg.Database, cfg.JobProcessor,
			cfg.SMTP, cfg.Storage, cfg.Templ, cfg.HasDashboard())
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			projectDir := generateProject(t, cfg)
			if err := assertInternalImportsResolve(projectDir, cfg.Module); err != nil {
				t.Error(err)
			}
			err := filepath.WalkDir(projectDir, func(file string, entry fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if entry.IsDir() {
					for _, problem := range importProblems(t, file) {
						t.Error(strings.TrimPrefix(problem, projectDir))
					}
					return nil
				}
				// What a template prints for a value that is not there.
				if strings.Contains(mustReadFile(t, file), "<no value>") {
					t.Errorf("%s has a template value that does not exist", file)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

var majorVersion = regexp.MustCompile(`^v[0-9]+$`)

// packageNames lists the packages whose name is not the last part of their path.
var packageNames = map[string]string{
	"github.com/wneessen/go-mail":             "mail",
	"github.com/jackc/pgx/v5":                 "pgx",
	"cloud.google.com/go/secretmanager/apiv1": "secretmanager",
}

// importProblems returns, for the Go files in a folder, the imports that a file
// does not use and the packages that it uses and does not import.
func importProblems(t *testing.T, dir string) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}

	var problems []string
	files := map[string]*ast.File{}
	// A name that the package declares in any of its files is not an import.
	declared := map[string]bool{}
	for _, path := range paths {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		files[path] = file
		addDeclaredNames(declared, file)
	}

	for path, file := range files {
		used := map[string]bool{}
		imported := map[string]bool{}
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			imported[importName(spec, importPath)] = true
		}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := selector.X.(*ast.Ident)
			if !ok {
				return true
			}
			used[pkg.Name] = true
			if !imported[pkg.Name] && !declared[pkg.Name] {
				problems = append(problems, fmt.Sprintf("%s uses %s.%s and does not import it", path, pkg.Name, selector.Sel.Name))
			}
			return true
		})
		for name := range imported {
			if !used[name] && name != "_" {
				problems = append(problems, fmt.Sprintf("%s imports %s and does not use it", path, name))
			}
		}
	}
	slices.Sort(problems)
	return slices.Compact(problems)
}

func importName(spec *ast.ImportSpec, importPath string) string {
	if spec.Name != nil {
		return spec.Name.Name
	}
	if name, ok := packageNames[importPath]; ok {
		return name
	}
	name := path.Base(importPath)
	if majorVersion.MatchString(name) {
		name = path.Base(path.Dir(importPath))
	}
	return name
}

// addDeclaredNames adds every name that the file declares anywhere, such as its
// variables, parameters and receivers.
func addDeclaredNames(names map[string]bool, file *ast.File) {
	add := func(idents ...*ast.Ident) {
		for _, ident := range idents {
			names[ident.Name] = true
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.Field:
			add(node.Names...)
		case *ast.ValueSpec:
			add(node.Names...)
		case *ast.TypeSpec:
			add(node.Name)
		case *ast.FuncDecl:
			add(node.Name)
		case *ast.AssignStmt:
			for _, left := range node.Lhs {
				if ident, ok := left.(*ast.Ident); ok {
					add(ident)
				}
			}
		case *ast.RangeStmt:
			for _, expr := range []ast.Expr{node.Key, node.Value} {
				if ident, ok := expr.(*ast.Ident); ok {
					add(ident)
				}
			}
		}
		return true
	})
}
