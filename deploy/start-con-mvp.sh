#!/bin/sh
set -eu

REPO_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
MAC_GUARD="${MAC_GUARD:-$HOME/grok-handover/tools/mac_guard.sh}"
ENV_FILE="${ENV_FILE:-$REPO_DIR/.env}"
CRED_FILE="${AUTH_USER_FILE:-$HOME/grok-handover/deploy/con-deliverable/operator.credentials}"
OVERRIDE_FILE="${COMPOSE_OVERRIDE_FILE:-$HOME/grok-handover/deploy/con-deliverable/compose.con-mvp.local.yml}"

if [ -x "$MAC_GUARD" ]; then
  "$MAC_GUARD"
fi

if [ ! -f "$ENV_FILE" ]; then
  mkdir -p "$(dirname -- "$CRED_FILE")"
  if [ ! -f "$CRED_FILE" ]; then
    OP_PASS="$(openssl rand -hex 18)"
    cat > "$CRED_FILE" <<EOF
{"username":"operator","password":"$OP_PASS","tenantId":"tr-evpnc-emsp-01"}
EOF
    chmod 600 "$CRED_FILE"
  else
    OP_PASS="$(sed -n 's/.*"password":"\([^"]*\)".*/\1/p' "$CRED_FILE")"
  fi
  OP_SALT="$(openssl rand -hex 16)"
  OP_DERIVED="$(openssl kdf -keylen 32 -kdfopt digest:SHA256 -kdfopt "pass:$OP_PASS" -kdfopt "hexsalt:$OP_SALT" -kdfopt iter:120000 PBKDF2 | tr -d ':' | tr '[:upper:]' '[:lower:]')"
  OP_HASH="pbkdf2:120000:$OP_SALT:$OP_DERIVED"
  PG_PASS="$(openssl rand -hex 18)"
  cp "$REPO_DIR/.env.example" "$ENV_FILE"
  sed -i.bak \
    -e "s|^OPERATOR_PASSWORD_HASH=.*|OPERATOR_PASSWORD_HASH=$OP_HASH|" \
    -e "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=$PG_PASS|" \
    -e "s|^DATABASE_PASSWORD=.*|DATABASE_PASSWORD=$PG_PASS|" \
    "$ENV_FILE"
  rm -f "$ENV_FILE.bak"
  chmod 600 "$ENV_FILE"
fi

cd "$REPO_DIR"
if [ -f "$OVERRIDE_FILE" ]; then
  docker compose -p con-mvp -f compose.con-mvp.yml -f "$OVERRIDE_FILE" --env-file "$ENV_FILE" up -d --build --wait
  docker compose -p con-mvp -f compose.con-mvp.yml -f "$OVERRIDE_FILE" ps
else
  docker compose -p con-mvp -f compose.con-mvp.yml --env-file "$ENV_FILE" up -d --build --wait
  docker compose -p con-mvp -f compose.con-mvp.yml ps
fi
