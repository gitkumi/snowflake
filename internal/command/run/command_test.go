package run

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generate runs the command and returns the project's folder. It hides Go, so the
// command writes the files and then stops.
func generate(t *testing.T, flags ...string) string {
	t.Helper()
	t.Setenv("PATH", "")

	outputDir := t.TempDir()
	cmd := Command()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(append([]string{"acme", "--quiet", "--output", outputDir}, flags...))
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "go is not installed") {
		t.Fatalf("expected the command to get as far as calling go, got %v", err)
	}
	return filepath.Join(outputDir, "acme")
}

// Each flag must reach the part that it names, and no other.
func TestFlags(t *testing.T) {
	tests := map[string]struct {
		flags []string
		file  string
		// text must be in the file, if it is set.
		text string
	}{
		"smtp":              {[]string{"--smtp"}, "internal/smtp/smtp.go", ""},
		"storage":           {[]string{"--storage"}, "internal/storage/s3.go", ""},
		"templ":             {[]string{"--templ"}, "internal/html/html.go", ""},
		"database":          {[]string{"-d", "mysql"}, "devenv.yaml", "mysql:"},
		"container runtime": {[]string{"-c", "docker"}, "Makefile", "CONTAINER_RUNTIME := docker"},
		"jobs":              {[]string{"-d", "postgres", "--jobs", "absurd"}, "internal/jobs/jobs.go", ""},
		"cloud":             {[]string{"--cloud", "gcp"}, "infra/cloud_run.tf", ""},
		"database dashboard": {
			[]string{"-d", "sqlite3", "--dev-db-dashboard"}, "internal/db/dev_db.go", "",
		},
		"mailbox dashboard": {
			[]string{"--smtp", "--dev-mailbox-dashboard"}, "internal/smtp/list.templ", "",
		},
		"storage dashboard": {
			[]string{"--storage", "--dev-storage-dashboard"}, "internal/storage/list.templ", "",
		},
		"jobs dashboard": {
			[]string{"-d", "postgres", "--jobs", "absurd", "--dev-jobs-dashboard"}, "internal/jobs/dev_jobs.go", "",
		},
	}

	plain := generate(t)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(generate(t, tt.flags...), tt.file))
			if err != nil || !strings.Contains(string(content), tt.text) {
				t.Errorf("%v should add %q to %s: %v", tt.flags, tt.text, tt.file, err)
			}
			content, err = os.ReadFile(filepath.Join(plain, tt.file))
			if err == nil && (tt.text == "" || strings.Contains(string(content), tt.text)) {
				t.Errorf("%s has %q without the flag", tt.file, tt.text)
			}
		})
	}
}

func TestModuleFlag(t *testing.T) {
	content, err := os.ReadFile(filepath.Join(generate(t, "-m", "github.com/you/acme"), "cmd", "app", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), `"github.com/you/acme/cmd/app/env"`) {
		t.Error("main.go should import by the module")
	}
}

func TestGitFlag(t *testing.T) {
	for flag, want := range map[string]bool{"--git": true, "--git=false": false} {
		_, err := os.Stat(filepath.Join(generate(t, flag), ".github", "workflows", "ci.yml"))
		if (err == nil) != want {
			t.Errorf("with %s, stat ci.yml gave %v", flag, err)
		}
	}
}

func TestBadFlags(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"acme", "other"},
		{"acme", "--database", "oracle"},
		{"acme", "--jobs", "cron"},
		{"acme", "--cloud", "aws"},
		{"acme", "--container", "lxc"},
		{"acme", "--module", "bad//module"},
	} {
		outputDir := t.TempDir()
		cmd := Command()
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(append(args, "--quiet", "--output", outputDir))
		if err := cmd.Execute(); err == nil {
			t.Errorf("expected an error for %v", args)
		}
		if entries, err := os.ReadDir(outputDir); err != nil || len(entries) != 0 {
			t.Errorf("expected no files for %v, got %v and %v", args, entries, err)
		}
	}
}
