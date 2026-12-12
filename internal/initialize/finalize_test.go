package initialize_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gitkumi/snowflake/internal/initialize"
)

// fakeTool stands in for the programs that Finalize calls. It logs each call and
// fails on the one that FAIL_ON names.
const fakeTool = `#!/bin/sh
call="$(/usr/bin/basename "$0") $*"
echo "$call" >>"$CALLS"
case "$call" in "$FAIL_ON"*) exit 1 ;; esac
`

// runFinalize creates a project and returns the commands that Finalize ran.
func runFinalize(t *testing.T, cfg initialize.Config, failOn string) ([]string, error) {
	t.Helper()
	if _, err := os.Stat("/usr/bin/basename"); err != nil {
		t.Skip("needs /usr/bin/basename")
	}
	bin, calls := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	for _, name := range []string{"go", "gofmt", "make", "git"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(fakeTool), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if failOn == "" {
		failOn = "nothing"
	}
	t.Setenv("PATH", bin)
	t.Setenv("CALLS", calls)
	t.Setenv("FAIL_ON", failOn)

	cfg.Quiet, cfg.Name, cfg.OutputDir = true, "acme", t.TempDir()
	if err := initialize.Generate(&cfg); err != nil {
		t.Fatal(err)
	}
	err := initialize.Finalize(&cfg)
	return strings.Split(strings.TrimSpace(mustReadFile(t, calls)), "\n"), err
}

// indexOf returns the place of the only command that starts with prefix.
func indexOf(t *testing.T, commands []string, prefix string) int {
	t.Helper()
	index := slices.IndexFunc(commands, func(command string) bool { return strings.HasPrefix(command, prefix) })
	if index < 0 {
		t.Fatalf("nothing ran %q:\n%s", prefix, strings.Join(commands, "\n"))
	}
	return index
}

func TestFinalizeOrder(t *testing.T) {
	commands, err := runFinalize(t, initialize.Config{
		Module:       "github.com/you/acme",
		Database:     initialize.DatabasePostgres,
		JobProcessor: initialize.JobProcessorAbsurd,
		Templ:        true,
		Git:          true,
	}, "")
	if err != nil {
		t.Fatal(err)
	}

	// Each step needs what the one before it leaves.
	last := -1
	for _, step := range []string{
		"go mod init github.com/you/acme",
		"go get go@",
		"go get -tool github.com/a-h/templ/cmd/templ@",
		"make templ",
		"go mod init -modfile=go.tool.mod github.com/you/acme/tools",
		"go get -tool -modfile=go.tool.mod ",
		"make sqlc",
		"go mod tidy",
		"go get -u -t ./...",
		"go tool -modfile=go.tool.mod goimports -w -local github.com/you/acme .",
		"gofmt -w -s .",
		"make build",
		"git init",
		"git add -A",
		"git commit",
	} {
		index := indexOf(t, commands, step)
		if index <= last {
			t.Errorf("%q ran too early:\n%s", step, strings.Join(commands, "\n"))
		}
		last = index
	}

	// The update must not move the SDK away from the schema in the project.
	if update := commands[indexOf(t, commands, "go get -u")]; !strings.Contains(update, "absurd/sdks/go/absurd@v") {
		t.Errorf("%q should hold back Absurd", update)
	}
	if tools := commands[indexOf(t, commands, "go get -tool -modfile")]; !strings.Contains(tools, "sqlc") {
		t.Errorf("%q should pin sqlc", tools)
	}
}

func TestFinalizeLeavesOutWhatIsNotThere(t *testing.T) {
	commands, err := runFinalize(t, initialize.Config{}, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, unwanted := range []string{"templ", "absurd", "sqlc", "git "} {
		if all := strings.Join(commands, "\n"); strings.Contains(all, unwanted) {
			t.Errorf("a project with no parts should not need %q:\n%s", unwanted, all)
		}
	}
}

func TestFinalizeStopsAtTheFirstFailure(t *testing.T) {
	commands, err := runFinalize(t, initialize.Config{Git: true}, "go mod tidy")
	if err == nil {
		t.Fatal("expected an error")
	}
	if last := commands[len(commands)-1]; last != "go mod tidy" {
		t.Errorf("went on after the failure, to %q", last)
	}
}
