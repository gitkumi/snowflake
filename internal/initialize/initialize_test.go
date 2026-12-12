package initialize_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/gitkumi/snowflake/internal/initialize"
)

func TestGenerateVariants(t *testing.T) {
	tests := []struct {
		name string
		cfg  initialize.Config
	}{
		{
			name: "no_db",
			cfg: initialize.Config{
				Quiet:               true,
				Name:                "acme",
				Database:            initialize.DatabaseNone,
				Git:                 false,
				SMTP:                true,
				Storage:             true,
				DevMailboxDashboard: true,
				DevStorageDashboard: true,
			},
		},
		{
			name: "sqlite3",
			cfg: initialize.Config{
				Quiet:               true,
				Name:                "acme",
				Database:            initialize.DatabaseSQLite3,
				Git:                 false,
				SMTP:                true,
				Storage:             true,
				DevMailboxDashboard: true,
				DevStorageDashboard: true,
			},
		},
		{
			name: "postgres",
			cfg: initialize.Config{
				Quiet:               true,
				Name:                "acme",
				Database:            initialize.DatabasePostgres,
				Git:                 false,
				SMTP:                true,
				Storage:             true,
				DevDBDashboard:      true,
				DevMailboxDashboard: true,
				DevStorageDashboard: true,
			},
		},
		{
			name: "mysql",
			cfg: initialize.Config{
				Quiet:               true,
				Name:                "acme",
				Database:            initialize.DatabaseMySQL,
				Git:                 false,
				SMTP:                true,
				Storage:             true,
				DevMailboxDashboard: true,
				DevStorageDashboard: true,
			},
		},
		{
			name: "mariadb",
			cfg: initialize.Config{
				Quiet:               true,
				Name:                "acme",
				Database:            initialize.DatabaseMariaDB,
				Git:                 false,
				SMTP:                true,
				Storage:             true,
				DevMailboxDashboard: true,
				DevStorageDashboard: true,
			},
		},
		{
			name: "no_smtp",
			cfg: initialize.Config{
				Quiet:               true,
				Name:                "acme",
				Database:            initialize.DatabaseSQLite3,
				Git:                 false,
				SMTP:                false,
				Storage:             true,
				DevStorageDashboard: true,
			},
		},
		{
			name: "no_storage",
			cfg: initialize.Config{
				Quiet:               true,
				Name:                "acme",
				Database:            initialize.DatabaseSQLite3,
				Git:                 false,
				SMTP:                true,
				Storage:             false,
				DevMailboxDashboard: true,
			},
		},
		{
			name: "storage_no_dashboard",
			cfg: initialize.Config{
				Quiet:               true,
				Name:                "acme",
				Database:            initialize.DatabaseSQLite3,
				Git:                 false,
				SMTP:                false,
				Storage:             true,
				DevStorageDashboard: false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.cfg
			cfg.OutputDir = t.TempDir()

			if err := initialize.Generate(&cfg); err != nil {
				t.Fatal(err)
			}

			projectDir := filepath.Join(cfg.OutputDir, cfg.Name)
			if _, err := os.Stat(projectDir); os.IsNotExist(err) {
				t.Fatal("project directory not created")
			}
		})
	}
}

