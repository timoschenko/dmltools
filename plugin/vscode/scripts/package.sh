#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PLUGIN_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

VERSION=""
BIN_DIR=""
OUT_DIR="${PLUGIN_DIR}/dist"
ALLOW_PARTIAL_BINS=0

TARGETS=(
  "linux-x64"
  "linux-arm64"
  "darwin-x64"
  "darwin-arm64"
  "win32-x64"
)

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version)
      if [[ $# -lt 2 ]]; then
        echo "Error: $1 requires a value" >&2
        exit 2
      fi
      VERSION="$2"
      shift 2
      ;;
    --bin-dir)
      if [[ $# -lt 2 ]]; then
        echo "Error: $1 requires a value" >&2
        exit 2
      fi
      BIN_DIR="$2"
      shift 2
      ;;
    --out-dir)
      if [[ $# -lt 2 ]]; then
        echo "Error: $1 requires a value" >&2
        exit 2
      fi
      OUT_DIR="$2"
      shift 2
      ;;
    --allow-partial-bins)
      ALLOW_PARTIAL_BINS=1
      shift
      ;;
    -h|--help)
      cat <<EOF
Usage: $(basename "$0") [options]

Build and package the universal VS Code DML extension (.vsix) with bundled dmlsp binaries.

Options:
  --version <ver>           Version label for the output .vsix (default: package.json version)
  --bin-dir <dir>           Directory containing <platform>-<arch>/dmlsp[.exe] binaries
  --out-dir <dir>           Output directory for the .vsix package (default: plugin/vscode/dist)
  --allow-partial-bins      Allow packaging if fewer than all 5 target binaries are present
EOF
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      exit 2
      ;;
  esac
done

if ! command -v node >/dev/null 2>&1; then
  echo "Error: node not found on PATH" >&2
  exit 1
fi

PKG_VERSION="$(node -e "console.log(JSON.parse(require('fs').readFileSync(process.argv[1],'utf8')).version)" "${PLUGIN_DIR}/package.json")"

if [[ -z "${VERSION}" ]]; then
  VERSION="${PKG_VERSION}"
fi

CLEAN_VERSION="${VERSION#v}"
SAFE_VERSION="${CLEAN_VERSION//\//-}"

MANIFEST_VERSION="${PKG_VERSION}"
if [[ "${CLEAN_VERSION}" =~ ^([0-9]+\.[0-9]+\.[0-9]+) ]]; then
  MANIFEST_VERSION="${BASH_REMATCH[1]}"
fi

"${SCRIPT_DIR}/build.sh" --release

STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "${STAGE_DIR}"' EXIT

mkdir -p "${STAGE_DIR}/dist" "${STAGE_DIR}/bin" "${STAGE_DIR}/syntaxes"

cp "${PLUGIN_DIR}/package.json" "${STAGE_DIR}/package.json"
cp "${PLUGIN_DIR}/dist/extension.js" "${STAGE_DIR}/dist/extension.js"
cp "${PLUGIN_DIR}/language-configuration.json" "${STAGE_DIR}/language-configuration.json"
cp "${PLUGIN_DIR}/syntaxes/dml.tmLanguage.json" "${STAGE_DIR}/syntaxes/dml.tmLanguage.json"
cp "${PLUGIN_DIR}/LICENSE" "${STAGE_DIR}/LICENSE"
cp "${PLUGIN_DIR}/README.md" "${STAGE_DIR}/README.md"
cp "${PLUGIN_DIR}/.vscodeignore" "${STAGE_DIR}/.vscodeignore"

node - "${STAGE_DIR}/package.json" "${MANIFEST_VERSION}" <<'NODE'
const fs = require("node:fs");
const [pkgPath, version] = process.argv.slice(2);
const pkg = JSON.parse(fs.readFileSync(pkgPath, "utf8"));
pkg.version = version;
fs.writeFileSync(pkgPath, JSON.stringify(pkg, null, 2) + "\n", "utf8");
NODE

if [[ -n "${BIN_DIR}" ]]; then
  for target in "${TARGETS[@]}"; do
    bin_name="dmlsp"
    if [[ "${target}" == win32-* ]]; then
      bin_name="dmlsp.exe"
    fi
    src_bin="${BIN_DIR}/${target}/${bin_name}"
    if [[ -f "${src_bin}" ]]; then
      mkdir -p "${STAGE_DIR}/bin/${target}"
      cp "${src_bin}" "${STAGE_DIR}/bin/${target}/${bin_name}"
      if [[ "${target}" != win32-* ]]; then
        chmod 0755 "${STAGE_DIR}/bin/${target}/${bin_name}"
      fi
    elif [[ "${ALLOW_PARTIAL_BINS}" -eq 0 ]]; then
      echo "Error: missing dmlsp binary for ${target} at ${src_bin}" >&2
      exit 1
    fi
  done
elif [[ "${ALLOW_PARTIAL_BINS}" -eq 0 ]]; then
  echo "Error: specify --bin-dir <dir> (or --allow-partial-bins)" >&2
  exit 1
fi

VSCE_BIN="${PLUGIN_DIR}/node_modules/.bin/vsce"
if [[ ! -x "${VSCE_BIN}" ]]; then
  echo "Error: vsce binary not found at ${VSCE_BIN}" >&2
  exit 1
fi

mkdir -p "${OUT_DIR}"
OUT_DIR="$(cd "${OUT_DIR}" && pwd)"
VSIX_PATH="${OUT_DIR}/dml-vscode-extension_${SAFE_VERSION}.vsix"
rm -f "${VSIX_PATH}"

(
  cd "${STAGE_DIR}"
  "${VSCE_BIN}" package --no-dependencies --out "${VSIX_PATH}"
)

echo "Packaged ${VSIX_PATH}"
