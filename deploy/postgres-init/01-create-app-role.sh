#!/bin/sh
set -eu

if [ -z "${DATABASE_USER:-}" ] || [ -z "${DATABASE_PASSWORD:-}" ]; then
  echo "DATABASE_USER and DATABASE_PASSWORD must be set" >&2
  exit 1
fi

if [ "$DATABASE_USER" = "$POSTGRES_USER" ]; then
  exit 0
fi

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
  -v app_user="$DATABASE_USER" \
  -v app_pass="$DATABASE_PASSWORD" <<'EOSQL'
SELECT format('CREATE ROLE %I LOGIN PASSWORD %L NOSUPERUSER NOCREATEDB NOCREATEROLE', :'app_user', :'app_pass')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'app_user')
\gexec
SELECT format('ALTER ROLE %I WITH PASSWORD %L', :'app_user', :'app_pass')
\gexec
SELECT format('GRANT CONNECT, CREATE ON DATABASE %I TO %I', current_database(), :'app_user')
\gexec
SELECT format('GRANT ALL ON SCHEMA public TO %I', :'app_user')
\gexec
EOSQL