func TestGenerateTempl(t *testing.T) {
	tmpDir := t.TempDir()

	err := initialize.Generate(&initialize.Config{
		Quiet:     true,
		Name:      "acme",
		Database:  initialize.DatabaseNone,
		OutputDir: tmpDir,
		Git:       false,
		Templ:     true,
	})
	if err != nil {
		t.Fatal(err)
	}

	projectDir := filepath.Join(tmpDir, "acme")
	if _, err := os.Stat(projectDir); os.IsNotExist(err) {
		t.Fatal("project directory not created")
	}

	// Check templ files exist
	templFiles := []string{
		filepath.Join(projectDir, "internal", "html", "pages", "index.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "button.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "dev_page.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "field.templ"),
		filepath.Join(projectDir, "cmd", "app", "handlers", "page_handler.go"),
	}
	for _, f := range templFiles {
		if _, err := os.Stat(f); os.IsNotExist(err) {
			t.Fatalf("templ file not created at %s", f)
		}
	}
}

func TestGenerateNoTempl(t *testing.T) {
	tmpDir := t.TempDir()

	err := initialize.Generate(&initialize.Config{
		Quiet:     true,
		Name:      "acme",
		Database:  initialize.DatabaseNone,
		OutputDir: tmpDir,
		Git:       false,
		Templ:     false,
	})
	if err != nil {
		t.Fatal(err)
	}

	projectDir := filepath.Join(tmpDir, "acme")

	// Check templ files do NOT exist
	templFiles := []string{
		filepath.Join(projectDir, "internal", "html", "pages", "index.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "button.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "dev_page.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "field.templ"),
		filepath.Join(projectDir, "cmd", "app", "handlers", "page_handler.go"),
	}
	for _, f := range templFiles {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Fatalf("templ file should not exist at %s", f)
		}
	}
}

func TestGenerateDevMailboxDashboardForcesTempl(t *testing.T) {
	tmpDir := t.TempDir()

	err := initialize.Generate(&initialize.Config{
		Quiet:               true,
		Name:                "acme",
		Database:            initialize.DatabaseNone,
		OutputDir:           tmpDir,
		Git:                 false,
		SMTP:                true,
		DevMailboxDashboard: true,
		Templ:               false,
	})
	if err != nil {
		t.Fatal(err)
	}

	projectDir := filepath.Join(tmpDir, "acme")
	requiredFiles := []string{
		filepath.Join(projectDir, "internal", "html", "pages", "index.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "button.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "dev_page.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "field.templ"),
		filepath.Join(projectDir, "cmd", "app", "handlers", "page_handler.go"),
		filepath.Join(projectDir, "internal", "smtp", "dev_mailbox.go"),
		filepath.Join(projectDir, "internal", "smtp", "handler_test.go"),
	}
	for _, f := range requiredFiles {
		if _, err := os.Stat(f); os.IsNotExist(err) {
			t.Fatalf("required file not created at %s", f)
		}
	}
}

func TestGenerateDevStorageDashboardForcesTempl(t *testing.T) {
	tmpDir := t.TempDir()

	err := initialize.Generate(&initialize.Config{
		Quiet:               true,
		Name:                "acme",
		Database:            initialize.DatabaseNone,
		OutputDir:           tmpDir,
		Git:                 false,
		Storage:             true,
		DevStorageDashboard: true,
		Templ:               false,
	})
	if err != nil {
		t.Fatal(err)
	}

	projectDir := filepath.Join(tmpDir, "acme")
	requiredFiles := []string{
		filepath.Join(projectDir, "internal", "html", "pages", "index.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "button.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "dev_page.templ"),
		filepath.Join(projectDir, "internal", "html", "ui", "field.templ"),
		filepath.Join(projectDir, "cmd", "app", "handlers", "page_handler.go"),
		filepath.Join(projectDir, "internal", "storage", "dev_storage.go"),
		filepath.Join(projectDir, "internal", "storage", "handler.go"),
		filepath.Join(projectDir, "internal", "storage", "handler_test.go"),
		filepath.Join(projectDir, "internal", "storage", "layout.templ"),
		filepath.Join(projectDir, "internal", "storage", "list.templ"),
		filepath.Join(projectDir, "internal", "storage", "show.templ"),
	}
	for _, f := range requiredFiles {
		if _, err := os.Stat(f); os.IsNotExist(err) {
			t.Fatalf("required file not created at %s", f)
		}
	}
}

func TestGenerateNoStorage(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:    true,
		Name:     "acme",
		Database: initialize.DatabaseNone,
		Git:      false,
		Storage:  false,
	})

	forbiddenFiles := []string{
		filepath.Join(projectDir, "internal", "storage", "dev_storage.go"),
		filepath.Join(projectDir, "internal", "storage", "handler.go"),
		filepath.Join(projectDir, "internal", "storage", "handler_test.go"),
		filepath.Join(projectDir, "internal", "storage", "layout.templ"),
		filepath.Join(projectDir, "internal", "storage", "list.templ"),
		filepath.Join(projectDir, "internal", "storage", "show.templ"),
	}
	for _, f := range forbiddenFiles {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Fatalf("storage file should not exist at %s", f)
		}
	}
}

func TestGenerateNoDatabase(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{Quiet: true, Name: "acme", Database: initialize.DatabaseNone})

	for _, path := range []string{
		filepath.Join("cmd", "app", "sql"),
		filepath.Join("cmd", "migrator"),
		filepath.Join("cmd", "app", "handlers", "post_handler.go"),
		filepath.Join("internal", "db"),
		"sqlc.yaml",
	} {
		if _, err := os.Stat(filepath.Join(projectDir, path)); !os.IsNotExist(err) {
			t.Fatalf("%s should not exist without a database", path)
		}
	}
	if router := mustReadFile(t, filepath.Join(projectDir, "cmd", "app", "router.go")); strings.Contains(router, "posts") {
		t.Error("the router should have no posts without a database")
	}
}

// Each database gets the same example, in its own SQL.
func TestGeneratePosts(t *testing.T) {
	tests := map[initialize.Database]struct{ id, insert string }{
		initialize.DatabaseSQLite3:  {"INTEGER PRIMARY KEY AUTOINCREMENT", "VALUES (?, ?)\nRETURNING *;"},
		initialize.DatabasePostgres: {"BIGSERIAL PRIMARY KEY", "VALUES ($1, $2)\nRETURNING *;"},
		initialize.DatabaseMySQL:    {"BIGINT AUTO_INCREMENT PRIMARY KEY", "VALUES (?, ?);"},
		initialize.DatabaseMariaDB:  {"BIGINT AUTO_INCREMENT PRIMARY KEY", "VALUES (?, ?);"},
	}
	for _, database := range initialize.AllDatabases {
		if database == initialize.DatabaseNone {
			continue
		}
		t.Run(database.String(), func(t *testing.T) {
			want, ok := tests[database]
			if !ok {
				t.Fatal("this database has no example")
			}
			app := filepath.Join(generateProject(t, initialize.Config{Quiet: true, Name: "acme", Database: database}), "cmd", "app")

			migration := mustReadFile(t, filepath.Join(app, "sql", "migrations", "00001_posts.sql"))
			if !strings.HasPrefix(migration, "-- +goose Up\n") || !strings.Contains(migration, want.id) {
				t.Errorf("expected a migration with %q, got:\n%s", want.id, migration)
			}
			queries := mustReadFile(t, filepath.Join(app, "sql", "queries", "posts.sql"))
			if !strings.Contains(queries, want.insert) {
				t.Errorf("expected a query with %q, got:\n%s", want.insert, queries)
			}
			// Without RETURNING, the handler has to read the new post.
			handler := mustReadFile(t, filepath.Join(app, "handlers", "post_handler.go"))
			if strings.Contains(handler, "queries.GetPost(") == strings.Contains(want.insert, "RETURNING") {
				t.Errorf("the handler does not fit the queries:\n%s", handler)
			}
			router := mustReadFile(t, filepath.Join(app, "router.go"))
			for _, route := range []string{`api.GET("/posts"`, `api.POST("/posts"`} {
				if !strings.Contains(router, route) {
					t.Errorf("the router should have %s", route)
				}
			}
		})
	}
}

