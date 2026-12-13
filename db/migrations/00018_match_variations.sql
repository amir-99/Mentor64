-- +goose Up
SET LOCAL lock_timeout='5s';
ALTER TABLE variations
    ADD COLUMN source_match text,
    ADD FOREIGN KEY (owner,source_match) REFERENCES match_reports(owner,match_id) ON DELETE CASCADE,
    DROP CONSTRAINT variations_check,
    ADD CONSTRAINT variations_one_source CHECK(num_nonnulls(source_game,source_course,source_match)=1);
