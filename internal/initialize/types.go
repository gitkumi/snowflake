package initialize

import (
	"fmt"
	"slices"
	"strings"
)

type Database string

const (
	DatabaseSQLite3  Database = "sqlite3"
	DatabasePostgres Database = "postgres"
	DatabaseMySQL    Database = "mysql"
	DatabaseMariaDB  Database = "mariadb"
	DatabaseNone     Database = "none"
)

var AllDatabases = []Database{
	DatabaseNone,
	DatabaseSQLite3,
	DatabasePostgres,
	DatabaseMySQL,
	DatabaseMariaDB,
}

func (d Database) String() string {
	return string(d)
}

func (d Database) IsValid() bool {
	return slices.Contains(AllDatabases, d)
}

// ConnString returns the connection string for the generated .env. The port is a
// reference to DB_PORT, which devenv.yaml reads too, so one edit moves both.
func (d Database) ConnString(projectName string) string {
	switch d {
	case DatabaseSQLite3:
		return projectName + "_dev.db"
	case DatabasePostgres:
		return fmt.Sprintf("user=postgres password=postgres dbname=%s host=localhost port=${DB_PORT} sslmode=disable", projectName)
	case DatabaseMySQL:
		return fmt.Sprintf("mysql:mysql@tcp(localhost:${DB_PORT})/%s?parseTime=true", projectName)
	case DatabaseMariaDB:
		return fmt.Sprintf("mariadb:mariadb@tcp(localhost:${DB_PORT})/%s?parseTime=true", projectName)
	default:
		return ""
	}
}

func (d Database) Driver() string {
	switch d {
	case DatabaseSQLite3:
		return "sqlite3"
	case DatabasePostgres:
		return "postgres"
	case DatabaseMySQL:
		return "mysql"
	case DatabaseMariaDB:
		return "mysql"
	default:
		return ""
	}
}

// Port returns the port the database server listens on, or 0 without a server.
func (d Database) Port() int {
	switch d {
	case DatabasePostgres:
		return 5432
	case DatabaseMySQL, DatabaseMariaDB:
		return 3306
	default:
		return 0
	}
}

// SQLDriver returns the database/sql driver name passed to sql.Open, matching
// the driver registered by the imported package. This differs from Driver
// (the goose dialect): PostgreSQL uses the "pgx" driver but the "postgres"
// goose dialect.
func (d Database) SQLDriver() string {
	switch d {
	case DatabaseSQLite3:
		return "sqlite3"
	case DatabasePostgres:
		return "pgx"
	case DatabaseMySQL:
		return "mysql"
	case DatabaseMariaDB:
		return "mysql"
	default:
		return ""
	}
}

func (d Database) SQLCEngine() string {
	switch d {
	case DatabaseSQLite3:
		return "sqlite"
	case DatabasePostgres:
		return "postgresql"
	case DatabaseMySQL:
		return "mysql"
	case DatabaseMariaDB:
		return "mysql"
	default:
		return ""
	}
}

func (d Database) Import() string {
	switch d {
	case DatabaseSQLite3:
		return "github.com/mattn/go-sqlite3"
	case DatabasePostgres:
		return "github.com/jackc/pgx/v5/stdlib"
	case DatabaseMySQL:
		return "github.com/go-sql-driver/mysql"
	case DatabaseMariaDB:
		return "github.com/go-sql-driver/mysql"
	default:
		return ""
	}
}

type JobProcessor string

const (
	JobProcessorNone   JobProcessor = "none"
	JobProcessorAbsurd JobProcessor = "absurd"
)

var AllJobProcessors = []JobProcessor{
	JobProcessorNone,
	JobProcessorAbsurd,
}

func (j JobProcessor) IsValid() bool {
	return slices.Contains(AllJobProcessors, j)
}

func (j JobProcessor) String() string {
	return string(j)
}

// Cloud is where the project runs. It brings the infrastructure code for OpenTofu,
// `make deploy` and the cloud's own secret manager and file storage.
type Cloud string

const (
	CloudNone Cloud = "none"
	CloudGCP  Cloud = "gcp"
)

var AllClouds = []Cloud{
	CloudNone,
	CloudGCP,
}

func (c Cloud) IsValid() bool {
	return slices.Contains(AllClouds, c)
}

func (c Cloud) String() string {
	return string(c)
}

// Databases lists the databases that the project can use on this cloud. Cloud SQL
// has no MariaDB.
func (c Cloud) Databases() []Database {
	switch c {
	case CloudGCP:
		return []Database{DatabaseNone, DatabaseSQLite3, DatabasePostgres, DatabaseMySQL}
	default:
		return AllDatabases
	}
}

type ContainerRuntime string

const (
	ContainerRuntimePodman ContainerRuntime = "podman"
	ContainerRuntimeDocker ContainerRuntime = "docker"
)

var AllContainerRuntimes = []ContainerRuntime{
	ContainerRuntimePodman,
	ContainerRuntimeDocker,
}

func (c ContainerRuntime) IsValid() bool {
	return slices.Contains(AllContainerRuntimes, c)
}

func (c ContainerRuntime) String() string {
	return string(c)
}

type enum interface {
	~string
	IsValid() bool
}

func parseEnum[T enum](value string, defaultValue T, typeName string, allValues any) (T, error) {
	v := T(strings.TrimSpace(value))
	if v == "" {
		v = defaultValue
	}
	if !v.IsValid() {
		return "", fmt.Errorf("invalid %s: %s. Must be one of: %v", typeName, value, allValues)
	}
	return v, nil
}

func ParseDatabase(value string) (Database, error) {
	return parseEnum[Database](value, DatabaseNone, "database type", AllDatabases)
}

func ParseContainerRuntime(value string) (ContainerRuntime, error) {
	return parseEnum[ContainerRuntime](value, ContainerRuntimePodman, "container runtime", AllContainerRuntimes)
}

func ParseCloud(value string) (Cloud, error) {
	return parseEnum[Cloud](value, CloudNone, "cloud", AllClouds)
}

func ParseJobProcessor(value string) (JobProcessor, error) {
	return parseEnum[JobProcessor](value, JobProcessorNone, "job processor", AllJobProcessors)
}