func TestGenerateDevDBDashboard(t *testing.T) {
	databases := []initialize.Database{
		initialize.DatabaseSQLite3,
		initialize.DatabasePostgres,
		initialize.DatabaseMySQL,
		initialize.DatabaseMariaDB,
	}
	for _, db := range databases {
		t.Run(string(db), func(t *testing.T) {
			projectDir := generateProject(t, initialize.Config{
				Quiet:          true,
				Name:           "acme",
				Database:       db,
				Git:            false,
				DevDBDashboard: true,
			})

			requiredFiles := []string{
				filepath.Join(projectDir, "internal", "db", "dev_db.go"),
				filepath.Join(projectDir, "internal", "db", "dev_db_handler.go"),
				filepath.Join(projectDir, "internal", "db", "dev_db_queries.go"),
				filepath.Join(projectDir, "internal", "db", "dev_db_layout.templ"),
				filepath.Join(projectDir, "internal", "db", "dev_db_row_form.templ"),
				filepath.Join(projectDir, "internal", "db", "dev_db_rows.templ"),
				filepath.Join(projectDir, "internal", "db", "dev_db_tables.templ"),
			}
			for _, f := range requiredFiles {
				if _, err := os.Stat(f); os.IsNotExist(err) {
					t.Fatalf("dev DB dashboard file not created at %s", f)
				}
			}
		})
	}
}

func TestGenerateNoDevDBDashboard(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:          true,
		Name:           "acme",
		Database:       initialize.DatabasePostgres,
		Git:            false,
		DevDBDashboard: false,
	})

	forbiddenFiles := []string{
		filepath.Join(projectDir, "internal", "db", "dev_db.go"),
		filepath.Join(projectDir, "internal", "db", "dev_db_handler.go"),
		filepath.Join(projectDir, "internal", "db", "dev_db_queries.go"),
		filepath.Join(projectDir, "internal", "db", "dev_db_layout.templ"),
		filepath.Join(projectDir, "internal", "db", "dev_db_row_form.templ"),
		filepath.Join(projectDir, "internal", "db", "dev_db_rows.templ"),
		filepath.Join(projectDir, "internal", "db", "dev_db_tables.templ"),
	}
	for _, f := range forbiddenFiles {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Fatalf("dev DB dashboard file should not exist at %s", f)
		}
	}
}

func jobsFiles(projectDir string) []string {
	return []string{
		filepath.Join(projectDir, "internal", "jobs", "jobs.go"),
		filepath.Join(projectDir, "internal", "jobs", "tasks.go"),
		filepath.Join(projectDir, "internal", "jobs", "schema", "absurd.sql"),
		filepath.Join(projectDir, "internal", "jobs", "schema", "upgrades", ".gitkeep"),
		filepath.Join(projectDir, "cmd", "app", "handlers", "jobs_handler.go"),
	}
}

func TestGenerateJobs(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:        true,
		Name:         "acme",
		Database:     initialize.DatabasePostgres,
		Git:          false,
		JobProcessor: initialize.JobProcessorAbsurd,
	})

	for _, f := range jobsFiles(projectDir) {
		if _, err := os.Stat(f); os.IsNotExist(err) {
			t.Fatalf("jobs file not created at %s", f)
		}
	}

	// The app must wire the jobs client and expose the example route.
	router := mustReadFile(t, filepath.Join(projectDir, "cmd", "app", "router.go"))
	if !strings.Contains(router, "HandleEnqueueExampleJob") {
		t.Fatal("router should register the example job route when jobs are enabled")
	}

	// The migrator must install the absurd schema.
	migrator := mustReadFile(t, filepath.Join(projectDir, "cmd", "migrator", "main.go"))
	if !strings.Contains(migrator, "jobs.Setup") {
		t.Fatal("migrator should set up jobs when jobs are enabled")
	}

	// The app must register tasks and run the worker in-process.
	main := mustReadFile(t, filepath.Join(projectDir, "cmd", "app", "main.go"))
	if !strings.Contains(main, "jobs.Register") {
		t.Fatal("app main should register jobs when jobs are enabled")
	}
	server := mustReadFile(t, filepath.Join(projectDir, "cmd", "app", "server.go"))
	if !strings.Contains(server, "RunWorker") {
		t.Fatal("app server should run the worker when jobs are enabled")
	}

	if err := assertInternalImportsResolve(projectDir, "acme"); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateNoJobs(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:        true,
		Name:         "acme",
		Database:     initialize.DatabasePostgres,
		Git:          false,
		JobProcessor: initialize.JobProcessorNone,
	})

	for _, f := range jobsFiles(projectDir) {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Fatalf("jobs file should not exist at %s", f)
		}
	}

	router := mustReadFile(t, filepath.Join(projectDir, "cmd", "app", "router.go"))
	if strings.Contains(router, "HandleEnqueueExampleJob") {
		t.Fatal("router should not reference jobs when jobs are disabled")
	}
}

