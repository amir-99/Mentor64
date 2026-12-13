-- +goose Up
SET LOCAL lock_timeout='5s';
CREATE TABLE teaching_messages (
    id text PRIMARY KEY,
    owner bigint NOT NULL,
    game_id text NOT NULL,
    revision integer NOT NULL CHECK (revision>0),
    ply integer NOT NULL,
    evidence_id text NOT NULL,
    objective text NOT NULL CHECK(objective IN ('question','compare','explain')),
    state text NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','complete','incomplete')),
    body text NOT NULL DEFAULT '',
    display jsonb,
    source text NOT NULL DEFAULT 'saved',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(owner,game_id,revision),
    FOREIGN KEY(owner,game_id) REFERENCES games(owner,id) ON DELETE CASCADE,
    FOREIGN KEY(game_id,ply) REFERENCES analysis_decisions ON DELETE CASCADE
);
