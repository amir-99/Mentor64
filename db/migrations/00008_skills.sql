-- +goose Up
SET LOCAL lock_timeout='5s';
CREATE TABLE learning_events (
    owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    source_id text NOT NULL,
    concept text NOT NULL,
    control text NOT NULL,
    mode text NOT NULL CHECK(mode IN ('diagnostic','assisted','practice','independent')),
    success boolean NOT NULL,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(owner,source_id)
);
