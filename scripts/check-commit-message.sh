#!/usr/bin/env bash
# Enforces Conventional Commits on the subject line.
set -euo pipefail
subject=$(head -n1 "$1")
[[ "$subject" =~ ^Merge\  ]] && exit 0
pattern='^(feat|fix|docs|test|refactor|perf|build|ci|chore|revert)(\([a-z0-9-]+\))?!?: [a-z].{2,}[^.]$'
if [[ ! "$subject" =~ $pattern ]] || (( ${#subject} > 72 )); then
  echo "Expected '<type>(<scope>): <lowercase summary>' in at most 72 characters." >&2
  exit 1
fi
