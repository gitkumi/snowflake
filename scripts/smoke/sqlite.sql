-- A column of each type that sqlc.yaml names. The first row has a value in every
-- column and the second has none; samples_test.go.txt reads both.

-- +goose Up
CREATE TABLE samples (
	id INTEGER PRIMARY KEY,
	a_text TEXT, a_varchar VARCHAR, a_bool BOOLEAN,
	an_integer INTEGER, a_bigint BIGINT, a_real REAL,
	a_date DATE, a_datetime DATETIME, a_timestamp TIMESTAMP
);
INSERT INTO samples (a_text, a_varchar, a_bool, an_integer, a_bigint, a_real, a_date, a_datetime, a_timestamp)
VALUES ('text', 'varchar', true, 4, 8, 2.5, '2026-01-02', '2026-01-02 03:04:05', '2026-01-02 03:04:05');
INSERT INTO samples DEFAULT VALUES;

-- +goose Down
DROP TABLE samples;
