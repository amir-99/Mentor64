-- +goose Up
SET LOCAL lock_timeout = '5s';

CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username text UNIQUE NOT NULL CHECK (username ~ '^[a-z0-9_]{3,32}$'),
    password_hash bytea NOT NULL,
    salt bytea NOT NULL,
    role text NOT NULL DEFAULT 'learner' CHECK (role IN ('learner', 'admin'))
);
CREATE TABLE sessions (
    digest bytea PRIMARY KEY,
    owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX ON sessions (owner);
CREATE INDEX ON sessions (expires_at);
CREATE TABLE learner_settings (
    owner bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
    goal text NOT NULL DEFAULT '' CHECK (length(goal) <= 300),
    experience text NOT NULL DEFAULT 'beginner' CHECK (experience IN ('beginner','intermediate','advanced')),
    minutes integer NOT NULL DEFAULT 15 CHECK (minutes BETWEEN 1 AND 1440),
    language text NOT NULL DEFAULT 'English',
    timezone text NOT NULL DEFAULT 'UTC',
    revision integer NOT NULL DEFAULT 0
);
CREATE TABLE consent (
    owner bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
    ai_sharing boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE games (
    id text PRIMARY KEY,
    owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    start_fen text NOT NULL,
    revision integer NOT NULL DEFAULT 0 CHECK (revision >= 0),
    result text NOT NULL DEFAULT '*' CHECK (result IN ('*','1-0','0-1','1/2-1/2')),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON games (owner, updated_at DESC, id);
-- One row per accepted transition, including claims and resignations.
CREATE TABLE positions (
    game_id text NOT NULL REFERENCES games ON DELETE CASCADE,
    revision integer NOT NULL CHECK (revision >= 0),
    fen text NOT NULL,
    action text NOT NULL CHECK (action IN ('start','move','claim','resign')),
    PRIMARY KEY (game_id, revision)
);
CREATE TABLE game_plies (
    game_id text NOT NULL,
    revision integer NOT NULL CHECK (revision > 0),
    uci text NOT NULL,
    san text NOT NULL,
    PRIMARY KEY (game_id, revision),
    FOREIGN KEY (game_id,revision) REFERENCES positions ON DELETE CASCADE
);
CREATE TABLE commands (
    owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    command_id text NOT NULL,
    payload_hash bytea NOT NULL,
    game_id text REFERENCES games ON DELETE CASCADE,
    revision integer NOT NULL,
    PRIMARY KEY (owner,command_id)
);
CREATE TABLE audit_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner bigint REFERENCES users ON DELETE SET NULL,
    action text NOT NULL,
    job_id bigint UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON audit_events (owner, created_at);
