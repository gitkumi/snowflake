package generate

import (
	"fmt"
	"strings"
	"unicode"
)

type Resource struct {
	Name       string
	NameTitle  string
	PluralName string

	ModuleName string
	Database   string
	Fields     []Field
}

type Field struct {
	Name      string
	NameTitle string
	Type      string
	SQLType   string
	// GoType is the type sqlc generates for the column, without the pointer it
	// adds when the column is nullable.
	GoType string
	// Required marks the column NOT NULL.
	Required bool
}

func NewResource(name string, plural string, fields []Field, cfg *ProjectConfig) *Resource {
	return &Resource{
		Name:       strings.ReplaceAll(strings.ToLower(name), "-", "_"),
		NameTitle:  toTitle(name),
		PluralName: strings.ToLower(plural),
		ModuleName: cfg.Module,
		Database:   cfg.Database,
		Fields:     fields,
	}
}

func ParseFields(rawFields []string, database string) ([]Field, error) {
	fields := make([]Field, 0, len(rawFields))
	seen := make(map[string]struct{}, len(rawFields))
	for i, raw := range rawFields {
		parts := strings.SplitN(raw, ":", 2)
		if len(parts) != 2 || parts[1] == "" {
			return nil, fmt.Errorf("invalid field %q, expected name:type format (e.g. title:string)\nValid types: string, text, int, bigint, bool, float, timestamp", raw)
		}

		name := parts[0]
		if name == "" {
			return nil, fmt.Errorf("empty field name in %q", raw)
		}
		if err := validateFieldName(name, database); err != nil {
			return nil, err
		}
		if _, ok := seen[name]; ok {
			return nil, fmt.Errorf("duplicate field name %q", name)
		}
		seen[name] = struct{}{}

		typeName := parts[1]

		mapping, ok := typeMapping[typeName]
		if !ok {
			return nil, fmt.Errorf("unknown field type %q in %q\nValid types: string, text, int, bigint, bool, float, timestamp", typeName, raw)
		}

		sqlType, ok := mapping.SQLTypes[database]
		if !ok {
			return nil, fmt.Errorf("unsupported database %q", database)
		}

		// The first field is the only NOT NULL one.
		required := i == 0

		fields = append(fields, Field{
			Name:      name,
			NameTitle: columnGoName(name),
			Type:      typeName,
			SQLType:   sqlType,
			GoType:    mapping.goType(database, required),
			Required:  required,
		})
	}
	return fields, nil
}

// HasTimestamp reports whether any field maps to time.Time.
func (r *Resource) HasTimestamp() bool {
	for _, f := range r.Fields {
		if f.GoType == "time.Time" {
			return true
		}
	}
	return false
}

// columnGoName returns the struct field name sqlc generates for a column. sqlc
// upper-cases "id" and title-cases every other part.
func columnGoName(column string) string {
	parts := strings.Split(column, "_")
	for i, part := range parts {
		if part == "id" {
			parts[i] = "ID"
		} else {
			parts[i] = toTitle(part)
		}
	}
	return strings.Join(parts, "")
}

func toTitle(s string) string {
	if s == "" {
		return s
	}

	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-'
	})
	if len(parts) == 0 {
		return s
	}

	var builder strings.Builder
	for _, part := range parts {
		runes := []rune(part)
		if len(runes) == 0 {
			continue
		}
		runes[0] = unicode.ToUpper(runes[0])
		builder.WriteString(string(runes))
	}

	return builder.String()
}
