-- +goose Up
SET LOCAL lock_timeout='5s';
ALTER TABLE users ADD COLUMN independent boolean NOT NULL DEFAULT false;
CREATE TABLE provider_usage (
    request_id text PRIMARY KEY,
    owner bigint REFERENCES users ON DELETE SET NULL,
    caller text NOT NULL CHECK (caller IN ('api','worker')),
    model text NOT NULL,
    prompt text NOT NULL,
    state text NOT NULL DEFAULT 'reserved' CHECK (state IN ('reserved','uncertain','settled')),
    input_tokens integer NOT NULL DEFAULT 0 CHECK(input_tokens>=0),
    output_tokens integer NOT NULL DEFAULT 0 CHECK(output_tokens>=0),
    micros bigint NOT NULL CHECK(micros>=0),
    created_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz
);
CREATE INDEX ON provider_usage(owner);
