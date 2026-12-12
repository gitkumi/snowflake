-- A column of each type that sqlc.yaml names. The first row has a value in every
-- column and the second has none; samples_test.go.txt reads both.

-- +goose Up
CREATE TABLE samples (
	id bigint AUTO_INCREMENT PRIMARY KEY,
	a_char char(3), a_varchar varchar(10), a_text text, a_mediumtext mediumtext, a_longtext longtext,
	a_decimal decimal(10, 2), a_bool tinyint(1),
	a_smallint smallint, an_int int, a_bigint bigint,
	a_float float, a_double double,
	a_date date, a_datetime datetime, a_timestamp timestamp NULL
);
INSERT INTO samples (a_char, a_varchar, a_text, a_mediumtext, a_longtext, a_decimal, a_bool, a_smallint, an_int, a_bigint, a_float, a_double, a_date, a_datetime, a_timestamp)
VALUES ('abc', 'varchar', 'text', 'medium', 'long', 1.50, 1, 2, 4, 8, 1.5, 2.5, '2026-01-02', '2026-01-02 03:04:05', '2026-01-02 03:04:05');
INSERT INTO samples () VALUES ();

-- +goose Down
DROP TABLE samples;
