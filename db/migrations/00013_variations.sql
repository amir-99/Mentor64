-- +goose Up
SET LOCAL lock_timeout='5s';
CREATE TABLE variations (
    owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    id text NOT NULL,
    parent text,
    root text NOT NULL,
    source_game text,
    source_course integer,
    position jsonb NOT NULL,
    PRIMARY KEY(owner,id),
    FOREIGN KEY(owner,parent) REFERENCES variations ON DELETE CASCADE,
    FOREIGN KEY(owner,source_game) REFERENCES games(owner,id) ON DELETE CASCADE,
    FOREIGN KEY(owner,source_course) REFERENCES courses ON DELETE CASCADE,
    CHECK(num_nonnulls(source_game,source_course)=1)
);
CREATE INDEX ON variations(owner,parent);