// A part that cannot work must stop the generator, not vanish from the project.
func TestGenerateRejectsPartsThatNeedAnother(t *testing.T) {
	tests := map[string]struct {
		cfg  initialize.Config
		want string
	}{
		"jobs without postgres": {
			initialize.Config{Database: initialize.DatabaseSQLite3, JobProcessor: initialize.JobProcessorAbsurd},
			"postgres",
		},
		"database dashboard": {initialize.Config{DevDBDashboard: true}, "needs a database"},
		"mailbox dashboard":  {initialize.Config{DevMailboxDashboard: true}, "needs SMTP"},
		"storage dashboard":  {initialize.Config{DevStorageDashboard: true}, "needs storage"},
		"jobs dashboard": {
			initialize.Config{Database: initialize.DatabasePostgres, DevJobsDashboard: true},
			"needs a job processor",
		},
		"mariadb on gcp": {
			initialize.Config{Cloud: initialize.CloudGCP, Database: initialize.DatabaseMariaDB},
			"cannot run mariadb",
		},
		"unknown cloud": {initialize.Config{Cloud: "aws"}, "invalid cloud"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := tt.cfg
			cfg.Quiet, cfg.Name, cfg.OutputDir = true, "acme", t.TempDir()
			err := initialize.Generate(&cfg)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected an error with %q, got %v", tt.want, err)
			}
			if _, err := os.Stat(filepath.Join(cfg.OutputDir, "acme")); !os.IsNotExist(err) {
				t.Error("expected no files")
			}
		})
	}
}

func TestGenerateRejectsBadNames(t *testing.T) {
	for _, name := range []string{"", "my app", "a/b", "..", ".acme", "-acme", "acme!"} {
		outputDir := t.TempDir()
		if err := initialize.Generate(&initialize.Config{Quiet: true, Name: name, OutputDir: outputDir}); err == nil {
			t.Errorf("expected an error for the name %q", name)
		}
		entries, err := os.ReadDir(outputDir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Errorf("expected no files for the name %q", name)
		}
	}
	for _, module := range []string{"bad//mod", "/acme", "git hub.com/you/acme", "github.com/you/"} {
		if err := initialize.ValidateModule(module); err == nil {
			t.Errorf("expected an error for the module %q", module)
		}
	}
}

func TestGenerateModule(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:               true,
		Name:                "acme",
		Module:              "github.com/you/acme",
		Database:            initialize.DatabasePostgres,
		JobProcessor:        initialize.JobProcessorAbsurd,
		SMTP:                true,
		Storage:             true,
		DevDBDashboard:      true,
		DevMailboxDashboard: true,
		DevStorageDashboard: true,
		DevJobsDashboard:    true,
	})

	if err := assertInternalImportsResolve(projectDir, "github.com/you/acme"); err != nil {
		t.Fatal(err)
	}
	err := filepath.WalkDir(projectDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if strings.Contains(mustReadFile(t, path), `"acme/`) {
			t.Errorf("%s imports by the project's name, not its module", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if makefile := mustReadFile(t, filepath.Join(projectDir, "Makefile")); !strings.Contains(makefile, "-local github.com/you/acme .") {
		t.Error("make tidy should group imports by the module")
	}
}

func TestGenerateDevJobsDashboard(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		projectDir := generateProject(t, initialize.Config{
			Quiet:            true,
			Name:             "acme",
			Database:         initialize.DatabasePostgres,
			JobProcessor:     initialize.JobProcessorAbsurd,
			DevJobsDashboard: enabled,
		})
		for _, name := range []string{"internal/jobs/dev_jobs.go", "internal/jobs/dev_jobs.templ", "cmd/app/local.go"} {
			if _, err := os.Stat(filepath.Join(projectDir, name)); (err == nil) != enabled {
				t.Errorf("with the dashboard %t, stat %s gave %v", enabled, name, err)
			}
		}
		main := mustReadFile(t, filepath.Join(projectDir, "cmd", "app", "main.go"))
		if strings.Contains(main, "jobs.NewDevJobs") != enabled {
			t.Errorf("with the dashboard %t, main.go is wrong about it", enabled)
		}
	}
}

func TestGenerateWorkflow(t *testing.T) {
	for _, git := range []bool{true, false} {
		projectDir := generateProject(t, initialize.Config{Quiet: true, Name: "acme", Git: git})
		_, err := os.Stat(filepath.Join(projectDir, ".github", "workflows", "ci.yml"))
		if (err == nil) != git {
			t.Errorf("with git %t, stat ci.yml gave %v", git, err)
		}
	}
}

func TestGenerateDockerfile(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:    true,
		Name:     "Acme",
		Database: initialize.DatabasePostgres,
		Templ:    true,
	})

	dockerfile := mustReadFile(t, filepath.Join(projectDir, "Dockerfile"))
	for _, want := range []string{"RUN go tool templ generate", "COPY --from=builder /app/bin/migrator ."} {
		if !strings.Contains(dockerfile, want) {
			t.Errorf("Dockerfile missing %q", want)
		}
	}
	// COPY . . must not take the developer's settings into the image's layers.
	if ignore := mustReadFile(t, filepath.Join(projectDir, ".dockerignore")); !strings.Contains(ignore, "\n.env\n") {
		t.Error(".dockerignore should list .env")
	}
	if makefile := mustReadFile(t, filepath.Join(projectDir, "Makefile")); !strings.Contains(makefile, "-t acme-app:latest") {
		t.Error("the image name should be lower case")
	}
}

