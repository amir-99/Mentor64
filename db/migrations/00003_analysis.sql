-- +goose Up
SET LOCAL lock_timeout = '5s';
CREATE TABLE analysis_runs (
    game_id text PRIMARY KEY REFERENCES imported_games ON DELETE CASCADE,
    owner bigint NOT NULL,
    revision integer NOT NULL CHECK (revision>0),
    profile text NOT NULL,
    done integer NOT NULL DEFAULT 0 CHECK (done BETWEEN 0 AND revision),
    sequence integer NOT NULL DEFAULT 1,
    state text NOT NULL DEFAULT 'queued' CHECK (state IN ('queued','running','complete','failed','cancelled')),
    CHECK ((state='complete')=(done=revision)),
    FOREIGN KEY(owner,game_id) REFERENCES games(owner,id) ON DELETE CASCADE
);
CREATE INDEX ON analysis_runs(owner,state);
CREATE TABLE analysis_decisions (
    game_id text NOT NULL REFERENCES analysis_runs ON DELETE CASCADE,
    ply integer NOT NULL CHECK (ply>0),
    evidence jsonb NOT NULL,
    PRIMARY KEY (game_id,ply),
    FOREIGN KEY (game_id,ply) REFERENCES game_plies ON DELETE CASCADE
);
INSERT INTO analysis_runs(game_id,owner,revision,profile)
SELECT i.game_id,i.owner,g.revision,'sf19-v1' FROM imported_games i JOIN games g ON g.id=i.game_id AND g.owner=i.owner;
