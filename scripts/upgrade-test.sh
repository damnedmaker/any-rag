#!/usr/bin/env bash
# Upgrade test (mise run test:upgrade), for changes that add or change a migration
# since the newest released tag HEAD contains: that release writes data, this
# tree reads it, then the release starts on the migrated database again, as a
# rollback after a failed upgrade would, and keeps serving reads and writes.
# A release that refuses newer data, on a database this tree moved to a newer
# migration version, is first checked to refuse, then started with
# database.unsafe_allow_newer_schema; else it starts without it.
# SQLite always runs; PostgreSQL too when ANY_RAG_TEST_POSTGRES_URL names an
# empty database. Embeddings come from a stub on loopback, so no model is
# downloaded. Needs git with the release tags, go, curl, jq and python3.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
repo=$PWD
port=${UPGRADE_PORT:-18191}
api=http://127.0.0.1:$port/api/v1
pg=${ANY_RAG_TEST_POSTGRES_URL:-}
die() { echo "upgrade test: $*" >&2; exit 1; }

# Tags on HEAD are left out: that is the release under test, not the previous one.
tags=$(git tag --list 'v*' --merged HEAD --no-contains HEAD --sort=-v:refname)
tag=$(grep -m1 -xE 'v[0-9]+\.[0-9]+\.[0-9]+' <<<"$tags") ||
  die "no release tag found; fetch the tags and the full history"

tmp=$(mktemp -d)
server=
stub=
stop() {
  [ -z "$server" ] || { kill "$server" 2>/dev/null || true; wait "$server" 2>/dev/null || true; }
  server=
}
cleanup() {
  local code=$?
  stop
  [ -z "$stub" ] || kill "$stub" 2>/dev/null || true
  [ "$code" = 0 ] || tail -n 40 "$tmp/serve.log" >&2 2>/dev/null || true
  rm -rf "$tmp"
}
trap cleanup EXIT

mkdir "$tmp/src"
git archive "$tag" | tar -x -C "$tmp/src"
same() { diff -rq "$tmp/src/internal/migrations/$1" "$repo/internal/migrations/$1" >/dev/null; }
if same sqlite && same postgres; then
  echo "upgrade test: skipped, no migration added or changed since $tag"
  exit 0
fi

go -C "$tmp/src" build -o "$tmp/old" ./cmd/any-rag
go build -o "$tmp/new" ./cmd/any-rag
refuses=
if grep -q unsafe_allow_newer_schema "$tmp/src/internal/config/config.go"; then refuses=1; fi

# Neither binary may pick up a config file or setting of the caller.
for v in $(compgen -e | grep '^ANY_RAG_' || true); do unset "$v"; done
export HOME=$tmp XDG_CONFIG_HOME=$tmp ANY_RAG_VIEWS__LISTEN=127.0.0.1:$((port + 2))
cd "$tmp"

# An OpenAI-compatible embeddings endpoint: hashed bag of words, 16 dimensions.
python3 -I -c '
import json, sys, zlib
from http.server import BaseHTTPRequestHandler, HTTPServer
def vector(text):
    v = [0.01] * 16
    for word in text.lower().split():
        v[zlib.crc32(word.encode()) % 16] += 1
    return v
