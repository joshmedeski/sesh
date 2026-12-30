#!/usr/bin/env bash
set -euo pipefail

command -v ardia >/dev/null && command -v just >/dev/null || exit 0
cd "$CLAUDE_PROJECT_DIR"
[ -d extension/dist ] || exit 0

stamp=extension/dist/.reloaded
changed_since_reload() {
  [ -e "$stamp" ] || return 0
  [ -n "$(find extension \( -name node_modules -o -name dist -o -name .DS_Store \) -prune -o -type f -newer "$stamp" -print -quit)" ]
}
changed_since_reload || exit 0
touch "$stamp"

if output="$(just ext-reload 2>&1)"; then
  tail -n 1 <<< "$output" | jq -R '{systemMessage: .}'
else
  printf '%s\n' "$output" >&2
  exit 2
fi
