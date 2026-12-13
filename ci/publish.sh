#!/bin/sh
# Sends a record to archdoc: the publish job of every CI's integration — the GitHub Action, the GitLab
# template, the Bitbucket pipe — runs this, after its CI gave it a token made for archdoc. It needs
# nothing but sh, gzip and curl (jq, when there, for reading the answer), and checks nothing out.
#
#   ARCHDOC_URL      where archdoc is (https://app.archdoc.dev)
#   ARCHDOC_PROJECT  the project's id, prj_…, from its setup page
#   ARCHDOC_TOKEN    the OIDC token the CI issued this run, made for archdoc
#   ARCHDOC_RECORD   the record the generate job kept (.archdoc/record.json)
#   ARCHDOC_SEND     "record", the default; or "started", from a job of its own at the start of the
#                    run, which sends no file: only that the run started, so the project's page shows
#                    it at once instead of waiting for the record
#
# The record is exactly what is sent: the same file stays on the run, for anyone to read what archdoc
# received. Never retried: a token is taken once, so a second try would only be refused as used.
# Exits 0 when archdoc took it — or had it already — and 1, saying why and what to do, when it was
# refused. With no record — the generate job failed, or kept nothing — it tells archdoc the run sent
# none, so the page stops waiting, and exits 1. "started" always exits 0: it only shows progress, and
# the run's outcome is the publish's.
set -eu

url="${ARCHDOC_URL:-https://app.archdoc.dev}"
project="${ARCHDOC_PROJECT:?ARCHDOC_PROJECT: the project id from its setup page, prj_…}"
token="${ARCHDOC_TOKEN:?ARCHDOC_TOKEN: the CI gave no token — the job needs one made for archdoc}"
record="${ARCHDOC_RECORD:-.archdoc/record.json}"
send="${ARCHDOC_SEND:-record}"

case "$send" in
  record | started) ;;
  *)
    echo "archdoc: ARCHDOC_SEND is \"$send\" — \"record\" or \"started\"" >&2
    exit 1
    ;;
esac

answer=$(mktemp)
trap 'rm -f "$answer"' EXIT

# read_answer sets outcome, message and todo from archdoc's answer.
read_answer() {
  if command -v jq >/dev/null 2>&1; then
    outcome=$(jq -r '.outcome // ""' "$answer" 2>/dev/null || true)
    message=$(jq -r '.message // ""' "$answer" 2>/dev/null || true)
    todo=$(jq -r '.what_to_do // ""' "$answer" 2>/dev/null || true)
  else
    outcome=$(sed -n 's/.*"outcome":"\([a-z]*\)".*/\1/p' "$answer")
    message=$(cat "$answer")
    todo=""
  fi
}

# notice tells archdoc what became of this run, with no file: "started" or "failed". Returns 0 when
# archdoc noted it; otherwise prints why, as a warning.
notice() {
  code=$(curl -sS -X POST "$url/api/publish/$1?project=$project" -H "Authorization: Bearer $token" \
    -o "$answer" -w '%{http_code}') || {
    echo "archdoc: $url didn't answer" >&2
    return 1
  }
  read_answer
  if [ "$outcome" = noted ]; then
    echo "archdoc: $message"
    return 0
  fi
  echo "archdoc: not noted (HTTP $code). ${message:-$(cat "$answer")}" >&2
  [ -n "$todo" ] && echo "archdoc: what to do: $todo" >&2
  return 1
}

if [ "$send" = started ]; then
  echo "archdoc: telling $url that this run of $project started"
  notice started || echo "archdoc: the project's page won't show this run until its record arrives; the publish itself is unaffected" >&2
  exit 0
fi

if [ ! -s "$record" ]; then
  echo "archdoc: no record at $record — the generate job failed, or kept nothing; telling archdoc the run sent none" >&2
  notice failed || true
  exit 1
fi

echo "archdoc: sending $record ($(wc -c <"$record" | tr -d ' ') bytes) to $url for $project"
code=$(gzip -c "$record" | curl -sS -X POST "$url/api/publish?project=$project" \
  -H "Authorization: Bearer $token" -H "Content-Type: application/gzip" \
  --data-binary @- -o "$answer" -w '%{http_code}') || {
  echo "archdoc: $url didn't answer" >&2
  exit 1
}
read_answer

case "$outcome" in
  accepted | same)
    echo "archdoc: $message"
    exit 0
    ;;
esac
echo "archdoc: refused (HTTP $code). ${message:-$(cat "$answer")}" >&2
[ -n "$todo" ] && echo "archdoc: what to do: $todo" >&2
exit 1
