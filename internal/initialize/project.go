package initialize

import (
	"regexp"
	"strings"
)

type Project struct {
	*Config
	fileExclusions []FileExclusion
}

type FileExclusion struct {
	FilePaths []string
	Check     func(*Project) bool
}

func NewProject(cfg *Config) *Project {
	project := &Project{
		Config: cfg,
	}

	project.fileExclusions = []FileExclusion{
		{
			FilePaths: []string{
				"/Dockerfile",
				"/.dockerignore",
			},
			Check: func(p *Project) bool { return !p.HasDockerfile() },
		},
		{
			FilePaths: []string{
				"/.github/workflows/ci.yml",
			},
			Check: func(p *Project) bool { return !p.Git },
		},
		{
			FilePaths: []string{
				"/cmd/app/local.go",
				"/cmd/app/local_test.go",
			},
			Check: func(p *Project) bool { return !p.HasDevRoutes() },
		},
		{
			FilePaths: []string{
				"/devenv.yaml",
			},
			Check: func(p *Project) bool { return !p.HasDevEnv() },
		},
		{
			FilePaths: []string{
				"/internal/smtp/",
				"/cmd/app/handlers/send_handler.go",
			},
			Check: func(p *Project) bool { return !p.SMTP },
		},
		{
			FilePaths: []string{
				"/internal/smtp/handler.go",
				"/internal/smtp/handler_test.go",
				"/internal/smtp/layout.templ",
				"/internal/smtp/list.templ",
				"/internal/smtp/show.templ",
			},
			Check: func(p *Project) bool { return !p.DevMailboxDashboard },
		},
		{
			FilePaths: []string{
				"/internal/storage/",
				"/cmd/app/handlers/storage_handler.go",
			},
			Check: func(p *Project) bool { return !p.Storage },
		},
		{
			FilePaths: []string{
				"/internal/storage/handler.go",
				"/internal/storage/handler_test.go",
				"/internal/storage/layout.templ",
				"/internal/storage/list.templ",
				"/internal/storage/show.templ",
			},
			Check: func(p *Project) bool { return !p.DevStorageDashboard },
		},
		{
			FilePaths: []string{
				"/internal/db/dev_db.go",
				"/internal/db/dev_db_handler.go",
				"/internal/db/dev_db_queries.go",
				"/internal/db/dev_db_test.go",
				"/internal/db/dev_db_layout.templ",
				"/internal/db/dev_db_row_form.templ",
				"/internal/db/dev_db_rows.templ",
				"/internal/db/dev_db_tables.templ",
			},
			Check: func(p *Project) bool { return !p.DevDBDashboard },
		},
		{
			FilePaths: []string{
				"/internal/jobs/dev_jobs.go",
				"/internal/jobs/dev_jobs.templ",
			},
			Check: func(p *Project) bool { return !p.DevJobsDashboard },
		},
		{
			FilePaths: []string{
				"/sqlc.yaml",
				"/cmd/app/sql/sql.go",
				"/cmd/app/sql/migrations/",
				"/cmd/app/sql/queries/",
				"/cmd/app/handlers/post_handler.go",
				"/cmd/migrator/main.go",
				"/internal/db/db.go",
			},
			Check: func(p *Project) bool { return p.Database == DatabaseNone },
		},
		{
			FilePaths: []string{
				"/internal/jobs/",
				"/cmd/app/handlers/jobs_handler.go",
			},
			Check: func(p *Project) bool { return !p.HasJobs() },
		},
		{
			FilePaths: []string{
				"/infra/",
				"/internal/secrets/",
				"/scripts/deploy.sh",
			},
			Check: func(p *Project) bool { return !p.HasCloud() },
		},
		{
			FilePaths: []string{
				"/internal/storage/gcs.go",
				"/internal/storage/gcs_test.go",
			},
			Check: func(p *Project) bool { return p.Cloud != CloudGCP },
		},
		{
			FilePaths: []string{
				"/infra/cloud_sql.tf",
			},
			Check: func(p *Project) bool { return !p.HasDatabaseService() },
		},
		{
			FilePaths: []string{
				"/cmd/start/",
				"/infra/litestream.tf",
				"/internal/lock/",
				"/litestream.yml",
			},
			Check: func(p *Project) bool { return !p.HasLitestream() },
		},
		{
			FilePaths: []string{
				"/infra/gcs.tf",
			},
			Check: func(p *Project) bool { return !p.Storage },
		},
		{
			FilePaths: []string{
				"/internal/storage/s3.go",
				"/internal/storage/s3_test.go",
			},
			Check: func(p *Project) bool { return p.Cloud == CloudGCP },
		},
		{
			FilePaths: []string{
				"/internal/html/",
				"/cmd/app/handlers/page_handler.go",
			},
			Check: func(p *Project) bool { return !p.Templ },
		},
	}

	return project
}

