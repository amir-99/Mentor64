-- +goose Up
SET LOCAL lock_timeout='5s';
CREATE TABLE review_memory (
    owner bigint NOT NULL,
    game_id text NOT NULL,
    ply integer NOT NULL,
    kind text NOT NULL CHECK(kind IN ('observation','summary')),
    topic text NOT NULL CHECK(topic IN ('','checks','captures','threats','development','king safety')),
    note text NOT NULL CHECK(length(note)<=280),
    revision integer NOT NULL CHECK(revision>0),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(owner,game_id,ply,kind),
    FOREIGN KEY(owner,game_id) REFERENCES games(owner,id) ON DELETE CASCADE,
    FOREIGN KEY(game_id,ply) REFERENCES analysis_decisions ON DELETE CASCADE
);
