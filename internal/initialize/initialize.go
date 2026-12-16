package initialize

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"

	initializetemplate "github.com/gitkumi/snowflake/internal/initialize/template"
)

type Config struct {
	Quiet     bool
	OutputDir string
	Git       bool

	Name string
	// Module is the Go module path. It defaults to Name.
	Module           string
	Database         Database
	ContainerRuntime ContainerRuntime

	SMTP         bool
	Storage      bool
	JobProcessor JobProcessor
	Cloud        Cloud
	Templ        bool

	DevDBDashboard      bool
	DevMailboxDashboard bool
	DevStorageDashboard bool
	DevJobsDashboard    bool
}

// HasDashboard reports whether the project gets any dev dashboard.
func (c *Config) HasDashboard() bool {
	return c.DevDBDashboard || c.DevMailboxDashboard || c.DevStorageDashboard || c.DevJobsDashboard
}

// Generate creates the project files without running any external commands.
func Generate(cfg *Config) error {
	project, outputPath, err := prepare(cfg)
	if err != nil {
		return err
	}

	databaseFragments, err := initializetemplate.CreateDatabaseFragments(string(project.Database))
	if err != nil {
		return err
	}

	return createFiles(project, outputPath, initializetemplate.BaseFiles, databaseFragments, cfg.Quiet)
}

// Finalize runs post-generation commands for a previously generated project.
func Finalize(cfg *Config) error {
	project, outputPath, err := prepare(cfg)
	if err != nil {
		return err
	}

	if err := runPostCommands(project, outputPath, cfg.Quiet); err != nil {
		return err
	}

	if cfg.Git {
		if err := runGitCommands(outputPath, cfg.Quiet); err != nil {
			return err
		}
	}

	printSuccessMessage(project, outputPath, cfg.Quiet)

	return nil
}

func Run(cfg *Config) error {
	if err := Generate(cfg); err != nil {
		return err
	}

	return Finalize(cfg)
}

func prepare(cfg *Config) (*Project, string, error) {
	if err := normalizeConfig(cfg); err != nil {
		return nil, "", err
	}

	project := NewProject(cfg)
	outputPath := filepath.Join(cfg.OutputDir, cfg.Name)

	return project, outputPath, nil
}

func processTemplate(templateContent []byte, templateFileName string,
	databaseFragments map[string]string, project *Project, buf *bytes.Buffer) ([]byte, error) {

	rootTemplate := template.New(filepath.Base(templateFileName))

	// Add database fragments as sub-templates
	for name, fragment := range databaseFragments {
		fragmentTemplate := rootTemplate.New(name)
		if _, err := fragmentTemplate.Parse(fragment); err != nil {
			return nil, fmt.Errorf("failed to parse database fragment %s: %w", name, err)
		}
	}

	// Parse the main template
	if _, err := rootTemplate.Parse(string(templateContent)); err != nil {
		return nil, fmt.Errorf("failed to parse template %s: %w", templateFileName, err)
	}

	// Execute the template with the project data
	buf.Reset()
	if err := rootTemplate.Execute(buf, project); err != nil {
		return nil, fmt.Errorf("error executing template %s: %w", templateFileName, err)
	}

	return buf.Bytes(), nil
}

func createFiles(project *Project, outputPath string, templateFiles fs.FS,
	databaseFragments map[string]string, quiet bool) error {

	if !quiet {
		fmt.Println("Generating files...")
	}

	type outputFile struct {
		path    string
		content []byte
	}
	var files []outputFile

	err := fs.WalkDir(templateFiles, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		templateFileName := strings.TrimPrefix(path, "base")
		targetPath := filepath.Join(outputPath, templateFileName)

		if project.ExcludeFile(templateFileName) {
			return nil
		}

		content, err := fs.ReadFile(templateFiles, path)
		if err != nil {
			return err
		}

		var buf bytes.Buffer
		processedContent, err := processTemplate(content, templateFileName, databaseFragments, project, &buf)
		if err != nil {
			return err
		}

		outputFilePath := strings.TrimSuffix(targetPath, ".templ")
		if filepath.Ext(outputFilePath) == ".go" {
			processedContent, err = removeUnusedImports(outputFilePath, processedContent)
			if err != nil {
				return fmt.Errorf("template %s does not give valid Go: %w", templateFileName, err)
			}
		}

		files = append(files, outputFile{
			path:    outputFilePath,
			content: processedContent,
		})
		// A fresh clone copies .env.example to .env, so the two start the same.
		if templateFileName == "/.env.templ" {
			files = append(files, outputFile{
				path:    filepath.Join(outputPath, ".env.example"),
				content: processedContent,
			})
		}
		return nil
	})
	if err != nil {
		return err
	}

	// These are created later by `go mod init`, which fails if they exist.
	paths := []string{
		filepath.Join(outputPath, "go.mod"),
		filepath.Join(outputPath, toolModFile),
	}
	for _, file := range files {
		paths = append(paths, file.path)
	}
	if err := checkNoExistingFiles(outputPath, paths); err != nil {
		return err
	}

	for _, file := range files {
		targetDir := filepath.Dir(file.path)
		if err := os.MkdirAll(targetDir, 0777); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", targetDir, err)
		}
		if err := os.WriteFile(file.path, file.content, 0666); err != nil {
			return fmt.Errorf("failed to write %s: %w", file.path, err)
		}
	}

	return nil
}

