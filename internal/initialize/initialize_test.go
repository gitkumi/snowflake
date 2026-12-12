package initialize_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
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
				KeyValueStore:       initialize.KeyValueStoreRedis,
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
				KeyValueStore:       initialize.KeyValueStoreRedis,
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
				KeyValueStore:       initialize.KeyValueStoreRedis,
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
				KeyValueStore:       initialize.KeyValueStoreRedis,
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
				KeyValueStore:       initialize.KeyValueStoreRedis,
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
				KeyValueStore:       initialize.KeyValueStoreRedis,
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
				KeyValueStore:       initialize.KeyValueStoreRedis,
			},
		},
		{
			name: "valkey",
			cfg: initialize.Config{
				Quiet:               true,
				Name:                "acme",
				Database:            initialize.DatabaseSQLite3,
				Git:                 false,
				SMTP:                true,
				Storage:             true,
				DevMailboxDashboard: true,
				DevStorageDashboard: true,
				KeyValueStore:       initialize.KeyValueStoreValkey,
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
				KeyValueStore:       initialize.KeyValueStoreNone,
			},
		},
		{
			name: "no_redis",
			cfg: initialize.Config{
				Quiet:               true,
				Name:                "acme",
				Database:            initialize.DatabaseSQLite3,
				Git:                 false,
				SMTP:                true,
				Storage:             true,
				DevMailboxDashboard: true,
				DevStorageDashboard: true,
				KeyValueStore:       initialize.KeyValueStoreNone,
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
		filepath.Join(projectDir, "internal", "html", "ui", "button.go"),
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
		filepath.Join(projectDir, "internal", "html", "ui", "button.go"),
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
		filepath.Join(projectDir, "internal", "html", "ui", "button.go"),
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
		filepath.Join(projectDir, "internal", "html", "ui", "button.go"),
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
		filepath.Join(projectDir, "internal", "jobs", "absurd.sql"),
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

func TestGenerateJobsRequiresPostgres(t *testing.T) {
	// Job processing is Postgres-only; it must be forced off for other databases
	// even when explicitly requested.
	projectDir := generateProject(t, initialize.Config{
		Quiet:        true,
		Name:         "acme",
		Database:     initialize.DatabaseSQLite3,
		Git:          false,
		JobProcessor: initialize.JobProcessorAbsurd,
	})

	for _, f := range jobsFiles(projectDir) {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Fatalf("jobs file should not exist for non-postgres database at %s", f)
		}
	}
}

func TestEnvFilesGenerated(t *testing.T) {
	tmpDir := t.TempDir()

	err := initialize.Generate(&initialize.Config{
		Quiet:         true,
		Name:          "acme",
		Database:      initialize.DatabaseSQLite3,
		OutputDir:     tmpDir,
		Git:           false,
		SMTP:          true,
		Storage:       true,
		KeyValueStore: initialize.KeyValueStoreRedis,
	})
	if err != nil {
		t.Fatal(err)
	}

	projectDir := filepath.Join(tmpDir, "acme")

	// Check for .env file
	envPath := filepath.Join(projectDir, ".env")
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		t.Fatalf(".env file not created at %s", envPath)
	}

	// Check for .env.test file
	envTestPath := filepath.Join(projectDir, ".env.test")
	if _, err := os.Stat(envTestPath); os.IsNotExist(err) {
		t.Fatalf(".env.test file not created at %s", envTestPath)
	}

	// Verify .env file has content
	envContent, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatalf("failed to read .env file: %v", err)
	}
	if len(envContent) == 0 {
		t.Fatal(".env file is empty")
	}

	// Verify .env.test file has content
	envTestContent, err := os.ReadFile(envTestPath)
	if err != nil {
		t.Fatalf("failed to read .env.test file: %v", err)
	}
	if len(envTestContent) == 0 {
		t.Fatal(".env.test file is empty")
	}
}

