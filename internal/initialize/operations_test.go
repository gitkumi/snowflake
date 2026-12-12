package initialize

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The SDK that Finalize pins and the schema in the templates must be from the
// same release.
func TestAbsurdVersionMatchesSchema(t *testing.T) {
	cfg := &Config{
		Quiet:        true,
		Name:         "acme",
		OutputDir:    t.TempDir(),
		Database:     DatabasePostgres,
		JobProcessor: JobProcessorAbsurd,
	}
	if err := Generate(cfg); err != nil {
		t.Fatal(err)
	}

	schema, err := os.ReadFile(filepath.Join(cfg.OutputDir, "acme", "internal", "jobs", "schema", "absurd.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "select '" + absurdVersion + "'::text"; !strings.Contains(string(schema), want) {
		t.Errorf("absurd.sql missing %q", want)
	}
}

// The Dockerfile must be able to build the Go version that go.mod asks for.
func TestGoVersionsMatch(t *testing.T) {
	cfg := &Config{
		Quiet:            true,
		Name:             "acme",
		OutputDir:        t.TempDir(),
		ContainerRuntime: ContainerRuntimePodman,
	}
	if err := Generate(cfg); err != nil {
		t.Fatal(err)
	}

	dockerfile, err := os.ReadFile(filepath.Join(cfg.OutputDir, "acme", "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "FROM golang:" + goVersion + "-"; !strings.Contains(string(dockerfile), want) {
		t.Errorf("Dockerfile missing %q", want)
	}
}

func TestDisplayPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	outside := filepath.Join(t.TempDir(), "acme")

	for path, want := range map[string]string{
		filepath.Join(dir, "acme"):            "acme",
		filepath.Join(dir, "code", "acme"):    filepath.Join("code", "acme"),
		filepath.Join(dir, "my code", "acme"): `"` + filepath.Join("my code", "acme") + `"`,
		outside:                               outside,
	} {
		if got := displayPath(path); got != want {
			t.Errorf("displayPath(%q) = %s, want %s", path, got, want)
		}
	}
}

func TestCloudName(t *testing.T) {
	for name, want := range map[string]string{
		"acme":                    "acme",
		"My_App.v2":               "my-app-v2",
		"9lives":                  "app-9lives",
		"customer-portal-backend": "customer-portal",
		"customer-portals-api":    "customer-portal",
		"customer-online-api":     "customer-online",
		"fourteen-chars-api":      "fourteen-chars",
	} {
		project := NewProject(&Config{Name: name})
		if got := project.CloudName(); got != want {
			t.Errorf("CloudName of %q = %q, want %q", name, got, want)
		}
	}
}
