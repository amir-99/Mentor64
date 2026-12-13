-- +goose Up
SET LOCAL lock_timeout = '5s';
CREATE UNIQUE INDEX imported_games_external_id
    ON imported_games (owner, (metadata->>'externalId'))
    WHERE metadata->>'externalId' IS NOT NULL;
