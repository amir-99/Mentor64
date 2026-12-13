-- +goose Up
SET LOCAL lock_timeout='5s';
CREATE TABLE scheduled_reviews (
    owner bigint NOT NULL,
    course integer NOT NULL,
    concept text NOT NULL,
    attempt integer NOT NULL,
    policy text NOT NULL,
    timezone text NOT NULL,
    due_at timestamptz NOT NULL,
    activated_at timestamptz,
    PRIMARY KEY(owner,course,concept,attempt),
    FOREIGN KEY(owner,course,concept,attempt) REFERENCES exercise_events ON DELETE CASCADE
);
CREATE INDEX ON scheduled_reviews(owner,concept,course DESC,attempt DESC);
