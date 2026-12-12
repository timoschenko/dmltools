#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PLUGIN_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

PROFILE="release"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --release)
      PROFILE="release"
      shift
      ;;
    --debug)
      PROFILE="debug"
      shift
      ;;
    -h|--help)
      cat <<EOF
Usage: $(basename "$0") [--release|--debug]

Typecheck and bundle the VS Code DML extension into dist/extension.js.
EOF
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      exit 2
      ;;
  esac
done

for tool in node npm; do
  if ! command -v "${tool}" >/dev/null 2>&1; then
    echo "Error: ${tool} not found on PATH" >&2
    exit 1
  fi
done

cd "${PLUGIN_DIR}"

if [[ ! -d node_modules ]]; then
  if [[ -f package-lock.json ]]; then
    npm ci
  else
    npm install
  fi
fi

npm run typecheck
if [[ "${PROFILE}" == "release" ]]; then
  npm run build
else
  npm run build:debug
fi