class Stub(BaseHTTPRequestHandler):
    def do_POST(self):
        texts = json.loads(self.rfile.read(int(self.headers["Content-Length"])))["input"]
        body = json.dumps({"data": [{"index": i, "embedding": vector(t)} for i, t in enumerate(texts)]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *args):
        pass
HTTPServer(("127.0.0.1", int(sys.argv[1])), Stub).serve_forever()
' $((port + 1)) &
stub=$!

cat >config.yaml <<YAML
embedders:
  stub: {kind: openai, base_url: "http://127.0.0.1:$((port + 1))/v1", model: stub, dimensions: 16}
collections:
  - {name: docs, embedder: stub}
access:
  rules:
    - {collection: "*", path: "**", read: [users], write: [users]}
YAML
export ANY_RAG_CONFIG=$tmp/config.yaml

start() { # start <binary>
  "$1" serve --listen "127.0.0.1:$port" >"$tmp/serve.log" 2>&1 &
  server=$!
  curl -fs -o /dev/null --retry 60 --retry-delay 1 --retry-connrefused "http://127.0.0.1:$port/readyz"
  kill -0 "$server" || die "the server exited; is port $port taken?"
}
send() { # send <method> <path> <json>
  curl -fsS -o /dev/null -X "$1" "$api/$2" -H 'Content-Type: application/json' -d "$3" || die "$1 $2 failed"
}
ingest() { # ingest <path> <markdown>: upload and wait for its job
  local job status
  job=$(curl -fsS -X POST -H 'Content-Type: text/markdown' --data-binary "$2" \
    "$api/collections/docs/documents?path=$1" | jq -er '.job_ids[0]') || die "the upload of $1 failed"
  for _ in $(seq 1 60); do
    status=$(curl -fsS "$api/jobs/$job" | jq -r .status)
    [ "$status" != "done" ] || return 0
    case $status in failed | dead) break ;; esac
    sleep 1
  done
  die "the job of $1 did not finish: $status"
}
search() { # search <query>: the hits as collection/path, sorted
  curl -fsS -X POST "$api/search" -H 'Content-Type: application/json' \
    -d "{\"query\":\"$1\",\"collections\":[\"docs\"],\"limit\":5}" | jq -c 'map(.collection + "/" + .path) | unique'
}
read_all() { # read_all <file>: everything written, one JSON object
  local q
  for q in collections collections/docs/documents/guides/a.md collections/docs/documents/b.md \
    collections/docs/links/guides/a.md meta/meta/team meta/internal/ticket graph; do
    curl -fsS "$api/$q" | jq --arg q "$q" '{($q): .}'
  done | jq -s --argjson fox "$(search 'quick fox')" --argjson dog "$(search 'lazy dog')" \
    'add + {fox: $fox, dog: $dog}' >"$1"
  jq -e '.fox != [] and .dog != []' "$1" >/dev/null || die "a search found nothing"
}
# Every field the writer answered is still there with its value; a newer reader
# may add fields, an array may not gain or lose entries.
keeps() { # keeps <written.json> <read.json>
  jq -en --slurpfile a "$1" --slurpfile b "$2" '
    def keeps($a; $b):
      if ($a | type) == "object" then ($b | type) == "object" and all($a | keys[]; . as $k | keeps($a[$k]; $b[$k]))
      elif ($a | type) == "array" then ($b | type) == "array" and ($a | length) == ($b | length) and all(range($a | length); . as $i | keeps($a[$i]; $b[$i]))
      else $a == $b end;
    keeps($a[0]; $b[0])' >/dev/null || { diff <(jq -S . "$1") <(jq -S . "$2") >&2 || true; die "data changed: $3"; }
}

version() { # version <tree> <driver>: its newest migration
  local f
  f=$(printf '%s\n' "$1/internal/migrations/$2"/*.sql | tail -n 1)
  f=${f##*/}
  echo "$((10#${f%%_*}))"
}

upgrade() { # upgrade <driver> <url>
  export ANY_RAG_DATABASE__DRIVER=$1 ANY_RAG_DATABASE__URL=$2
  unset ANY_RAG_DATABASE__UNSAFE_ALLOW_NEWER_SCHEMA
  echo "== $1: $tag writes"
  start "$tmp/old"
  curl -fsS "$api/graph" | jq -e '.nodes == []' >/dev/null || die "the $1 database is not empty"
  ingest guides/a.md $'---\ntitle: Upgrade test\n---\n# Fox\n\nThe quick brown fox, written before the upgrade.\n'
  ingest b.md $'# Dog\n\nThe lazy dog sleeps.\n'
  send PATCH collections/docs/documents/guides/a.md '{"set":{"team":"ci"}}'
  send PATCH collections/docs/documents/b.md '{"set":{"ticket":"T-1"},"internal":true}'
  send POST links '{"from":{"collection":"docs","path":"guides/a.md"},"to":{"collection":"docs","path":"b.md"},"relation":"builds_on"}'
  read_all "$tmp/written.json"
  stop

  echo "== $1: this tree reads"
  start "$tmp/new"
  read_all "$tmp/upgraded.json"
  keeps "$tmp/written.json" "$tmp/upgraded.json" "this tree reads $tag data differently"
  stop

  echo "== $1: $tag starts on the migrated database"
  if [ -n "$refuses" ] && [ "$(version "$repo" "$1")" -gt "$(version "$tmp/src" "$1")" ]; then
    if "$tmp/old" collections list >"$tmp/serve.log" 2>&1; then die "$tag opened newer data without the flag"; fi
    grep -q 'newer than version' "$tmp/serve.log" || die "$tag failed for another reason than the newer schema"
    export ANY_RAG_DATABASE__UNSAFE_ALLOW_NEWER_SCHEMA=true
  fi
  start "$tmp/old"
  read_all "$tmp/rolled-back.json"
  keeps "$tmp/written.json" "$tmp/rolled-back.json" "$tag reads differently after the upgrade"
  ingest after-rollback.md $'# Heron\n\nA grey heron, written after the rollback.\n'
  send PATCH collections/docs/documents/guides/a.md '{"set":{"team":"rolled-back"}}'
  curl -fsS "$api/collections/docs/documents/guides/a.md" | jq -e '.meta.team == "rolled-back"' >/dev/null ||
    die "the metadata update after the rollback was lost"
  search 'grey heron' | jq -e 'index("docs/after-rollback.md")' >/dev/null || die "the document written after the rollback is not found"
  stop
  echo "upgrade test: ok on $1 from $tag"
}

upgrade sqlite "file:$tmp/upgrade.db"
if [ -n "$pg" ]; then upgrade postgres "$pg"; fi
