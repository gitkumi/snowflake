-- A column of each type that sqlc.yaml names. The first row has a value in every
-- column and the second has none; samples_test.go.txt reads both.

-- +goose Up
CREATE TABLE samples (
	id bigserial PRIMARY KEY,
	a_text text, a_varchar varchar(10), a_char char(3), a_numeric numeric(10, 2),
	a_uuid uuid, a_bool boolean,
	an_int2 smallint, an_int4 integer, an_int8 bigint,
	a_float4 real, a_float8 double precision,
	a_date date, a_timestamp timestamp, a_timestamptz timestamptz
);
INSERT INTO samples (a_text, a_varchar, a_char, a_numeric, a_uuid, a_bool, an_int2, an_int4, an_int8, a_float4, a_float8, a_date, a_timestamp, a_timestamptz)
VALUES ('text', 'varchar', 'abc', 1.50, '0190a5a0-0000-7000-8000-000000000000', true, 2, 4, 8, 1.5, 2.5, '2026-01-02', '2026-01-02 03:04:05', '2026-01-02 03:04:05Z');
INSERT INTO samples DEFAULT VALUES;

-- +goose Down
DROP TABLE samples;
