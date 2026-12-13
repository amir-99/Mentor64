-- +goose Up
SET LOCAL lock_timeout = '5s';
ALTER TABLE games ADD UNIQUE (owner,id);
CREATE TABLE imported_games (
    game_id text PRIMARY KEY,
    owner bigint NOT NULL,
    source text NOT NULL CHECK (source='pgn'),
    rights boolean NOT NULL CHECK (rights),
    digest bytea NOT NULL,
    color text NOT NULL CHECK (color IN ('w','b')),
    original text NOT NULL,
    metadata jsonb NOT NULL,
    imported_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(owner,source,digest),
    FOREIGN KEY(owner,game_id) REFERENCES games(owner,id) ON DELETE CASCADE
);
CREATE TABLE import_records (
    owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    command_id text NOT NULL,
    ordinal integer NOT NULL CHECK (ordinal BETWEEN 1 AND 50),
    status text NOT NULL CHECK (status IN ('accepted','duplicate','malformed','unfinished','restricted','variant','unknown_player')),
    game_id text,
    PRIMARY KEY(owner,command_id,ordinal),
    FOREIGN KEY(owner,game_id) REFERENCES games(owner,id) ON DELETE CASCADE
);