func (p *Project) HasDatabase() bool {
	return p.Database != DatabaseNone
}

// HasDockerfile reports whether the project gets a Dockerfile. SQLite keeps its
// data in a file beside the app, so a project with nothing but SQLite gets none,
// unless it runs in a cloud.
func (p *Project) HasDockerfile() bool {
	return p.Database != DatabaseSQLite3 || p.HasCloud()
}

// CrossCompiles reports whether the image is compiled on the builder's own
// platform for the cloud's. SQLite's driver is in C, so that would need a second C
// compiler; there, the builder emulates the cloud's platform.
func (p *Project) CrossCompiles() bool {
	return p.HasCloud() && p.Database != DatabaseSQLite3
}

// HasLitestream reports whether Litestream copies the database to a bucket. A
// cloud gives the app no disk that lasts, so SQLite needs it there.
func (p *Project) HasLitestream() bool {
	return p.Database == DatabaseSQLite3 && p.HasCloud()
}

// ImageName is the name of the app's container image. Image names are lower case.
func (p *Project) ImageName() string {
	return strings.ToLower(p.Name) + "-app"
}

// HasDevRoutes reports whether the app serves anything under /dev. Storage
// always does: its development URLs point there.
func (p *Project) HasDevRoutes() bool {
	return p.Storage || p.HasDashboard()
}

// HasGenerate reports whether the project has any code to generate.
func (p *Project) HasGenerate() bool {
	return p.Templ || p.HasDatabase()
}

func (p *Project) HasJobs() bool {
	return p.JobProcessor != JobProcessorNone
}

func (p *Project) HasCloud() bool {
	return p.Cloud != CloudNone
}

// maxCloudName is what the cloud leaves for the project's name. The tightest
// limit is a Google service account's: 30 characters, for this name, a hyphen,
// an environment of up to 10 and "-app".
const maxCloudName = 15

var notInCloudName = regexp.MustCompile(`[^a-z0-9]+`)

// CloudName is the project's name as a cloud accepts it in the names of
// resources: short, in lower case, with hyphens, and starting with a letter.
func (p *Project) CloudName() string {
	name := strings.Trim(notInCloudName.ReplaceAllString(strings.ToLower(p.Name), "-"), "-")
	if name == "" || name[0] < 'a' {
		name = "app-" + name
	}
	if len(name) > maxCloudName {
		name = name[:maxCloudName]
	}
	return strings.Trim(name, "-")
}

// HasDatabaseService reports whether the database runs as its own container.
// SQLite is a file, so it needs no service.
func (p *Project) HasDatabaseService() bool {
	return p.Database == DatabasePostgres || p.Database == DatabaseMySQL || p.Database == DatabaseMariaDB
}

// HasDevEnv reports whether the project gets a devenv.yaml. It holds the
// accessory services only — the app itself runs natively on the host — so
// there is nothing to run without a database service.
func (p *Project) HasDevEnv() bool {
	return p.HasDatabaseService()
}

func (p *Project) ExcludeFile(templateFileName string) bool {
	fileName := strings.TrimSuffix(templateFileName, ".templ")

	for _, exclusion := range p.fileExclusions {
		for _, filePath := range exclusion.FilePaths {
			inFolder := strings.HasSuffix(filePath, "/") && strings.HasPrefix(fileName, filePath)
			if (fileName == filePath || inFolder) && exclusion.Check(p) {
				return true
			}
		}
	}

	return false
}
