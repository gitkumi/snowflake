package initialize

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

type Command struct {
	Message string
	Name    string
	Args    []string
}

// toolModFile pins the tools the Makefile runs. It is apart from go.mod so that
// the tools' own dependencies do not change the versions the app uses.
const toolModFile = "go.tool.mod"

// goVersion is the Go release that new projects use, at its newest patch. Without
// it, go.mod takes the version installed here, which may have known
// vulnerabilities that fail `make audit`. The Dockerfile must use the same one.
const goVersion = "1.27"

// absurdVersion is the release that internal/jobs/schema/absurd.sql comes from.
// Update both together.
const absurdVersion = "0.5.1"

// AbsurdVersion is the release whose schema the project starts with.
func (p *Project) AbsurdVersion() string {
	return absurdVersion
}

// projectTools lists the tools pinned in toolModFile. templ is not one of them:
// it is pinned in go.mod, where its version matches the templ library.
func projectTools(project *Project) []string {
	tools := []string{
		"github.com/air-verse/air@latest",
		"golang.org/x/tools/cmd/goimports@latest",
		"golang.org/x/vuln/cmd/govulncheck@latest",
		"gotest.tools/gotestsum@latest",
		"honnef.co/go/tools/cmd/staticcheck@latest",
	}
	if project.HasDatabase() {
		tools = append(tools, "github.com/sqlc-dev/sqlc/cmd/sqlc@latest")
	}
	return tools
}

func runCommand(cmd Command, workDir string, quiet bool) error {
	if _, err := exec.LookPath(cmd.Name); err != nil {
		return fmt.Errorf("%s is not installed or not found in PATH", cmd.Name)
	}

	if cmd.Message != "" && !quiet {
		fmt.Println(cmd.Message)
	}

	execCmd := exec.Command(cmd.Name, cmd.Args...)
	execCmd.Dir = workDir

	if quiet {
		execCmd.Stdout = io.Discard
	} else {
		execCmd.Stdout = os.Stdout
	}
	execCmd.Stderr = os.Stderr

	return execCmd.Run()
}

func runCommands(commands []Command, workDir string, quiet bool) error {
	for _, cmd := range commands {
		if err := runCommand(cmd, workDir, quiet); err != nil {
			return err
		}
	}
	return nil
}

func runPostCommands(project *Project, outputPath string, quiet bool) error {
	commands := []Command{
		{
			Message: "snowflake: go mod init",
			Name:    "go",
			Args:    []string{"mod", "init", project.Module},
		},
		{
			Message: "snowflake: set Go version",
			Name:    "go",
			Args:    []string{"get", "go@" + goVersion},
		},
	}

	// templ generate must run before go mod tidy so _templ.go files exist
	if project.Templ {
		commands = append(commands, Command{
			Message: "snowflake: pin templ",
			Name:    "go",
			Args:    []string{"get", "-tool", "github.com/a-h/templ/cmd/templ@latest"},
		}, Command{
			Message: "snowflake: make templ",
			Name:    "make",
			Args:    []string{"templ"},
		})
	}

	commands = append(commands, Command{
		Message: "snowflake: pin tools",
		Name:    "go",
		Args:    []string{"mod", "init", "-modfile=" + toolModFile, project.Module + "/tools"},
	}, Command{
		Name: "go",
		Args: []string{"get", "-modfile=" + toolModFile, "go@" + goVersion},
	}, Command{
		Name: "go",
		Args: append([]string{"get", "-tool", "-modfile=" + toolModFile}, projectTools(project)...),
	})

	// The handlers import the code that sqlc writes, so go mod tidy needs it too.
	if project.HasDatabase() {
		commands = append(commands, Command{
			Message: "snowflake: make sqlc",
			Name:    "make",
			Args:    []string{"sqlc"},
		})
	}

	update := []string{"get", "-u", "-t", "./..."}
	if project.HasJobs() {
		// The schema in internal/jobs/schema must match the SDK, so hold it back.
		update = append(update, "github.com/earendil-works/absurd/sdks/go/absurd@v"+absurdVersion)
	}

	commands = append(commands, Command{
		Message: "snowflake: go mod tidy",
		Name:    "go",
		Args:    []string{"mod", "tidy"},
	}, Command{
		// go mod tidy picks the oldest indirect versions that work, and some of
		// those have known vulnerabilities that fail `make audit`.
		Message: "snowflake: update packages",
		Name:    "go",
		Args:    update,
	}, Command{
		Name: "go",
		Args: []string{"mod", "tidy"},
	}, Command{
		// goimports groups imports (stdlib / third-party / local) so generated
		// files are formatted the way the project's own `make tidy` expects,
		// regardless of how the templates ordered their imports.
		Message: "snowflake: goimports",
		Name:    "go",
		Args:    []string{"tool", "-modfile=" + toolModFile, "goimports", "-w", "-local", project.Module, "."},
	}, Command{
		Message: "snowflake: gofmt",
		Name:    "gofmt",
		Args:    []string{"-w", "-s", "."},
	}, Command{
		Message: "snowflake: make build",
		Name:    "make",
		Args:    []string{"build"},
	})

	return runCommands(commands, outputPath, quiet)
}

func runGitCommands(outputPath string, quiet bool) error {
	if _, err := exec.LookPath("git"); err != nil {
		fmt.Println("git is not installed or not found in PATH. skipping git initialization")
		return nil
	}

	commands := []Command{
		{
			Message: "",
			Name:    "git",
			Args:    []string{"init"},
		},
		{
			Message: "",
			Name:    "git",
			Args:    []string{"add", "-A"},
		},
		{
			Message: "",
			Name:    "git",
			Args:    []string{"commit", "-m", "Initialize Snowflake project"},
		},
	}

	if !quiet {
		fmt.Println("snowflake: initializing git")
	}

	return runCommands(commands, outputPath, quiet)
}