func TestGenerateCloud(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:        true,
		Name:         "acme",
		Cloud:        initialize.CloudGCP,
		Database:     initialize.DatabasePostgres,
		JobProcessor: initialize.JobProcessorAbsurd,
		Storage:      true,
		SMTP:         true,
	})

	for _, file := range []string{
		"infra/main.tf", "infra/variables.tf", "infra/outputs.tf", "infra/cloud_run.tf", "infra/cloud_sql.tf",
		"infra/gcs.tf", "internal/secrets/gcp.go", "internal/storage/gcs.go", "scripts/deploy.sh",
	} {
		if _, err := os.Stat(filepath.Join(projectDir, file)); err != nil {
			t.Errorf("file not created: %v", err)
		}
	}
	if _, err := os.Stat(filepath.Join(projectDir, "internal", "storage", "s3.go")); !os.IsNotExist(err) {
		t.Error("s3.go should not exist on Google Cloud")
	}
	main := mustReadFile(t, filepath.Join(projectDir, "cmd", "app", "main.go"))
	for _, want := range []string{"storage.NewGCSStorage", "secrets.New(ctx, vars.GoogleCloudProject)"} {
		if !strings.Contains(main, want) {
			t.Errorf("main should call %s", want)
		}
	}
	if makefile := mustReadFile(t, filepath.Join(projectDir, "Makefile")); !strings.Contains(makefile, "INFRA := tofu") {
		t.Error("the Makefile should use OpenTofu")
	}
	if infra := mustReadFile(t, filepath.Join(projectDir, "infra", "main.tf")); !strings.Contains(infra, `name = "acme-${var.environment}"`) {
		t.Error("main.tf should name resources after the project")
	}
	// State and variable files can hold secrets.
	gitignore := mustReadFile(t, filepath.Join(projectDir, ".gitignore"))
	for _, pattern := range []string{".terraform/", "*.tfstate", "*.tfstate.*", "*.tfvars"} {
		if !strings.Contains(gitignore, "\n"+pattern+"\n") {
			t.Errorf(".gitignore should contain %s", pattern)
		}
	}
	if err := assertInternalImportsResolve(projectDir, "acme"); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateCloudSQLite(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:    true,
		Name:     "acme",
		Cloud:    initialize.CloudGCP,
		Database: initialize.DatabaseSQLite3,
	})

	for _, file := range []string{"cmd/start/main.go", "infra/litestream.tf", "internal/lock/lock.go", "internal/lock/gcs.go", "Dockerfile"} {
		if _, err := os.Stat(filepath.Join(projectDir, file)); err != nil {
			t.Errorf("file not created: %v", err)
		}
	}
	for _, file := range []string{"infra/cloud_sql.tf", "devenv.yaml"} {
		if _, err := os.Stat(filepath.Join(projectDir, file)); !os.IsNotExist(err) {
			t.Errorf("%s should not exist with SQLite", file)
		}
	}
	if config := mustReadFile(t, filepath.Join(projectDir, "litestream.yml")); !strings.Contains(config, "type: gs") {
		t.Errorf("litestream.yml should copy to Google Cloud Storage:\n%s", config)
	}

	// Without ./start, the app would lose its data each time it stops.
	dockerfile := mustReadFile(t, filepath.Join(projectDir, "Dockerfile"))
	if !strings.Contains(dockerfile, `CMD ["./start"]`) {
		t.Error("the image should run ./start")
	}
	// SQLite's driver is in C, which the builder cannot cross-compile.
	if strings.Contains(dockerfile, "BUILDPLATFORM") {
		t.Error("the image should be built on the platform it runs on")
	}
	if err := assertInternalImportsResolve(projectDir, "acme"); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateNoLitestream(t *testing.T) {
	for name, cfg := range map[string]initialize.Config{
		"sqlite without a cloud": {Database: initialize.DatabaseSQLite3},
		"cloud without sqlite":   {Cloud: initialize.CloudGCP, Database: initialize.DatabasePostgres},
	} {
		t.Run(name, func(t *testing.T) {
			cfg.Quiet, cfg.Name = true, "acme"
			projectDir := generateProject(t, cfg)
			for _, file := range []string{"cmd/start", "infra/litestream.tf", "internal/lock", "litestream.yml"} {
				if _, err := os.Stat(filepath.Join(projectDir, file)); !os.IsNotExist(err) {
					t.Errorf("%s should not exist", file)
				}
			}
		})
	}
}

func TestGenerateNoCloud(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:   true,
		Name:    "acme",
		Storage: true,
	})

	for _, file := range []string{"scripts", "infra", "internal/secrets", "internal/storage/gcs.go"} {
		if _, err := os.Stat(filepath.Join(projectDir, file)); !os.IsNotExist(err) {
			t.Errorf("%s should not exist without a cloud", file)
		}
	}
	if _, err := os.Stat(filepath.Join(projectDir, "internal", "storage", "s3.go")); err != nil {
		t.Errorf("storage should use S3 without a cloud: %v", err)
	}
	for name, unwanted := range map[string]string{
		"Makefile":          "deploy",
		"README.md":         "infra",
		".gitignore":        "tfstate",
		"cmd/app/main.go":   "secrets",
		"cmd/app/server.go": "secrets",
	} {
		if strings.Contains(mustReadFile(t, filepath.Join(projectDir, name)), unwanted) {
			t.Errorf("%s should not mention %s without a cloud", name, unwanted)
		}
	}
}

// Using one environment's state for another would change or delete the wrong
// servers, so each command must choose the state before it reads it.
func TestMakefileChoosesStateFirst(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{Quiet: true, Name: "acme", Cloud: initialize.CloudGCP})
	for _, command := range []string{"plan", "apply", "destroy"} {
		out, err := runMake(t, projectDir, "-n", "infra."+command, "GCP_PROJECT=acme-123", "DEPLOY_ENV=staging")
		if err != nil {
			t.Fatalf("make -n infra.%s: %v\n%s", command, err, out)
		}
		state, run := strings.Index(out, "prefix=staging"), strings.Index(out, "-chdir=infra "+command)
		if state < 0 || run < 0 || state > run {
			t.Errorf("make infra.%s should choose the state first:\n%s", command, out)
		}
	}
}