// checkNoExistingFiles fails when generating would overwrite any of paths.
// Unrelated files, such as the .git directory of a fresh clone, are fine.
func checkNoExistingFiles(outputPath string, paths []string) error {
	var existing []string
	for _, path := range paths {
		if _, err := os.Lstat(path); err == nil {
			rel, err := filepath.Rel(outputPath, path)
			if err != nil {
				rel = path
			}
			existing = append(existing, rel)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("failed to check %s: %w", path, err)
		}
	}

	if len(existing) > 0 {
		return fmt.Errorf("%s already contains files that would be overwritten: %s", outputPath, strings.Join(existing, ", "))
	}
	return nil
}

// The name becomes a folder, a container, a database and, by default, a Go
// module, so it holds only the characters that all of them accept.
var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidateName reports why name cannot be a project's name.
func ValidateName(name string) error {
	if name == "" {
		return errors.New("project name cannot be empty")
	}
	if !namePattern.MatchString(name) {
		return fmt.Errorf("invalid project name %q: use only letters, digits, dots, hyphens and underscores, and start with a letter or digit", name)
	}
	return nil
}

var modulePattern = regexp.MustCompile(`^[A-Za-z0-9_~-][A-Za-z0-9._~-]*(/[A-Za-z0-9_~-][A-Za-z0-9._~-]*)*$`)

// ValidateModule reports why module cannot be a Go module path.
func ValidateModule(module string) error {
	if !modulePattern.MatchString(module) {
		return fmt.Errorf("invalid Go module path %q: use a path such as github.com/you/acme", module)
	}
	return nil
}

func normalizeConfig(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("config cannot be nil")
	}

	cfg.Name = strings.TrimSpace(cfg.Name)
	if err := ValidateName(cfg.Name); err != nil {
		return err
	}

	cfg.Module = strings.TrimSpace(cfg.Module)
	if cfg.Module == "" {
		cfg.Module = cfg.Name
	}
	if err := ValidateModule(cfg.Module); err != nil {
		return err
	}

	var err error
	if cfg.Database, err = ParseDatabase(string(cfg.Database)); err != nil {
		return err
	}
	if cfg.JobProcessor, err = ParseJobProcessor(string(cfg.JobProcessor)); err != nil {
		return err
	}
	if cfg.Cloud, err = ParseCloud(string(cfg.Cloud)); err != nil {
		return err
	}
	if cfg.ContainerRuntime, err = ParseContainerRuntime(string(cfg.ContainerRuntime)); err != nil {
		return err
	}

	if cfg.JobProcessor != JobProcessorNone && cfg.Database != DatabasePostgres {
		return fmt.Errorf("jobs need the postgres database, not %s", cfg.Database)
	}
	if cfg.DevDBDashboard && cfg.Database == DatabaseNone {
		return errors.New("the database dashboard needs a database")
	}
	if cfg.DevMailboxDashboard && !cfg.SMTP {
		return errors.New("the mailbox dashboard needs SMTP")
	}
	if cfg.DevStorageDashboard && !cfg.Storage {
		return errors.New("the storage dashboard needs storage")
	}
	if cfg.DevJobsDashboard && cfg.JobProcessor == JobProcessorNone {
		return errors.New("the jobs dashboard needs a job processor")
	}

	if cfg.Cloud != CloudNone {
		if databases := cfg.Cloud.Databases(); !slices.Contains(databases, cfg.Database) {
			return fmt.Errorf("the %s cloud cannot run %s. Must be one of: %v", cfg.Cloud, cfg.Database, databases)
		}
	}

	// Dev dashboards require Templ for their UIs.
	if cfg.HasDashboard() {
		cfg.Templ = true
	}

	if strings.TrimSpace(cfg.OutputDir) == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("failed to get current directory: %w", err)
		}
		cfg.OutputDir = cwd
	} else if cfg.OutputDir = filepath.Clean(cfg.OutputDir); !filepath.IsAbs(cfg.OutputDir) {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("failed to get current directory: %w", err)
		}
		cfg.OutputDir = filepath.Join(cwd, cfg.OutputDir)
	}

	if err := os.MkdirAll(cfg.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory %s: %w", cfg.OutputDir, err)
	}

	return nil
}

// displayPath returns the shortest path that leads from the current directory to
// path: relative when path is below it, absolute otherwise.
func displayPath(path string) string {
	if cwd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(cwd, path); err == nil && filepath.IsLocal(rel) {
			path = rel
		}
	}
	if strings.ContainsAny(path, " \t") {
		return strconv.Quote(path)
	}
	return path
}

func printSuccessMessage(project *Project, outputPath string, quiet bool) {
	if quiet {
		return
	}

	fmt.Println("")
	successMessage := fmt.Sprintf(`✅ Snowflake project '%s' created! 🎉

Run your new project:

  $ cd %s`, project.Name, displayPath(outputPath))

	if project.HasDevEnv() || project.HasDatabase() {
		successMessage += `
  $ make setup # Get the project ready to run`
	}
	successMessage += `
  $ make dev`

	fmt.Println(successMessage)
}
