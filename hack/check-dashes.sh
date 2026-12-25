#!/usr/bin/env bash
# Fails when a tracked file contains an em dash. Use a comma, period, or parentheses instead.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
em_dash=$(printf '\342\200\224')

if git grep -nIF "$em_dash" -- .; then
  echo "em dash found in tracked files" >&2
  exit 1
fi
