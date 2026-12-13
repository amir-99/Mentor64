#!/bin/sh
# Sourced once by the PostgreSQL entrypoint on an empty volume.
(
set -eu
MIGRATION_SECRET=$(cat /run/secrets/migration_password)
RUNTIME_SECRET=$(cat /run/secrets/runtime_password)
test -n "$MIGRATION_SECRET" && test -n "$RUNTIME_SECRET" && test "$MIGRATION_SECRET" != "$RUNTIME_SECRET" || exit 1
export MIGRATION_SECRET RUNTIME_SECRET
psql -X --set=ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<'SQL'
BEGIN;
\getenv migrator MIGRATION_SECRET
\getenv runtime RUNTIME_SECRET
CREATE ROLE mentor_migration LOGIN PASSWORD :'migrator';
CREATE ROLE mentor_runtime LOGIN PASSWORD :'runtime';
REVOKE ALL ON DATABASE chess_instructor FROM PUBLIC;
GRANT CONNECT ON DATABASE chess_instructor TO mentor_migration, mentor_runtime;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT CREATE, USAGE ON SCHEMA public TO mentor_migration;
GRANT USAGE ON SCHEMA public TO mentor_runtime;
ALTER DEFAULT PRIVILEGES FOR ROLE mentor_migration IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO mentor_runtime;
ALTER DEFAULT PRIVILEGES FOR ROLE mentor_migration IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO mentor_runtime;
COMMIT;
SQL
)
