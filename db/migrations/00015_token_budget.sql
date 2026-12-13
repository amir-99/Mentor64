-- +goose Up
SET LOCAL lock_timeout='5s';
ALTER TABLE provider_usage ADD COLUMN token_budget bigint NOT NULL DEFAULT 0 CHECK(token_budget>=0),
    ADD COLUMN provider text NOT NULL DEFAULT 'unspecified',
    ADD COLUMN decision_id text NOT NULL DEFAULT '';
