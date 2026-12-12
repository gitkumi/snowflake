package tui

import (
	"slices"
	"testing"

	"charm.land/huh/v2"
	"github.com/gitkumi/snowflake/internal/initialize"
)

// The form must offer what the cloud can run, in the form's own order.
func TestOnly(t *testing.T) {
	options := only(initialize.CloudGCP.Databases(),
		huh.NewOption("Postgres", initialize.DatabasePostgres),
		huh.NewOption("MariaDB", initialize.DatabaseMariaDB),
		huh.NewOption("None", initialize.DatabaseNone),
	)
	var got []initialize.Database
	for _, option := range options {
		got = append(got, option.Value)
	}
	if want := []initialize.Database{initialize.DatabasePostgres, initialize.DatabaseNone}; !slices.Equal(got, want) {
		t.Errorf("offered %v, want %v", got, want)
	}
}

func TestHasJobs(t *testing.T) {
	for _, database := range initialize.AllDatabases {
		if got, want := hasJobs(database, initialize.JobProcessorAbsurd), database == initialize.DatabasePostgres; got != want {
			t.Errorf("with %s, hasJobs gave %t", database, got)
		}
		if hasJobs(database, initialize.JobProcessorNone) {
			t.Errorf("with %s and no job processor, hasJobs gave true", database)
		}
	}
}