// The migrator creates the queue that JOBS_QUEUE_NAME names, so it must get the
// same settings as the app.
func TestMigrateJobGetsTheAppsSettings(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:        true,
		Name:         "acme",
		Cloud:        initialize.CloudGCP,
		Database:     initialize.DatabasePostgres,
		JobProcessor: initialize.JobProcessorAbsurd,
	})
	infra := mustReadFile(t, filepath.Join(projectDir, "infra", "cloud_run.tf"))
	_, job, found := strings.Cut(infra, `resource "google_cloud_run_v2_job" "migrate"`)
	if !found {
		t.Fatal("cloud_run.tf should have a migrate job")
	}
	if !strings.Contains(job, "for_each = local.settings") {
		t.Error("the migrate job should get local.settings")
	}
}

// fakeCloud stands in for the commands that deploy.sh calls. It logs each call,
// and fails the migrations when MIGRATION_FAILS is set.
const fakeCloud = `#!/bin/sh
echo "$(basename "$0") $*" >>"$CALLS"
case "$*" in
login*) cat >/dev/null ;;
*"jobs execute"*) exit "${MIGRATION_FAILS:-0}" ;;
esac
`

func TestDeployScript(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is not installed")
	}
	for _, migrationFails := range []bool{false, true} {
		t.Run(fmt.Sprintf("migration fails=%t", migrationFails), func(t *testing.T) {
			projectDir := generateProject(t, initialize.Config{
				Quiet:        true,
				Name:         "acme",
				Cloud:        initialize.CloudGCP,
				Database:     initialize.DatabasePostgres,
				JobProcessor: initialize.JobProcessorAbsurd,
			})
			bin, calls := t.TempDir(), filepath.Join(t.TempDir(), "calls")
			for _, name := range []string{"gcloud", "podman"} {
				if err := os.WriteFile(filepath.Join(bin, name), []byte(fakeCloud), 0755); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("sh", "scripts/deploy.sh")
			cmd.Dir = projectDir
			cmd.Env = append(os.Environ(),
				"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "CALLS="+calls,
				"CLOUD_NAME=acme-production", "CONTAINER_RUNTIME=podman", "GCP_PROJECT=acme-123", "GCP_REGION=us-central1",
			)
			if migrationFails {
				cmd.Env = append(cmd.Env, "MIGRATION_FAILS=1")
			}
			out, err := cmd.CombinedOutput()
			if (err != nil) != migrationFails {
				t.Fatalf("deploy.sh gave %v\n%s", err, out)
			}

			log := mustReadFile(t, calls)
			migrate := strings.Index(log, "run jobs execute acme-production-migrate")
			release := strings.Index(log, "run services update acme-production ")
			if migrate < 0 {
				t.Fatalf("deploy.sh did not run the migrations:\n%s", log)
			}
			if migrationFails && release >= 0 {
				t.Errorf("deploy.sh released after the migrations failed:\n%s", log)
			}
			if !migrationFails && release < migrate {
				t.Errorf("deploy.sh should release after the migrations:\n%s", log)
			}
		})
	}
}

func TestEnvFilesGenerated(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:    true,
		Name:     "acme",
		Database: initialize.DatabasePostgres,
		Git:      false,
		SMTP:     true,
		Storage:  true,
	})

	env := mustReadFile(t, filepath.Join(projectDir, ".env"))
	// The port stands once, so that devenv.yaml and the app cannot disagree.
	for _, want := range []string{
		"ENVIRONMENT=development\n",
		"DB_PORT=5432\nDATABASE_CONN_STRING=",
		"port=${DB_PORT}",
	} {
		if !strings.Contains(env, want) {
			t.Errorf(".env missing %q", want)
		}
	}
	if example := mustReadFile(t, filepath.Join(projectDir, ".env.example")); example != env {
		t.Error("a fresh clone copies .env.example, so it should match .env")
	}
}

func TestGenerateDevEnv(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:    true,
		Name:     "acme",
		Database: initialize.DatabasePostgres,
		Git:      false,
	})

	devenv := mustReadFile(t, filepath.Join(projectDir, "devenv.yaml"))
	for _, want := range []string{"  db:", "postgres_acme_data:"} {
		if !strings.Contains(devenv, want) {
			t.Fatalf("devenv.yaml missing %q", want)
		}
	}
	// The database has a well-known password, so only this machine may reach it.
	if want := `"127.0.0.1:${DB_PORT:-5432}:5432"`; !strings.Contains(devenv, want) {
		t.Errorf("devenv.yaml missing %s", want)
	}
	// devenv.yaml carries the accessory services only; the app runs natively.
	if strings.Contains(devenv, "  app:") {
		t.Fatal("devenv.yaml should not define a service for the app itself")
	}

	makefile := mustReadFile(t, filepath.Join(projectDir, "Makefile"))
	for _, want := range []string{"devenv.up:", "devenv.down:", "devenv.reset:", "devenv.logs:", "compose -f devenv.yaml"} {
		if !strings.Contains(makefile, want) {
			t.Fatalf("Makefile missing %q", want)
		}
	}
}

func TestGenerateNoDevEnv(t *testing.T) {
	// SQLite is a file and DatabaseNone has no store at all, so there is no
	// accessory service to run.
	for _, database := range []initialize.Database{initialize.DatabaseSQLite3, initialize.DatabaseNone} {
		t.Run(database.String(), func(t *testing.T) {
			projectDir := generateProject(t, initialize.Config{
				Quiet:    true,
				Name:     "acme",
				Database: database,
				Git:      false,
			})

			if _, err := os.Stat(filepath.Join(projectDir, "devenv.yaml")); !os.IsNotExist(err) {
				t.Fatal("devenv.yaml should not be generated without any services")
			}

			makefile := mustReadFile(t, filepath.Join(projectDir, "Makefile"))
			if strings.Contains(makefile, "devenv.up:") {
				t.Fatal("Makefile should not define devenv targets without a devenv.yaml")
			}
		})
	}
}

