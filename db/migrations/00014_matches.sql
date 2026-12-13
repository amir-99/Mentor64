-- +goose Up
SET LOCAL lock_timeout='5s';
CREATE TABLE matches (
    owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    id text NOT NULL,
    branch text,
    mode text NOT NULL CHECK(mode IN ('guided','exam')),
    color text NOT NULL CHECK(color IN ('w','b')),
    seconds integer NOT NULL CHECK(seconds IN (60,180,300,600)),
    difficulty text NOT NULL CHECK(difficulty IN ('easy','medium','hard')),
    start_fen text NOT NULL,
    finished boolean NOT NULL DEFAULT false,
    PRIMARY KEY(owner,id),
    FOREIGN KEY(owner,branch) REFERENCES variations ON DELETE CASCADE
);
CREATE UNIQUE INDEX one_active_match ON matches(owner) WHERE NOT finished;
CREATE TABLE match_events (
    owner bigint NOT NULL,
    match_id text NOT NULL,
    revision integer NOT NULL CHECK(revision>=0),
    snapshot jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY(owner,match_id,revision),
    FOREIGN KEY(owner,match_id) REFERENCES matches ON DELETE CASCADE
);
