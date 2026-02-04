#!/usr/bin/env bash
# Download each URL from docs/urls.txt into docs/ as markdown files.
# Env overrides: URLS_FILE, OUT_DIR, DOCS_FETCH_CONCURRENCY
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
URLS_FILE="${URLS_FILE:-$ROOT_DIR/docs/urls.txt}"
OUT_DIR="${OUT_DIR:-$ROOT_DIR/docs}"
CONCURRENCY="${DOCS_FETCH_CONCURRENCY:-${TOC_FETCH_CONCURRENCY:-10}}"

fetch_one() {
  local url="$1" outfile="$2"
  local tmpfile out rc http_status

  tmpfile=$(mktemp "${OUT_DIR}/.tmp.XXXXXX") || return 10

  set +e
  out=$(curl -sS -L -D - -o "$tmpfile" -w 'HTTPSTATUS:%{http_code}' "$url" 2>&1)
  rc=$?
  set -e

  if [[ $rc -ne 0 ]]; then
    echo "ERROR: curl failed for $url (exit $rc)" >&2
    rm -f "$tmpfile"
    return 3
  fi

  http_status=$(printf '%s' "$out" | tr -d '\r' | sed -n 's/.*HTTPSTATUS:\([0-9]\{3\}\).*/\1/p')

  if [[ -z "$http_status" ]]; then
    echo "ERROR: empty HTTP status for $url" >&2
    rm -f "$tmpfile"
    return 4
  fi

  if ! [[ "$http_status" =~ ^2 ]]; then
    echo "ERROR: HTTP $http_status for $url" >&2
    rm -f "$tmpfile"
    return 5
  fi

  mv "$tmpfile" "$outfile"
}

cleanup_jobs() { for pid in $(jobs -p); do kill "$pid" 2>/dev/null || true; done; }
trap cleanup_jobs EXIT

if [[ ! -f "$URLS_FILE" ]]; then
  echo "ERROR: urls file not found: $URLS_FILE" >&2
  echo "Run: python3 tools/build_urls.py" >&2
  exit 2
fi

mkdir -p "$OUT_DIR"

if ! [[ "$CONCURRENCY" =~ ^[0-9]+$ && "$CONCURRENCY" -ge 1 ]]; then
  CONCURRENCY=10
fi

echo "Concurrency: $CONCURRENCY"

while IFS= read -r url || [[ -n "$url" ]]; do
  url="${url%%#*}"
  url="${url// /}"
  [[ -z "$url" ]] && continue

  name=$(basename "$url")
  outfile="$OUT_DIR/$name"

  echo "Fetching: $url -> $outfile"

  while (( $(jobs -p | wc -l) >= CONCURRENCY )); do
    if ! wait -n; then
      echo "ERROR: worker failed" >&2
      for pid in $(jobs -p); do kill "$pid" 2>/dev/null || true; done
      wait
      exit 1
    fi
  done

  ( fetch_one "$url" "$outfile" || exit 1 ) &

done < "$URLS_FILE"

while (( $(jobs -p | wc -l) > 0 )); do
  if ! wait -n; then
    echo "ERROR: worker failed" >&2
    for pid in $(jobs -p); do kill "$pid" 2>/dev/null || true; done
    wait
    exit 1
  fi
done

echo "Done. Files in $OUT_DIR"