// makefileVariants covers every database with and without the parts that change
// the Makefile. The name has a hyphen, which SQL accepts only when quoted.
func makefileVariants() map[string]initialize.Config {
	variants := map[string]initialize.Config{}
	for _, database := range initialize.AllDatabases {
		for _, templ := range []bool{false, true} {
			name := fmt.Sprintf("%s/templ=%t", database, templ)
			variants[name] = initialize.Config{
				Quiet:    true,
				Name:     "my-app",
				Database: database,
				Templ:    templ,
				Git:      false,
			}
		}
	}
	variants["cloud"] = initialize.Config{
		Quiet:        true,
		Name:         "my-app",
		Cloud:        initialize.CloudGCP,
		Database:     initialize.DatabasePostgres,
		JobProcessor: initialize.JobProcessorAbsurd,
		Git:          false,
	}
	variants["cloud/bare"] = initialize.Config{Quiet: true, Name: "my-app", Cloud: initialize.CloudGCP}
	return variants
}

var makeTargetPattern = regexp.MustCompile(`(?m)^([a-z][a-z.]*):`)

func runMake(t *testing.T, projectDir string, args ...string) (string, error) {
	t.Helper()
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not installed")
	}
	// Under `make test` this make is nested, and would print the directory.
	cmd := exec.Command("make", append([]string{"--no-print-directory"}, args...)...)
	cmd.Dir = projectDir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestMakefileTargets(t *testing.T) {
	for name, cfg := range makefileVariants() {
		t.Run(name, func(t *testing.T) {
			projectDir := generateProject(t, cfg)
			makefile := mustReadFile(t, filepath.Join(projectDir, "Makefile"))

			help, err := runMake(t, projectDir)
			if err != nil {
				t.Fatalf("make help: %v\n%s", err, help)
			}

			targets := makeTargetPattern.FindAllStringSubmatch(makefile, -1)
			if len(targets) == 0 {
				t.Fatal("Makefile has no targets")
			}
			for _, match := range targets {
				target := match[1]
				if !strings.Contains(help, "  "+target+" ") {
					t.Errorf("make help does not list %q", target)
				}
				if !strings.Contains(makefile, ".PHONY: "+target+"\n") {
					t.Errorf("target %q is not phony", target)
				}
				// A dry run fails on a prerequisite that has no rule.
				if out, err := runMake(t, projectDir, "-n", target); err != nil {
					t.Errorf("make -n %s: %v\n%s", target, err, out)
				}
			}

			for _, file := range []string{"Dockerfile", "devenv.yaml", "sqlc.yaml", "cmd/migrator", "infra", "scripts/deploy.sh"} {
				if !strings.Contains(makefile, file) {
					continue
				}
				if _, err := os.Stat(filepath.Join(projectDir, file)); err != nil {
					t.Errorf("Makefile uses %s: %v", file, err)
				}
			}
		})
	}
}

// Git ignores the code templ writes, so on a fresh clone every target that
// compiles the project must write it first.
func TestMakefileGeneratesTemplFirst(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:    true,
		Name:     "my-app",
		Database: initialize.DatabasePostgres,
		Templ:    true,
		Git:      false,
	})

	for _, target := range []string{
		"setup", "run", "build", "generate", "test", "test.verbose", "test.race", "test.coverage", "test.watch",
		"audit", "tidy", "ci", "db", "db.up", "db.down", "db.reset",
	} {
		out, err := runMake(t, projectDir, "-n", target)
		if err != nil {
			t.Fatalf("make -n %s: %v\n%s", target, err, out)
		}
		if !strings.Contains(out, "go tool templ generate") {
			t.Errorf("make %s does not run templ", target)
		}
	}
}

func TestMakefileSQLiteDatabaseTargets(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:    true,
		Name:     "my-app",
		Database: initialize.DatabaseSQLite3,
		Git:      false,
	})
	// The targets must use the file that the app opens.
	file := initialize.DatabaseSQLite3.ConnString("my-app")
	if env := mustReadFile(t, filepath.Join(projectDir, ".env")); !strings.Contains(env, "DATABASE_CONN_STRING="+file) {
		t.Fatalf(".env does not use %s", file)
	}

	if out, err := runMake(t, projectDir, "db.create"); err != nil {
		t.Fatalf("make db.create: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(projectDir, file)); err != nil {
		t.Fatalf("db.create should create the file: %v", err)
	}
	if out, err := runMake(t, projectDir, "db.drop"); err != nil {
		t.Fatalf("make db.drop: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(projectDir, file)); !os.IsNotExist(err) {
		t.Fatalf("db.drop should delete the file, got %v", err)
	}
}

func TestMakefileDatabaseTargets(t *testing.T) {
	tests := map[initialize.Database]string{
		initialize.DatabasePostgres: `CREATE DATABASE "my-app";`,
		initialize.DatabaseMySQL:    "CREATE DATABASE IF NOT EXISTS `my-app`;",
		initialize.DatabaseMariaDB:  "CREATE DATABASE IF NOT EXISTS `my-app`;",
	}
	for database, want := range tests {
		t.Run(database.String(), func(t *testing.T) {
			projectDir := generateProject(t, initialize.Config{
				Quiet:    true,
				Name:     "my-app",
				Database: database,
				Git:      false,
			})
			makefile := mustReadFile(t, filepath.Join(projectDir, "Makefile"))
			if !strings.Contains(makefile, want) {
				t.Errorf("Makefile missing %q", want)
			}
			if strings.Contains(makefile, "|| \\") {
				t.Error("a target hides the exit code of its command")
			}
		})
	}
}

func TestGeneratedMailboxCreatesStorageDirectory(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:    true,
		Name:     "acme",
		Database: initialize.DatabaseNone,
		Git:      false,
		SMTP:     true,
	})

	mailbox := mustReadFile(t, filepath.Join(projectDir, "internal", "smtp", "dev_mailbox.go"))
	if !strings.Contains(mailbox, "os.MkdirAll") {
		t.Fatal("mailbox should create its persistence directory before writing")
	}
	if !strings.Contains(mailbox, "filepath.Dir") {
		t.Fatal("mailbox should derive the persistence directory from the mailbox path")
	}
}

