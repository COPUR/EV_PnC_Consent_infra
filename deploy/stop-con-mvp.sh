#!/bin/sh
set -eu

REPO_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
OVERRIDE_FILE="${COMPOSE_OVERRIDE_FILE:-$REPO_DIR/compose.con-mvp.local.yml}"

EXTRA_FILES=""
if [ -f "$OVERRIDE_FILE" ]; then
  EXTRA_FILES="$OVERRIDE_FILE"
fi

while [ "$#" -gt 0 ]; do
  case "$1" in
    -f|--file)
      if [ "$#" -lt 2 ]; then
        echo "missing path after $1" >&2
        exit 2
      fi
      if [ "$2" != "$EXTRA_FILES" ]; then
        EXTRA_FILES="${EXTRA_FILES:+$EXTRA_FILES
}$2"
      fi
      shift 2
      ;;
    -f=*|--file=*)
      val="${1#*=}"
      if [ "$val" != "$EXTRA_FILES" ]; then
        EXTRA_FILES="${EXTRA_FILES:+$EXTRA_FILES
}$val"
      fi
      shift
      ;;
    *)
      echo "usage: $0 [-f <override-compose-file>]..." >&2
      exit 2
      ;;
  esac
done

cd "$REPO_DIR"
set -- -p con-mvp -f compose.con-mvp.yml
if [ -n "$EXTRA_FILES" ]; then
  OLD_IFS="$IFS"
  IFS='
'
  for f in $EXTRA_FILES; do
    set -- "$@" -f "$f"
  done
  IFS="$OLD_IFS"
fi

docker compose "$@" stop
