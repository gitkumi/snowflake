package generate

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNextMigrationPath(t *testing.T) {
	now := time.Date(2026, 3, 23, 16, 11, 13, 0, time.UTC)

	tests := []struct {
		name     string
		existing []string
		want     string
	}{
		{"no migrations", nil, "20260323161113_posts.sql"},
		{"older migration", []string{"20260101000000_users.sql"}, "20260323161113_posts.sql"},
		{"same second", []string{"20260323161113_users.sql"}, "20260323161114_posts.sql"},
		{"newer migration", []string{"20270101000000_users.sql"}, "20270101000001_posts.sql"},
		{"other table with the same suffix", []string{"20260101000000_blog_posts.sql"}, "20260323161113_posts.sql"},
		{"unrelated files", []string{".gitkeep", "notes_posts.sql"}, "20260323161113_posts.sql"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range tt.existing {
				writeTestFile(t, filepath.Join(dir, name), "")
			}

			got, err := nextMigrationPath(dir, "posts", now)
			if err != nil {
				t.Fatal(err)
			}
			if want := filepath.Join(dir, tt.want); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestNextMigrationPathMissingDirectory(t *testing.T) {
	if _, err := nextMigrationPath(filepath.Join(t.TempDir(), "missing"), "posts", time.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestNextMigrationPathRejectsExistingTable(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "20260101000000_posts.sql"), "")

	if _, err := nextMigrationPath(dir, "posts", time.Now()); err == nil {
		t.Fatal("expected an error when the table already has a migration")
	}
}

func writeTestFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0666); err != nil {
		t.Fatal(err)
	}
}
