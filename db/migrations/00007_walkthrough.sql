-- +goose Up
SET LOCAL lock_timeout='5s';
ALTER TABLE teaching_messages DROP CONSTRAINT teaching_messages_objective_check,
 ADD CONSTRAINT teaching_messages_objective_check CHECK(objective IN ('question','compare','explain','predict','hint','reveal','verify')),
 ADD COLUMN prediction text NOT NULL DEFAULT '';
