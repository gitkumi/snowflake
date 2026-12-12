package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/huh/v2"
	"github.com/gitkumi/snowflake/internal/initialize"
	"github.com/spf13/cobra"
)

func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new",
		Short: "Create a new project using the TUI",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := &initialize.Config{}
			projectPath := ""
			module := ""
			cloud := initialize.AllClouds[0]
			database := initialize.AllDatabases[0]
			jobProcessor := initialize.AllJobProcessors[0]
			containerRuntime := initialize.AllContainerRuntimes[0] // Defaults to Podman
			selectedFeatures := []string{"Git"}
			selectedDashboards := []string{}

			projectPathGroup := huh.NewGroup(
				huh.NewInput().
					Title("Project path").
					Placeholder("./acme").
					Validate(validateProjectPath).
					Value(&projectPath),
				huh.NewInput().
					Title("Go module").
					Description("Leave empty to use the project's name.").
					Placeholder("github.com/you/acme").
					Validate(validateModule).
					Value(&module),
			)

			// The cloud comes first: it decides what the later questions offer.
			cloudGroup := huh.NewGroup(
				huh.NewSelect[initialize.Cloud]().
					Title("Select cloud").
					Description("Adds its infrastructure and `make deploy`.").
					Options(
						huh.NewOption("None", initialize.CloudNone),
						huh.NewOption("Google Cloud (Cloud Run)", initialize.CloudGCP),
					).
					Value(&cloud),
			)

			featureOptions := []huh.Option[string]{
				huh.NewOption("Git", "Git"),
				huh.NewOption("SMTP", "SMTP"),
				huh.NewOption("Object Storage", "Storage"),
				huh.NewOption("HTML (templ)", "Templ"),
			}
			featuresGroup := huh.NewGroup(
				huh.NewMultiSelect[string]().
					Title("Add features").
					Options(featureOptions...).
					// Without a height, huh v2 hides the last option: it sizes the
					// list to the options, then subtracts the title line.
					Height(len(featureOptions) + 1).
					Value(&selectedFeatures),
			)

			databaseGroup := huh.NewGroup(
				huh.NewSelect[initialize.Database]().
					Title("Select database").
					OptionsFunc(func() []huh.Option[initialize.Database] {
						return only(cloud.Databases(),
							huh.NewOption("None", initialize.DatabaseNone),
							huh.NewOption("SQLite3", initialize.DatabaseSQLite3),
							huh.NewOption("Postgres", initialize.DatabasePostgres),
							huh.NewOption("MySQL", initialize.DatabaseMySQL),
							huh.NewOption("MariaDB", initialize.DatabaseMariaDB),
						)
					}, &cloud).
					Value(&database),
			)

			jobProcessorGroup := huh.NewGroup(
				huh.NewSelect[initialize.JobProcessor]().
					Title("Select job processor").
					Options(
						huh.NewOption("None", initialize.JobProcessorNone),
						huh.NewOption("Absurd", initialize.JobProcessorAbsurd),
					).
					Value(&jobProcessor),
			).WithHideFunc(func() bool {
				// Job processing is currently only supported on Postgres.
				return database != initialize.DatabasePostgres
			})

			// dashboardOptions lists the dashboards of the parts chosen so far.
			dashboardOptions := func() []huh.Option[string] {
				var opts []huh.Option[string]
				if database != initialize.DatabaseNone {
					opts = append(opts, huh.NewOption("Database", "DevDBDashboard"))
				}
				if slices.Contains(selectedFeatures, "SMTP") {
					opts = append(opts, huh.NewOption("Mailbox", "DevMailboxDashboard"))
				}
				if slices.Contains(selectedFeatures, "Storage") {
					opts = append(opts, huh.NewOption("Storage", "DevStorageDashboard"))
				}
				if hasJobs(database, jobProcessor) {
					opts = append(opts, huh.NewOption("Jobs", "DevJobsDashboard"))
				}
				return opts
			}

			dashboardsGroup := huh.NewGroup(
				huh.NewMultiSelect[string]().
					Title("Add dev dashboards").
					OptionsFunc(dashboardOptions, []any{&selectedFeatures, &database, &jobProcessor}).
					Value(&selectedDashboards),
			).WithHideFunc(func() bool {
				return len(dashboardOptions()) == 0
			})

			containerRuntimeGroup := huh.NewGroup(
				huh.NewSelect[initialize.ContainerRuntime]().
					Title("Select container runtime").
					Options(
						huh.NewOption("Podman", initialize.ContainerRuntimePodman),
						huh.NewOption("Docker", initialize.ContainerRuntimeDocker),
					).
					Value(&containerRuntime),
			)

			initialForm := huh.NewForm(
				projectPathGroup,
				cloudGroup,
				databaseGroup,
				jobProcessorGroup,
				featuresGroup,
				dashboardsGroup,
				containerRuntimeGroup,
			)

			if err := initialForm.Run(); err != nil {
				return fmt.Errorf("run form: %w", err)
			}

			name, outputDir, err := ParseProjectPath(projectPath)
			if err != nil {
				return err
			}

			cfg.Name = name
			cfg.Module = module
			cfg.OutputDir = outputDir
			cfg.Cloud = cloud
			cfg.Database = database
			// The form keeps the answer to a question that a later answer hid, so
			// take it only if it still applies.
			if hasJobs(database, jobProcessor) {
				cfg.JobProcessor = jobProcessor
			}
			cfg.ContainerRuntime = containerRuntime

			cfg.Git = slices.Contains(selectedFeatures, "Git")
			cfg.SMTP = slices.Contains(selectedFeatures, "SMTP")
			cfg.Storage = slices.Contains(selectedFeatures, "Storage")
			cfg.Templ = slices.Contains(selectedFeatures, "Templ")

			hasDashboard := func(value string) bool {
				return slices.Contains(selectedDashboards, value) &&
					slices.ContainsFunc(dashboardOptions(), func(o huh.Option[string]) bool { return o.Value == value })
			}
			cfg.DevDBDashboard = hasDashboard("DevDBDashboard")
			cfg.DevMailboxDashboard = hasDashboard("DevMailboxDashboard")
			cfg.DevStorageDashboard = hasDashboard("DevStorageDashboard")
			cfg.DevJobsDashboard = hasDashboard("DevJobsDashboard")

			return initialize.Run(cfg)
		},
	}

	return cmd
}

