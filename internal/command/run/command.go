package run

import (
	"fmt"

	"github.com/gitkumi/snowflake/internal/initialize"
	"github.com/spf13/cobra"
)

func Command() *cobra.Command {
	var (
		quiet               bool
		module              string
		database            string
		jobProcessor        string
		cloud               string
		containerRuntime    string
		outputDir           string
		git                 bool
		smtp                bool
		storage             bool
		templ               bool
		devDBDashboard      bool
		devMailboxDashboard bool
		devStorageDashboard bool
		devJobsDashboard    bool
	)

	cmd := &cobra.Command{
		Use:   "run <name>",
		Short: "Create a new project using command-line flags",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return initialize.Run(&initialize.Config{
				Quiet:               quiet,
				Name:                args[0],
				Module:              module,
				Database:            initialize.Database(database),
				JobProcessor:        initialize.JobProcessor(jobProcessor),
				Cloud:               initialize.Cloud(cloud),
				ContainerRuntime:    initialize.ContainerRuntime(containerRuntime),
				Git:                 git,
				OutputDir:           outputDir,
				SMTP:                smtp,
				Storage:             storage,
				Templ:               templ,
				DevDBDashboard:      devDBDashboard,
				DevMailboxDashboard: devMailboxDashboard,
				DevStorageDashboard: devStorageDashboard,
				DevJobsDashboard:    devJobsDashboard,
			})
		},
	}

	cmd.Flags().StringVarP(&database, "database", "d", "none", fmt.Sprintf("Database type %v", initialize.AllDatabases))
	cmd.Flags().StringVarP(&containerRuntime, "container", "c", "podman", fmt.Sprintf("Container runtime %v", initialize.AllContainerRuntimes))
	cmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory for the generated project")
	cmd.Flags().StringVarP(&module, "module", "m", "", "Go module path, such as github.com/you/acme (default: the project name)")
	cmd.Flags().BoolVar(&quiet, "quiet", false, "Disable project generation messages")
	cmd.Flags().BoolVar(&git, "git", true, "Initialize git")
	cmd.Flags().StringVar(&jobProcessor, "jobs", "none", fmt.Sprintf("Job processor, postgres only %v", initialize.AllJobProcessors))
	cmd.Flags().StringVar(&cloud, "cloud", "none", fmt.Sprintf("Cloud to run on; gcp adds infra/, make deploy and a secret manager %v", initialize.AllClouds))
	cmd.Flags().BoolVar(&smtp, "smtp", false, "Add SMTP")
	cmd.Flags().BoolVar(&storage, "storage", false, "Add Storage (Google Cloud Storage with --cloud gcp, else S3)")
	cmd.Flags().BoolVar(&templ, "templ", false, "Add HTML (templ)")
	cmd.Flags().BoolVar(&devDBDashboard, "dev-db-dashboard", false, "Add dev database dashboard")
	cmd.Flags().BoolVar(&devMailboxDashboard, "dev-mailbox-dashboard", false, "Add dev mailbox dashboard")
	cmd.Flags().BoolVar(&devStorageDashboard, "dev-storage-dashboard", false, "Add dev storage dashboard")
	cmd.Flags().BoolVar(&devJobsDashboard, "dev-jobs-dashboard", false, "Add dev jobs dashboard")

	return cmd
}