func TestGenerateDatabaseScaffoldInternalImportsResolve(t *testing.T) {
	cfg := initialize.Config{
		Quiet:     true,
		Name:      "acme",
		Database:  initialize.DatabaseSQLite3,
		OutputDir: t.TempDir(),
		Git:       false,
	}

	if err := initialize.Generate(&cfg); err != nil {
		t.Fatal(err)
	}

	projectDir := filepath.Join(cfg.OutputDir, cfg.Name)
	if err := assertInternalImportsResolve(projectDir, cfg.Name); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateKeepsExistingFiles(t *testing.T) {
	for _, name := range []string{"README.md", "go.mod"} {
		t.Run(name, func(t *testing.T) {
			outputDir := t.TempDir()
			projectDir := filepath.Join(outputDir, "acme")
			if err := os.MkdirAll(projectDir, 0777); err != nil {
				t.Fatal(err)
			}
			existing := filepath.Join(projectDir, name)
			if err := os.WriteFile(existing, []byte("mine"), 0666); err != nil {
				t.Fatal(err)
			}

			err := initialize.Generate(&initialize.Config{Quiet: true, Name: "acme", OutputDir: outputDir})
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("expected an error naming %s, got %v", name, err)
			}
			if got := mustReadFile(t, existing); got != "mine" {
				t.Errorf("%s was overwritten: %q", name, got)
			}

			entries, err := os.ReadDir(projectDir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 {
				t.Errorf("expected no new files, got %d entries", len(entries))
			}
		})
	}
}

func TestGenerateIntoDirectoryWithUnrelatedFiles(t *testing.T) {
	outputDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(outputDir, "acme", ".git"), 0777); err != nil {
		t.Fatal(err)
	}

	if err := initialize.Generate(&initialize.Config{Quiet: true, Name: "acme", OutputDir: outputDir}); err != nil {
		t.Fatal(err)
	}
}

func FuzzGenerate(f *testing.F) {
	f.Add(
		true, true,
		0,
	)

	f.Fuzz(func(t *testing.T,
		withSMTP, withStorage bool,
		dbTypeInt int,
	) {
		tmpDir := t.TempDir()

		databases := []initialize.Database{
			initialize.DatabaseSQLite3,
			initialize.DatabasePostgres,
			initialize.DatabaseMySQL,
			initialize.DatabaseMariaDB,
			initialize.DatabaseNone,
		}

		database := databases[abs(dbTypeInt)%len(databases)]

		err := initialize.Generate(&initialize.Config{
			Git:       false,
			Quiet:     true,
			Name:      "acme",
			OutputDir: tmpDir,
			Database:  database,
			SMTP:      withSMTP,
			Storage:   withStorage,
		})
		if err != nil {
			t.Logf("initialize.Generate returned error: %v", err)
			return
		}

		projectDir := filepath.Join(tmpDir, "acme")
		if _, err := os.Stat(projectDir); os.IsNotExist(err) {
			t.Fatal("project directory not created")
		}
	})
}

func assertInternalImportsResolve(projectDir string, module string) error {
	fset := token.NewFileSet()

	return filepath.WalkDir(projectDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}

		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}

		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return fmt.Errorf("unquote import in %s: %w", path, err)
			}
			if !strings.HasPrefix(importPath, module+"/") {
				continue
			}

			pkgDir := filepath.Join(projectDir, filepath.FromSlash(strings.TrimPrefix(importPath, module+"/")))
			if pkgDir == filepath.Join(projectDir, "cmd", "app", "repo") {
				// sqlc writes this package from the queries.
				if queries, _ := filepath.Glob(filepath.Join(projectDir, "cmd", "app", "sql", "queries", "*.sql")); len(queries) > 0 {
					continue
				}
			}
			if err := assertPackageExists(pkgDir); err != nil {
				relPath, relErr := filepath.Rel(projectDir, path)
				if relErr != nil {
					relPath = path
				}
				return fmt.Errorf("%s imports missing package %q: %w", relPath, importPath, err)
			}
		}

		return nil
	})
}

func assertPackageExists(pkgDir string) error {
	entries, err := os.ReadDir(pkgDir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		// templ turns each .templ file into Go.
		if strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), ".templ") {
			return nil
		}
	}

	return fmt.Errorf("no Go files found in %s", pkgDir)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func generateProject(t *testing.T, cfg initialize.Config) string {
	t.Helper()

	cfg.OutputDir = t.TempDir()
	if err := initialize.Generate(&cfg); err != nil {
		t.Fatal(err)
	}

	return filepath.Join(cfg.OutputDir, cfg.Name)
}

func mustReadFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", path, err)
	}

	return string(content)
}
