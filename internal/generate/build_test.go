package generate_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gitkumi/snowflake/internal/generate"
	"github.com/gitkumi/snowflake/internal/initialize"
)

// TestGeneratedResourcesBuild scaffolds a real project per database, generates
// resources covering every field type and compiles the result.
func TestGeneratedResourcesBuild(t *testing.T) {
	if testing.Short() {
		t.Skip("builds full projects")
	}
	if _, err := exec.LookPath("sqlc"); err != nil {
		t.Skip("sqlc is not installed")
	}

	resources := []generate.GenerateInput{
		{Name: "Empty", Plural: "empties"},
		// A single field makes sqlc take a plain argument instead of a struct.
		{Name: "OneString", Plural: "one_strings", RawFields: []string{"type:string"}},
		{Name: "OneText", Plural: "one_texts", RawFields: []string{"v:text"}},
		{Name: "OneInt", Plural: "one_ints", RawFields: []string{"v:int"}},
		{Name: "OneBigint", Plural: "one_bigints", RawFields: []string{"v:bigint"}},
		{Name: "OneBool", Plural: "one_bools", RawFields: []string{"v:bool"}},
		{Name: "OneFloat", Plural: "one_floats", RawFields: []string{"v:float"}},
		{Name: "OneTimestamp", Plural: "one_timestamps", RawFields: []string{"v:timestamp"}},
		// The first field is required and the rest are nullable.
		{Name: "blog-post", Plural: "blog_posts", RawFields: []string{
			"author_id:int", "title:string", "body:text", "views:int", "likes:bigint",
			"published:bool", "score:float", "published_at:timestamp",
		}},
		{Name: "Reminder", Plural: "reminders", RawFields: []string{"remind_at:timestamp", "note:text"}},
		{Name: "Setting", Plural: "settings", RawFields: []string{"enabled:bool", "label:string"}},
		{Name: "Reading", Plural: "readings", RawFields: []string{"amount:float", "label:string"}},
		{Name: "Ledger", Plural: "ledgers", RawFields: []string{"total:bigint", "label:string"}},
	}

	for _, database := range []initialize.Database{
		initialize.DatabasePostgres,
		initialize.DatabaseMySQL,
		initialize.DatabaseMariaDB,
		initialize.DatabaseSQLite3,
	} {
		t.Run(database.String(), func(t *testing.T) {
			t.Parallel()

			cfg := &initialize.Config{
				Quiet:     true,
				Name:      "acme",
				Database:  database,
				OutputDir: t.TempDir(),
			}
			if err := initialize.Generate(cfg); err != nil {
				t.Fatal(err)
			}

			projectDir := filepath.Join(cfg.OutputDir, cfg.Name)
			runIn(t, projectDir, "go", "mod", "init", cfg.Name)

			for _, input := range resources {
				input.ProjectDir = projectDir
				input.Quiet = true
				if err := generate.Run(input); err != nil {
					t.Fatalf("generate %s: %v", input.Name, err)
				}
			}

			// SQLite needs no server, so the handlers can be exercised as well.
			if database == initialize.DatabaseSQLite3 {
				src, err := os.ReadFile(filepath.Join("testdata", "resource_test.go.txt"))
				if err != nil {
					t.Fatal(err)
				}
				dst := filepath.Join(projectDir, "cmd", "app", "handlers", "resource_test.go")
				if err := os.WriteFile(dst, src, 0666); err != nil {
					t.Fatal(err)
				}
			}

			runIn(t, projectDir, "go", "mod", "tidy")
			runIn(t, projectDir, "go", "vet", "./...")
			if database == initialize.DatabaseSQLite3 {
				runIn(t, projectDir, "go", "test", "./cmd/app/handlers")
			}
		})
	}
}

func runIn(t *testing.T, dir string, name string, args ...string) {
	t.Helper()

	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}
