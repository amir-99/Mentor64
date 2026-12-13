-- +goose Up
SET LOCAL lock_timeout='5s';
CREATE TABLE courses (
    owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    revision integer NOT NULL CHECK(revision>0),
    plan jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(owner,revision)
);
