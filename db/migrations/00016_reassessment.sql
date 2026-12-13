-- +goose Up
SET LOCAL lock_timeout='5s';
CREATE TABLE match_reports (
    owner bigint NOT NULL,
    match_id text NOT NULL,
    summary jsonb NOT NULL,
    PRIMARY KEY(owner,match_id),
    FOREIGN KEY(owner,match_id) REFERENCES matches ON DELETE CASCADE
);
CREATE TABLE assessment_positions (
    owner bigint NOT NULL,
    identity text NOT NULL,
    match_id text NOT NULL,
    ply integer NOT NULL,
    PRIMARY KEY(owner,identity),
    FOREIGN KEY(owner,match_id) REFERENCES matches ON DELETE CASCADE
);
