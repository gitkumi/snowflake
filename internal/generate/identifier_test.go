package generate

import "testing"

func TestParseFieldsValidatesNames(t *testing.T) {
	tests := []struct {
		name     string
		database string
		fields   []string
		wantErr  bool
	}{
		{"snake case", "postgres", []string{"display_name:string"}, false},
		{"go keyword", "postgres", []string{"type:string"}, false},
		{"reserved in postgres", "postgres", []string{"user:string"}, true},
		{"not reserved in mysql", "mysql", []string{"user:string"}, false},
		{"reserved in mysql", "mysql", []string{"key:string"}, true},
		{"not reserved in postgres", "postgres", []string{"key:string"}, false},
		{"reserved in sqlite", "sqlite3", []string{"order:int"}, true},
		{"managed column", "postgres", []string{"id:int"}, true},
		{"hyphen", "postgres", []string{"bad-name:string"}, true},
		{"upper case", "postgres", []string{"displayName:string"}, true},
		{"leading digit", "postgres", []string{"2fa:bool"}, true},
		{"duplicate", "postgres", []string{"title:string", "title:text"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseFields(tt.fields, tt.database)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseFields(%v) error = %v, wantErr %v", tt.fields, err, tt.wantErr)
			}
		})
	}
}

func TestGenerateRejectsInvalidNames(t *testing.T) {
	tests := []struct{ name, resource, plural string }{
		{"resource with space", "blog post", "posts"},
		{"resource with path", "../post", "posts"},
		{"plural with hyphen", "post", "blog-posts"},
		{"plural reserved", "order", "order"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projectDir := t.TempDir()
			setupProjectDir(t, projectDir, "postgres")

			err := Run(GenerateInput{Name: tt.resource, Plural: tt.plural, ProjectDir: projectDir, Quiet: true})
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestColumnGoName(t *testing.T) {
	for column, want := range map[string]string{
		"title":        "Title",
		"display_name": "DisplayName",
		"user_id":      "UserID",
		"url":          "Url",
	} {
		if got := columnGoName(column); got != want {
			t.Errorf("columnGoName(%q) = %q, want %q", column, got, want)
		}
	}
}