// only returns the options whose value is in allowed.
func only[T comparable](allowed []T, options ...huh.Option[T]) []huh.Option[T] {
	return slices.DeleteFunc(options, func(o huh.Option[T]) bool {
		return !slices.Contains(allowed, o.Value)
	})
}

// hasJobs reports whether the project gets a job processor. Only Postgres can
// run one.
func hasJobs(database initialize.Database, jobProcessor initialize.JobProcessor) bool {
	return database == initialize.DatabasePostgres && jobProcessor != initialize.JobProcessorNone
}

func validateProjectPath(input string) error {
	name, _, err := ParseProjectPath(input)
	if err != nil {
		return err
	}
	return initialize.ValidateName(name)
}

func validateModule(input string) error {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}
	return initialize.ValidateModule(input)
}

func ParseProjectPath(input string) (name string, outputDir string, err error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", "", fmt.Errorf("project path cannot be empty")
	}

	cleaned := filepath.Clean(input)
	if cleaned == "." || cleaned == "/" {
		return "", "", fmt.Errorf("project path must include a project name")
	}

	resolved := cleaned
	if !filepath.IsAbs(resolved) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", "", fmt.Errorf("failed to get current directory: %w", err)
		}
		resolved = filepath.Join(cwd, resolved)
	}

	return filepath.Base(resolved), filepath.Dir(resolved), nil
}
