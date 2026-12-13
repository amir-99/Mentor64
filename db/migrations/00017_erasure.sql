-- +goose Up
SET LOCAL lock_timeout='5s';
-- Random keys avoid applying a later deletion to a reused identity after restore.
ALTER TABLE users ADD COLUMN recovery_id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid();
CREATE TABLE erasures (
    recovery_id uuid PRIMARY KEY,
    erased_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX ON erasures(erased_at);
-- +goose StatementBegin
CREATE FUNCTION erase_owner() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO erasures(recovery_id) VALUES (OLD.recovery_id) ON CONFLICT DO NOTHING;
    -- Retain deployment charges without retaining the request or game identifier.
    UPDATE provider_usage SET decision_id='',request_id=gen_random_uuid()::text,
        state=CASE WHEN state='reserved' THEN 'uncertain' ELSE state END WHERE owner=OLD.id;
    DELETE FROM river_job WHERE args->>'owner'=OLD.id::text;
    UPDATE audit_events SET job_id=NULL WHERE owner=OLD.id;
    RETURN OLD;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER erase_owner BEFORE DELETE ON users FOR EACH ROW EXECUTE FUNCTION erase_owner();
