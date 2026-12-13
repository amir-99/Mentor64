-- +goose Up
SET LOCAL lock_timeout='5s';
CREATE TABLE exercise_keys (
    owner bigint NOT NULL,
    course integer NOT NULL,
    concept text NOT NULL,
    solution jsonb NOT NULL,
    PRIMARY KEY(owner,course,concept),
    FOREIGN KEY(owner,course) REFERENCES courses ON DELETE CASCADE
);
CREATE TABLE exercise_events (
    owner bigint NOT NULL,
    course integer NOT NULL,
    concept text NOT NULL,
    revision integer NOT NULL CHECK(revision>0),
    display jsonb NOT NULL,
    action text NOT NULL CHECK(action IN ('start','hint','answer')),
    started_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(owner,course,concept,revision),
    FOREIGN KEY(owner,course,concept) REFERENCES exercise_keys ON DELETE CASCADE
);
