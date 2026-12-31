#!/usr/bin/env bash
# Project hygiene gate (AC22, AC23, AC25): no URL host outside example
# domains, loopback and a short list of public sites; no module of the
# owner besides any-rag itself; project files, mise tasks and a released
# CHANGELOG heading exist; every action is pinned by SHA; the documentation
# rules of check-docs.sh hold.
# Usage: scripts/check-hygiene.sh (from anywhere inside the repo)
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
fail=0
bad() { echo "hygiene: $*" >&2; fail=1; }

# AC23: hosts in tracked text files (the vendored htmx is upstream code).
# URLs and registry-style references (registry/path form) are both
# checked. github.com and the registries are limited to the owner paths this
# project uses; Go module paths in .go, go.mod and go.sum are covered by
# `go list -m all` below and the licenses job.
public='www.apache.org|json-schema.org|huggingface.co|www.w3.org|token.actions.githubusercontent.com' # token.actions: the signing issuer in README
# The README lists the other any projects, one line each, so it alone may also
# link their public repositories. Links only: the module check below still holds.
siblings='any-skills|any-secrets|any-agents-session-operator|any-agents-matrix-connector'
allowed_paths='github\.com/((damnedmaker|szymonrychu)/(any-rag|any-sdd)|gitleaks/gitleaks|google/go-licenses|segmentio/asm|cyberphone/json-canonicalization|in-toto/(attestation|in-toto-golang))|ghcr\.io/szymonrychu/(any-rag|charts)|ghcr\.io/damnedmaker/(any-rag|charts)|ghcr\.io/dexidp/dex|docker\.io/example/|gcr\.io/distroless/'
# The selfupdate test data is a real signature with its trust root.
tracked() { git ls-files -z -- . ':!internal/web/static/' ':!tools/browser/package-lock.json' ':!internal/selfupdate/testdata/*' "$@"; }
scan() { tracked "$@" | xargs -0 grep -IhoE "$pat" | sort -u; }
host_of() { sed -E 's#^https?://##; s#[/?\#].*##; s#.*@##; s#[^A-Za-z0-9.-].*##'; }
pat='https?://[^][[:space:]"'"'"'<>()`]+'
for h in $(scan | host_of | sort -u); do
  case $h in
    localhost | 127.0.0.1 | 0.0.0.0 | example.com | *.example.com | *.invalid | github.com | ghcr.io | docker.io | gcr.io) ;;
    *) printf '%s\n' "$h" | grep -qxE "$public" || bad "host $h is neither an example domain nor an allowed public site" ;;
  esac
done
# Registry-style references without a scheme, and owner paths on forges.
pat='(ghcr\.io|docker\.io|quay\.io|gcr\.io|public\.ecr\.aws|registry[A-Za-z0-9.-]*\.[a-z]+|github\.com)/[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)?'
for r in $(scan ':!*.go' ':!go.mod' ':!go.sum' ':!README.md'); do
  printf '%s\n' "$r" | grep -qE "^($allowed_paths)" || bad "reference $r is not an allowed registry or owner path"
done
for r in $(grep -IhoE "$pat" README.md | sort -u); do
  printf '%s\n' "$r" | grep -qE "^($allowed_paths|github\.com/damnedmaker/($siblings))" || bad "README.md: reference $r is not an allowed registry or owner path"
done

# AC22: no orchestrator, cluster-platform or any-* internals named in code,
# config keys, docs or tests. AGENTS.md states the rule itself and this
# script names the pattern, so they are skipped. The one public name of the
# Matrix connector is allowed in README.md, which lists that sibling project.
forbidden='orchestrat|tatara|claude-code|any-mcp|agents-(orchestrator|common|webhook|schedule|history|usage|vault|mindmap|taskboard|matrix|app|boox|web|helmfile)'
hits=$(git grep -nIiE "$forbidden" -- . ':!internal/web/static/' ':!tools/browser/package-lock.json' ':!AGENTS.md' ':!scripts/check-hygiene.sh' |
  sed '/^README\.md:/s/any-agents-matrix-connector//g' | grep -iE "$forbidden" || true)
[ -z "$hits" ] || bad "names of other systems (AC22): $hits"

# AC22: no module of the owner other than this one.
mod=$(go list -m)
others=$(go list -m all | awk '{print $1}' | grep -E '^github\.com/(damnedmaker|szymonrychu)/' | grep -vx "$mod" || true)
[ -z "$others" ] || bad "depends on sibling modules: $others"

# AC25: project files, mise tasks, release headings.
for f in LICENSE AGENTS.md MEMORY.md ROADMAP.md CHANGELOG.md mise.toml; do
  [ -s "$f" ] || bad "$f missing"
done
for t in install test test:critical lint fmt; do
  grep -qE "^\[tasks\.\"?$t\"?\]" mise.toml || bad "mise task $t missing"
done
grep -qE '^## v[0-9]+\.[0-9]+\.[0-9]+( |$)' CHANGELOG.md || bad "CHANGELOG.md has no '## vX.Y.Z' section"

# AC25: actions pinned by a full commit SHA.
unpinned=$(grep -hE '^\s*-?\s*uses:' .github/workflows/*.yml | grep -vE '@[0-9a-f]{40}( |$)' || true)
[ -z "$unpinned" ] || bad "actions not pinned by SHA: $unpinned"

# AC25: README template and docs path.
scripts/check-docs.sh || fail=1

[ "$fail" = 0 ] && echo "hygiene ok"
exit "$fail"
