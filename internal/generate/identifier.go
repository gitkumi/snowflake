package generate

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	resourceNamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*([_-][A-Za-z0-9]+)*$`)
	sqlNamePattern      = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)
)

// managedColumns are added to every table by the migration templates.
var managedColumns = wordSet("id created_at updated_at")

// reservedWords lists, per database, the words that cannot be used as a table
// or column name without quoting. The generated SQL does not quote identifiers.
//
// MariaDB projects are detected as "mysql" because they share a sqlc engine, so
// that list covers both.
var reservedWords = map[string]map[string]struct{}{
	"postgres": wordSet(`
		all analyse analyze and any array as asc asymmetric authorization binary
		both case cast check collate collation column concurrently constraint
		create cross current_catalog current_date current_role current_schema
		current_time current_timestamp current_user default deferrable desc
		distinct do else end except false fetch for foreign freeze from full
		grant group having ilike in initially inner intersect into is isnull
		join lateral leading left like limit localtime localtimestamp natural
		not notnull null offset on only or order outer overlaps placing primary
		references returning right select session_user similar some symmetric
		system_user table tablesample then to trailing true union unique user
		using variadic verbose when where window with`),
	"mysql": wordSet(`
		accessible add all alter analyze and array as asc asensitive before
		between bigint binary blob both by call cascade case change char
		character check collate column condition constraint continue convert
		create cross cube cume_dist current_date current_role current_time
		current_timestamp current_user cursor database databases day_hour
		day_microsecond day_minute day_second dec decimal declare default
		delayed delete dense_rank desc describe deterministic distinct
		distinctrow div double drop dual each else elseif empty enclosed
		escaped except exists exit explain false fetch first_value float float4
		float8 for force foreign from fulltext function generated get grant
		group grouping groups having high_priority hour_microsecond hour_minute
		hour_second if ignore ilike in index infile inner inout insensitive
		insert int int1 int2 int3 int4 int8 integer intersect interval into
		io_after_gtids io_before_gtids is iterate join json_table key keys kill
		lag last_value lateral lead leading leave left like limit linear lines
		load localtime localtimestamp lock long longblob longtext loop
		low_priority match maxvalue mediumblob mediumint mediumtext middleint
		minute_microsecond minute_second mod modifies natural
		no_write_to_binlog not nth_value ntile null numeric of offset on
		optimize optimizer_costs option optionally or order out outer outfile
		over partition percent_rank precision primary procedure purge range
		rank read read_write reads real recursive references regexp release
		rename repeat replace require resignal restrict return returning revoke
		right rlike row row_number rows schema schemas second_microsecond
		select sensitive separator set show signal smallint spatial specific
		sql sql_big_result sql_calc_found_rows sql_small_result sqlexception
		sqlstate sqlwarning ssl starting stored straight_join system table
		tablesample terminated then tinyblob tinyint tinytext to trailing
		trigger true undo union unique unlock unsigned update usage use using
		utc_date utc_time utc_timestamp values varbinary varchar varcharacter
		varying virtual when where while window with write xor year_month
		zerofill`),
	"sqlite3": wordSet(`
		add all alter and as autoincrement between case check collate commit
		constraint create default deferrable delete distinct do drop else escape
		except exists foreign from group having if in index insert intersect
		into is isnull join limit not nothing notnull null on or order primary
		references returning select set table then to transaction union unique
		update using values when where`),
}

func wordSet(words string) map[string]struct{} {
	set := make(map[string]struct{})
	for _, word := range strings.Fields(words) {
		set[word] = struct{}{}
	}
	return set
}

func validateResourceName(name string) error {
	if !resourceNamePattern.MatchString(name) {
		return fmt.Errorf("invalid resource name %q, expected a name such as Post or blog_post", name)
	}
	return nil
}

func validateTableName(name string, database string) error {
	return validateSQLName("table", name, database)
}

func validateFieldName(name string, database string) error {
	if _, ok := managedColumns[name]; ok {
		return fmt.Errorf("field name %q is already added to every table", name)
	}
	return validateSQLName("field", name, database)
}

func validateSQLName(kind string, name string, database string) error {
	if !sqlNamePattern.MatchString(name) {
		return fmt.Errorf("invalid %s name %q, expected snake_case (e.g. display_name)", kind, name)
	}
	if _, ok := reservedWords[database][name]; ok {
		return fmt.Errorf("%s name %q is a reserved word in %s", kind, name, database)
	}
	return nil
}
