package generate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const migrationTimeFormat = "20060102150405"

// nextMigrationPath returns the path for a new migration that creates table. It
// fails when a migration with that name already exists.
func nextMigrationPath(migrationsDir string, table string, now time.Time) (string, error) {
	entries, err := os.ReadDir(migrationsDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("failed to read migrations: %w", err)
	}

	version, err := strconv.ParseInt(now.Format(migrationTimeFormat), 10, 64)
	if err != nil {
		return "", fmt.Errorf("failed to create migration version: %w", err)
	}

	for _, entry := range entries {
		prefix, name, found := strings.Cut(entry.Name(), "_")
		if !found || filepath.Ext(name) != ".sql" {
			continue
		}
		existing, err := strconv.ParseInt(prefix, 10, 64)
		if err != nil {
			continue
		}

		if name == table+".sql" {
			return "", fmt.Errorf("migration %s already exists", entry.Name())
		}
		// goose panics on duplicate versions, which a timestamp alone allows when
		// two migrations are generated within the same second.
		if existing >= version {
			version = existing + 1
		}
	}

	return filepath.Join(migrationsDir, fmt.Sprintf("%d_%s.sql", version, table)), nil
}