func TestGenerateDevEnv(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:         true,
		Name:          "acme",
		Database:      initialize.DatabasePostgres,
		Git:           false,
		KeyValueStore: initialize.KeyValueStoreRedis,
	})

	devenv := mustReadFile(t, filepath.Join(projectDir, "devenv.yaml"))
	for _, want := range []string{"  db:", "  redis:", "postgres_acme_data:"} {
		if !strings.Contains(devenv, want) {
			t.Fatalf("devenv.yaml missing %q", want)
		}
	}
	// devenv.yaml carries the accessory services only; the app runs natively.
	if strings.Contains(devenv, "  app:") {
		t.Fatal("devenv.yaml should not define a service for the app itself")
	}

	makefile := mustReadFile(t, filepath.Join(projectDir, "Makefile"))
	for _, want := range []string{"devenv.up:", "devenv.down:", "devenv.logs:", "compose -f devenv.yaml"} {
		if !strings.Contains(makefile, want) {
			t.Fatalf("Makefile missing %q", want)
		}
	}
}

func TestGenerateDevEnvWithoutDatabase(t *testing.T) {
	// A key-value store alone is still a service worth running.
	projectDir := generateProject(t, initialize.Config{
		Quiet:         true,
		Name:          "acme",
		Database:      initialize.DatabaseNone,
		Git:           false,
		KeyValueStore: initialize.KeyValueStoreValkey,
	})

	devenv := mustReadFile(t, filepath.Join(projectDir, "devenv.yaml"))
	if !strings.Contains(devenv, "  valkey:") {
		t.Fatal("devenv.yaml should define the valkey service")
	}
	if strings.Contains(devenv, "  db:") {
		t.Fatal("devenv.yaml should not define a database service")
	}

	makefile := mustReadFile(t, filepath.Join(projectDir, "Makefile"))
	if !strings.Contains(makefile, "devenv.up:") {
		t.Fatal("Makefile should define the devenv targets")
	}
}

func TestGenerateNoDevEnv(t *testing.T) {
	// SQLite is a file and DatabaseNone has no store at all, so with no
	// key-value store there is no accessory service to run.
	for _, database := range []initialize.Database{initialize.DatabaseSQLite3, initialize.DatabaseNone} {
		t.Run(database.String(), func(t *testing.T) {
			projectDir := generateProject(t, initialize.Config{
				Quiet:         true,
				Name:          "acme",
				Database:      database,
				Git:           false,
				KeyValueStore: initialize.KeyValueStoreNone,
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

func TestGeneratedDevStorageCreatesStorageDirectory(t *testing.T) {
	projectDir := generateProject(t, initialize.Config{
		Quiet:    true,
		Name:     "acme",
		Database: initialize.DatabaseNone,
		Git:      false,
		Storage:  true,
	})

	storage := mustReadFile(t, filepath.Join(projectDir, "internal", "storage", "dev_storage.go"))
	if !strings.Contains(storage, "os.MkdirAll") {
		t.Fatal("dev storage should create its persistence directory before writing")
	}
	if !strings.Contains(storage, "filepath.Dir") {
		t.Fatal("dev storage should derive the persistence directory from the storage path")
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
		0, 0,
	)

	f.Fuzz(func(t *testing.T,
		withSMTP, withStorage bool,
		dbTypeInt, kvsTypeInt int,
	) {
		tmpDir := t.TempDir()

		databases := []initialize.Database{
			initialize.DatabaseSQLite3,
			initialize.DatabasePostgres,
			initialize.DatabaseMySQL,
			initialize.DatabaseMariaDB,
			initialize.DatabaseNone,
		}
		keyValueStores := []initialize.KeyValueStore{
			initialize.KeyValueStoreNone,
			initialize.KeyValueStoreRedis,
			initialize.KeyValueStoreValkey,
		}

		database := databases[abs(dbTypeInt)%len(databases)]
		kvs := keyValueStores[abs(kvsTypeInt)%len(keyValueStores)]

		err := initialize.Generate(&initialize.Config{
			Git:           false,
			Quiet:         true,
			Name:          "acme",
			OutputDir:     tmpDir,
			Database:      database,
			KeyValueStore: kvs,
			SMTP:          withSMTP,
			Storage:       withStorage,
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
		if strings.HasSuffix(entry.Name(), ".go") {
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
