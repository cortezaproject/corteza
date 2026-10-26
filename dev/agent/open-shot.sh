#!/usr/bin/env bash
#
# Open screenshots on the human's screen: open-shot.sh <png>...
#
# For the demo of a report: dev_ui_verify and uiverify.mjs write a shot and
# return its path, and this puts it in front of the human instead of leaving
# them a path to look up.
set -euo pipefail

# shellcheck source=dev/agent/opener.sh
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/opener.sh"

if [[ $# -eq 0 ]]; then
  echo "usage: open-shot.sh <png>..." >&2
  exit 2
fi

for shot in "$@"; do
  if [[ ! -f "$shot" ]]; then
    echo "no such screenshot: $shot" >&2
    exit 1
  fi
done

for shot in "$@"; do
  open_target "$shot"
  echo "opened   $shot"
done
