-- +goose Up
SET LOCAL lock_timeout='5s';
CREATE TABLE lesson_events (
    owner bigint NOT NULL,
    course integer NOT NULL,
    revision integer NOT NULL CHECK(revision>0),
    cursor_state jsonb NOT NULL,
    completed text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(owner,course,revision),
    FOREIGN KEY(owner,course) REFERENCES courses ON DELETE CASCADE
);
CREATE UNIQUE INDEX one_lesson_completion ON lesson_events(owner,course,completed) WHERE completed<>'';
