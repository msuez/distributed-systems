#!/usr/bin/env bash
# Fails when a hand-written source file grows past the KISS limit.
set -euo pipefail
limit=150
failed=0
while IFS= read -r file; do
  [[ -f "$file" ]] || continue
  lines=$(wc -l < "$file")
  if (( lines > limit )); then
    echo "$file has $lines lines (limit $limit)"
    failed=1
  fi
done < <(git ls-files --cached --others --exclude-standard '*.go' '*.ts' '*.tsx' \
  | grep -vE '(^|/)gen/|_test\.go$|\.test\.tsx?$|components/ui/' || true)
exit $failed
