#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-2.0-only
# Copyright (C) 2026 Sergei Timoshchenko

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "${SCRIPT_DIR}/.." && pwd)"

WORKDIR=""
KEEP_WORKDIR=0
SETUP_ONLY=0
GENERATOR=""
DMLFMT_BIN="${DMLFMT_EXECUTABLE:-}"
CMAKE_SCRIPT="${REPO_ROOT}/doc/format/dmlfmt.cmake"

usage() {
    cat <<'EOF'
Usage: test-cmake-integration.sh [OPTIONS]

Recreates a multi-device Simics CMake demo workspace in a temporary (or
specified) directory and runs end-to-end tests for doc/format/dmlfmt.cmake using
simics/project-setup, dmlc, cmake, and dmlfmt from PATH.

Options:
  --workdir <dir>               Directory to create the demo workspace in
                                (default: temporary directory via mktemp -d)
  --keep                        Do not remove the temporary workdir on exit
  --setup-only                  Create and configure demo projects, then exit
  --generator <Ninja|Unix Makefiles>
                                CMake generator (default: Ninja if available,
                                else Unix Makefiles)
  --dmlfmt <path>               Path to dmlfmt binary (default: dmlfmt in PATH)
  --cmake-script <path>         Path to dmlfmt.cmake
                                (default: <repo>/doc/format/dmlfmt.cmake)
  -h, --help                    Show this help message and exit
EOF
}

require_opt_arg() {
    if [ "$1" -lt 2 ]; then
        echo "error: option '$2' requires an argument" >&2
        usage >&2
        exit 2
    fi
}

while [ $# -gt 0 ]; do
    case "$1" in
        --workdir)
            require_opt_arg $# "$1"
            WORKDIR="${2:-}"
            shift 2
            ;;
        --keep)
            KEEP_WORKDIR=1
            shift 1
            ;;
        --setup-only)
            SETUP_ONLY=1
            KEEP_WORKDIR=1
            shift 1
            ;;
        --generator)
            require_opt_arg $# "$1"
            GENERATOR="${2:-}"
            shift 2
            ;;
        --dmlfmt)
            require_opt_arg $# "$1"
            DMLFMT_BIN="${2:-}"
            shift 2
            ;;
        --cmake-script)
            require_opt_arg $# "$1"
            CMAKE_SCRIPT="${2:-}"
            shift 2
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            echo "error: unknown option: $1" >&2
            usage >&2
            exit 2
            ;;
    esac
done

require_cmd() {
    if ! command -v "$1" >/dev/null 2>&1; then
        echo "error: required command '$1' not found in PATH" >&2
        exit 1
    fi
}

resolve_project_setup() {
    if command -v project-setup >/dev/null 2>&1; then
        command -v project-setup
        return 0
    fi
    if [ -n "${SIMICS_BASE:-}" ] && [ -x "${SIMICS_BASE}/bin/project-setup" ]; then
        echo "${SIMICS_BASE}/bin/project-setup"
        return 0
    fi
    if command -v simics >/dev/null 2>&1; then
        local simics_bin
        simics_bin="$(command -v simics)"
        local simics_dir
        simics_dir="$(cd -- "$(dirname -- "${simics_bin}")" && pwd)"
        if [ -x "${simics_dir}/project-setup" ]; then
            echo "${simics_dir}/project-setup"
            return 0
        fi
        if [ -x "${simics_dir}/bin/project-setup" ]; then
            echo "${simics_dir}/bin/project-setup"
            return 0
        fi
        if [ -x "${simics_dir}/bin/project-paths" ]; then
            local base_dir
            base_dir="$("${simics_dir}/bin/project-paths" --package Simics-Base 2>/dev/null || true)"
            if [ -n "${base_dir}" ] && [ -x "${base_dir}/bin/project-setup" ]; then
                echo "${base_dir}/bin/project-setup"
                return 0
            fi
        fi
    fi
    local cand
    for cand in /opt/simics/simics-[0-9]*/bin/project-setup; do
        if [ -x "${cand}" ]; then
            echo "${cand}"
            return 0
        fi
    done
    return 1
}

require_cmd cmake
require_cmd git

if [ -z "${DMLFMT_BIN}" ]; then
    require_cmd dmlfmt
    DMLFMT_BIN="$(command -v dmlfmt)"
fi
if [ ! -x "${DMLFMT_BIN}" ]; then
    echo "error: dmlfmt executable not found or not executable: ${DMLFMT_BIN}" >&2
    exit 1
fi
DMLFMT_BIN="$(cd -- "$(dirname -- "${DMLFMT_BIN}")" && pwd)/$(basename -- "${DMLFMT_BIN}")"

if [ ! -f "${CMAKE_SCRIPT}" ]; then
    echo "error: cmake script not found: ${CMAKE_SCRIPT}" >&2
    exit 1
fi
CMAKE_SCRIPT="$(cd -- "$(dirname -- "${CMAKE_SCRIPT}")" && pwd)/$(basename -- "${CMAKE_SCRIPT}")"

PROJECT_SETUP_BIN="$(resolve_project_setup || true)"
if [ -z "${PROJECT_SETUP_BIN}" ]; then
    echo "error: could not locate Simics 'project-setup' (ensure Simics bin/ is in PATH or SIMICS_BASE is set)" >&2
    exit 1
fi

if [ -z "${GENERATOR}" ]; then
    if command -v ninja >/dev/null 2>&1; then
        GENERATOR="Ninja"
    else
        GENERATOR="Unix Makefiles"
    fi
fi

CREATED_TEMP=0
if [ -z "${WORKDIR}" ]; then
    WORKDIR="$(mktemp -d "${TMPDIR:-/tmp}/dmlfmt-cmake-demo-XXXXXX")"
    CREATED_TEMP=1
else
    mkdir -p "${WORKDIR}"
    WORKDIR="$(cd -- "${WORKDIR}" && pwd)"
fi

cleanup() {
    if [ "${CREATED_TEMP}" -eq 1 ] && [ "${KEEP_WORKDIR}" -eq 0 ] && [ -n "${WORKDIR}" ]; then
        rm -rf "${WORKDIR}"
    fi
}
trap cleanup EXIT

log_step() {
    echo ""
    echo "==> $*"
}

assert_file_contains() {
    local file="$1"
    local needle="$2"
    local msg="$3"
    if ! grep -Fq "${needle}" "${file}"; then
        echo "FAIL: ${msg} ('${needle}' not found in ${file})" >&2
        cat "${file}" >&2
        exit 1
    fi
}

assert_file_not_contains() {
    local file="$1"
    local needle="$2"
    local msg="$3"
    if grep -Fq "${needle}" "${file}"; then
        echo "FAIL: ${msg} ('${needle}' unexpectedly found in ${file})" >&2
        cat "${file}" >&2
        exit 1
    fi
}

assert_is_formatted() {
    local file="$1"
    local msg="$2"
    if grep -Eq '[^[:space:]]   ' "${file}"; then
        echo "FAIL: ${msg} (unformatted mid-line spacing still present in ${file})" >&2
        cat "${file}" >&2
        exit 1
    fi
}

assert_files_identical() {
    local file_a="$1"
    local file_b="$2"
    local msg="$3"
    if ! cmp -s "${file_a}" "${file_b}"; then
        echo "FAIL: ${msg} (${file_a} differs from ${file_b})" >&2
        diff -u "${file_b}" "${file_a}" >&2 || true
        exit 1
    fi
}

assert_max_line_length() {
    local file="$1"
    local max_len="$2"
    local msg="$3"
    local longest
    longest="$(awk '{ if (length($0) > m) m = length($0) } END { print m + 0 }' "${file}")"
    if [ "${longest}" -gt "${max_len}" ]; then
        echo "FAIL: ${msg} (longest line in ${file} is ${longest} > ${max_len})" >&2
        cat "${file}" >&2
        exit 1
    fi
}

write_common_regs_dml() {
    local dest="$1"
    cat > "${dest}" <<'EOF'
dml 1.4;

template   demo_common_reg   is   (read, write) {
    saved uint32 shadow = 0;

    method read() -> (uint64) {
        return   this.shadow;
    }

    method write(uint64 value) {
        this.shadow   =   value[31:0];
    }
}
EOF
}

echo "Using:"
echo "  WORKDIR:       ${WORKDIR}"
echo "  GENERATOR:     ${GENERATOR}"
echo "  DMLFMT_BIN:    ${DMLFMT_BIN}"
echo "  CMAKE_SCRIPT:  ${CMAKE_SCRIPT}"
echo "  PROJECT_SETUP: ${PROJECT_SETUP_BIN}"

# ---------------------------------------------------------------------------
# 1. External vendor DML library (outside any git repository)
# ---------------------------------------------------------------------------
log_step "Creating external vendor DML library"
EXT_LIB_DIR="${WORKDIR}/external-dml-lib"
mkdir -p "${EXT_LIB_DIR}"
cat > "${EXT_LIB_DIR}/CMakeLists.txt" <<'EOF'
add_library(external-vendor-lib INTERFACE)
target_include_directories(external-vendor-lib INTERFACE "${CMAKE_CURRENT_SOURCE_DIR}")
EOF

cat > "${EXT_LIB_DIR}/vendor-defs.dml" <<'EOF'
dml 1.4;

constant   VENDOR_MAGIC   =   0xCAFE;
EOF

# ---------------------------------------------------------------------------
# 2. Standalone device repo (symlinked into simics-project/modules/demo-linked)
# ---------------------------------------------------------------------------
log_step "Creating standalone device repo for symlink boundary test"
STANDALONE_REPO="${WORKDIR}/standalone-dev-repo"
mkdir -p "${STANDALONE_REPO}/shared" "${STANDALONE_REPO}/devices/demo-linked"

git -C "${STANDALONE_REPO}" init -q
git -C "${STANDALONE_REPO}" config user.name "dmlfmt-test"
git -C "${STANDALONE_REPO}" config user.email "dmlfmt-test@example.com"

cat > "${STANDALONE_REPO}/shared/linked-helper.dml" <<'EOF'
dml 1.4;

constant   LINKED_CONST   =   42;
EOF

cat > "${STANDALONE_REPO}/devices/demo-linked/CMakeLists.txt" <<'EOF'
simics_add_module(demo-linked
  CLASSES demo_linked
  SOURCES demo-linked.dml
)
target_include_directories(demo-linked
  PRIVATE "${CMAKE_CURRENT_SOURCE_DIR}/../../shared"
)
target_link_libraries(demo-linked
  PRIVATE common-dml
)
EOF

cat > "${STANDALONE_REPO}/devices/demo-linked/demo-linked.dml" <<'EOF'
dml 1.4;

device demo_linked;

import "utility.dml";
import "linked-helper.dml";
import "common-regs.dml";

bank regs {
    register   r0   size   4   @   0x00   is   (demo_common_reg);
    register   r1   size   4   @   0x04   is   (read_only) {
        param init_val = LINKED_CONST;
    }
}
EOF

# ---------------------------------------------------------------------------
# 3. Main Simics CMake project (git-tracked)
# ---------------------------------------------------------------------------
log_step "Creating main Simics CMake project"
PROJ_DIR="${WORKDIR}/simics-project"
"${PROJECT_SETUP_BIN}" "${PROJ_DIR}" >/dev/null

git -C "${PROJ_DIR}" init -q
git -C "${PROJ_DIR}" config user.name "dmlfmt-test"
git -C "${PROJ_DIR}" config user.email "dmlfmt-test@example.com"

cat > "${PROJ_DIR}/.gitignore" <<'EOF'
bt/
linux64/
win64/
modules/demo-basic/ignored-gen.dml
EOF

cat > "${PROJ_DIR}/project-setup.cmake" <<EOF
function(setup_modules_pre)
  add_subdirectory("${EXT_LIB_DIR}" external-vendor-lib)
endfunction()
EOF

cat > "${PROJ_DIR}/config-user.cmake" <<EOF
include("${CMAKE_SCRIPT}")
dmlfmt_add_project_targets()
EOF

# Shared in-repo DML library
mkdir -p "${PROJ_DIR}/modules/common-dml"
cat > "${PROJ_DIR}/modules/common-dml/CMakeLists.txt" <<'EOF'
add_library(common-dml INTERFACE)
target_include_directories(common-dml INTERFACE "${CMAKE_CURRENT_SOURCE_DIR}")
EOF
write_common_regs_dml "${PROJ_DIR}/modules/common-dml/common-regs.dml"

# Demo Device 1: basic single-device module + dml-lib + gitignore + opt-in vendor target
mkdir -p "${PROJ_DIR}/modules/demo-basic"
cat > "${PROJ_DIR}/modules/demo-basic/CMakeLists.txt" <<EOF
simics_add_module(demo-basic
  CLASSES demo_basic
  SOURCES demo-basic.dml
)
target_link_libraries(demo-basic
  PRIVATE common-dml dml-lib external-vendor-lib
)

include("${CMAKE_SCRIPT}")
dmlfmt_add_target(demo-basic
  TARGET_NAME dmlfmt-demo-basic-with-vendor
  NO_AGGREGATE
  INCLUDE_EXTERNAL "external-dml-lib"
)
EOF

cat > "${PROJ_DIR}/modules/demo-basic/local-helper.dml" <<'EOF'
dml 1.4;

constant   LOCAL_OFFSET   =   0x10;
EOF

cat > "${PROJ_DIR}/modules/demo-basic/ignored-gen.dml" <<'EOF'
dml 1.4;

constant   IGNORED_GEN_VAL   =   0x99;
EOF

cat > "${PROJ_DIR}/modules/demo-basic/demo-basic.dml" <<'EOF'
dml 1.4;

device demo_basic;

import "utility.dml";
import "simics/devs/memory-space.dml";
import "crc.dml";
import "./local-helper.dml";
import "common-regs.dml";
import "vendor-defs.dml";
import "ignored-gen.dml";

bank regs {
    register   ctrl   size   4   @   LOCAL_OFFSET   is   (demo_common_reg);
    register   magic   size   4   @   0x20   is   (read_only) {
        param init_val = VENDOR_MAGIC + IGNORED_GEN_VAL;
    }
}

method compute_crc(bytes_t data) -> (uint32) {
    return   do_crc(0x04c11db7, 32, 0xffffffff, true, true, true, false, true, data);
}
EOF

# Demo Device 2: multi-device module + SIMICS_DMLC_FLAGS + LINE_LENGTH 80 + FOLLOW_ALL_IMPORT
mkdir -p "${PROJ_DIR}/modules/demo-multi"
cat > "${PROJ_DIR}/modules/demo-multi/CMakeLists.txt" <<EOF
simics_add_module(demo-multi
  CLASSES demo_multi_a demo_multi_b
  SOURCES dev-a.dml dev-b.dml
)

get_property(dmlc_flags GLOBAL PROPERTY SIMICS_DMLC_FLAGS)
list(APPEND dmlc_flags -DENABLE_EXTRA=true --nowarn=WEXPERIMENTAL)
set_target_properties(demo-multi
  PROPERTIES SIMICS_DMLC_FLAGS "\${dmlc_flags}"
)

include("${CMAKE_SCRIPT}")
dmlfmt_add_target(demo-multi
  LINE_LENGTH 80
  FOLLOW_ALL_IMPORT
)
EOF

cat > "${PROJ_DIR}/modules/demo-multi/extra-regs.dml" <<'EOF'
dml 1.4;

template   extra_reg_tpl   is   (read, write) {
    saved uint32 extra_shadow = 0;

    method read() -> (uint64) {
        return   this.extra_shadow;
    }

    method write(uint64 value) {
        this.extra_shadow   =   value[31:0];
    }
}
EOF

cat > "${PROJ_DIR}/modules/demo-multi/dev-a.dml" <<'EOF'
dml 1.4;

device demo_multi_a;

import "utility.dml";
import "extra-regs.dml";

method helper_sum(int alpha_val, int beta_val, int gamma_val, int delta_val, int epsilon_val) -> (int) {
    return   alpha_val + beta_val + gamma_val + delta_val + epsilon_val;
}

bank regs {
#if (ENABLE_EXTRA) {
    register   ext   size   4   @   0x00   is   (extra_reg_tpl);
}
    register   base   size   4   @   0x04   is   (read) {
        method read() -> (uint64) {
            local int total = helper_sum(10, 20, 30, 40, 50);
            return cast(total, uint64);
        }
    }
}
EOF

cat > "${PROJ_DIR}/modules/demo-multi/dev-b.dml" <<'EOF'
dml 1.4;

device demo_multi_b;

import "utility.dml";

bank regs {
    register   status   size   4   @   0x00   is   (read_only) {
        param init_val = 1;
    }
}
EOF

# Demo Device 3: symlink into modules/demo-linked
ln -s "${STANDALONE_REPO}/devices/demo-linked" "${PROJ_DIR}/modules/demo-linked"

# ---------------------------------------------------------------------------
# 4. Non-git Simics CMake project (tests DMLFMT_EXCLUDE_SIMICS_PACKAGES=ON)
# ---------------------------------------------------------------------------
log_step "Creating non-git Simics CMake project"
NOGIT_DIR="${WORKDIR}/nogit-project"
"${PROJECT_SETUP_BIN}" "${NOGIT_DIR}" >/dev/null

cat > "${NOGIT_DIR}/config-user.cmake" <<EOF
include("${CMAKE_SCRIPT}")
dmlfmt_add_project_targets()
EOF

mkdir -p "${NOGIT_DIR}/modules/demo-nogit"
cat > "${NOGIT_DIR}/modules/demo-nogit/CMakeLists.txt" <<'EOF'
simics_add_module(demo-nogit
  CLASSES demo_nogit
  SOURCES demo-nogit.dml
)
target_link_libraries(demo-nogit
  PRIVATE dml-lib
)
EOF

cat > "${NOGIT_DIR}/modules/demo-nogit/nogit-helper.dml" <<'EOF'
dml 1.4;

constant   NOGIT_VAL   =   7;
EOF

cat > "${NOGIT_DIR}/modules/demo-nogit/demo-nogit.dml" <<'EOF'
dml 1.4;

device demo_nogit;

import "utility.dml";
import "crc.dml";
import "./nogit-helper.dml";

bank regs {
    register   r0   size   4   @   0x00   is   (read_only) {
        param init_val = NOGIT_VAL;
    }
}

method check_crc(bytes_t data) -> (uint32) {
    return   do_crc(0x04c11db7, 32, 0xffffffff, true, true, true, false, true, data);
}
EOF

# ---------------------------------------------------------------------------
# Configure both CMake projects
# ---------------------------------------------------------------------------
log_step "Configuring main Simics CMake project (${GENERATOR})"
cmake -S "${PROJ_DIR}" -B "${PROJ_DIR}/bt" -G "${GENERATOR}" \
    -DCMAKE_BUILD_TYPE=Debug \
    -DDMLFMT_EXECUTABLE="${DMLFMT_BIN}" \
    -DDMLFMT_REQUIRED=ON

log_step "Configuring non-git Simics CMake project (${GENERATOR})"
cmake -S "${NOGIT_DIR}" -B "${NOGIT_DIR}/bt" -G "${GENERATOR}" \
    -DCMAKE_BUILD_TYPE=Debug \
    -DDMLFMT_EXECUTABLE="${DMLFMT_BIN}" \
    -DDMLFMT_REQUIRED=ON

if [ "${SETUP_ONLY}" -eq 1 ]; then
    echo ""
    echo "Demo projects created and configured in: ${WORKDIR}"
    echo "  Main project:   ${PROJ_DIR} (build tree: ${PROJ_DIR}/bt)"
    echo "  Standalone:     ${STANDALONE_REPO}"
    echo "  External lib:   ${EXT_LIB_DIR}"
    echo "  Non-git proj:   ${NOGIT_DIR} (build tree: ${NOGIT_DIR}/bt)"
    echo "Try:"
    echo "  cmake --build ${PROJ_DIR}/bt --target demo-basic demo-multi demo-linked"
    echo "  cmake --build ${PROJ_DIR}/bt --target list-dmlfmt-targets"
    echo "  cmake --build ${PROJ_DIR}/bt --target dmlfmt-check"
    echo "  cmake --build ${PROJ_DIR}/bt --target dmlfmt"
    exit 0
fi

# ---------------------------------------------------------------------------
# End-to-End Test Assertions
# ---------------------------------------------------------------------------
SNAP_DIR="${WORKDIR}/snapshots"
mkdir -p "${SNAP_DIR}"
cp "${PROJ_DIR}/modules/demo-basic/ignored-gen.dml" "${SNAP_DIR}/ignored-gen.dml.orig"
cp "${EXT_LIB_DIR}/vendor-defs.dml" "${SNAP_DIR}/vendor-defs.dml.orig"
cp "${STANDALONE_REPO}/shared/linked-helper.dml" "${SNAP_DIR}/linked-helper.dml.orig"
cp "${PROJ_DIR}/modules/common-dml/common-regs.dml" "${SNAP_DIR}/common-regs.dml.orig"

log_step "Building all demo devices with dmlc before formatting"
cmake --build "${PROJ_DIR}/bt" --target demo-basic demo-multi demo-linked

log_step "Verifying list-dmlfmt-targets excludes Simics Base and package modules"
LIST_OUT="${WORKDIR}/list-targets.txt"
cmake --build "${PROJ_DIR}/bt" --target list-dmlfmt-targets > "${LIST_OUT}"
cat "${LIST_OUT}"
assert_file_contains "${LIST_OUT}" "dmlfmt-demo-basic" "demo-basic target should be listed"
assert_file_contains "${LIST_OUT}" "dmlfmt-demo-multi" "demo-multi target should be listed"
assert_file_contains "${LIST_OUT}" "dmlfmt-demo-linked" "demo-linked target should be listed"
assert_file_not_contains "${LIST_OUT}" "dmlfmt-empty-device-dml" "Simics Base modules must not be listed"
assert_file_not_contains "${LIST_OUT}" "dmlfmt-sample-device-dml" "Simics Base modules must not be listed"

log_step "Verifying dmlfmt-check-demo-basic fails before formatting"
if cmake --build "${PROJ_DIR}/bt" --target dmlfmt-check-demo-basic; then
    echo "FAIL: dmlfmt-check-demo-basic succeeded before formatting" >&2
    exit 1
fi

log_step "Running dmlfmt-demo-basic and verifying boundary + .gitignore isolation"
cmake --build "${PROJ_DIR}/bt" --target dmlfmt-demo-basic
assert_is_formatted "${PROJ_DIR}/modules/demo-basic/demo-basic.dml" "demo-basic.dml should be formatted"
assert_is_formatted "${PROJ_DIR}/modules/demo-basic/local-helper.dml" "local-helper.dml should be formatted"
assert_is_formatted "${PROJ_DIR}/modules/common-dml/common-regs.dml" "common-regs.dml should be formatted"
assert_files_identical "${PROJ_DIR}/modules/demo-basic/ignored-gen.dml" "${SNAP_DIR}/ignored-gen.dml.orig" "gitignored file must not be modified"
assert_files_identical "${EXT_LIB_DIR}/vendor-defs.dml" "${SNAP_DIR}/vendor-defs.dml.orig" "external vendor-defs.dml must not be modified by default"
assert_files_identical "${STANDALONE_REPO}/shared/linked-helper.dml" "${SNAP_DIR}/linked-helper.dml.orig" "unrelated standalone repo must not be modified"

cmake --build "${PROJ_DIR}/bt" --target dmlfmt-check-demo-basic

log_step "Testing symlinked repo boundary isolation with dmlfmt-demo-linked"
write_common_regs_dml "${PROJ_DIR}/modules/common-dml/common-regs.dml"
cmake --build "${PROJ_DIR}/bt" --target dmlfmt-demo-linked
assert_is_formatted "${STANDALONE_REPO}/devices/demo-linked/demo-linked.dml" "demo-linked.dml should be formatted"
assert_is_formatted "${STANDALONE_REPO}/shared/linked-helper.dml" "linked-helper.dml inside standalone repo should be formatted"
assert_files_identical "${PROJ_DIR}/modules/common-dml/common-regs.dml" "${SNAP_DIR}/common-regs.dml.orig" "host repo common-regs.dml must not be modified by symlinked repo target"

log_step "Testing multi-device module, SIMICS_DMLC_FLAGS, LINE_LENGTH 80, and FOLLOW_ALL_IMPORT"
cmake --build "${PROJ_DIR}/bt" --target dmlfmt-demo-multi
assert_is_formatted "${PROJ_DIR}/modules/demo-multi/dev-a.dml" "dev-a.dml should be formatted"
assert_is_formatted "${PROJ_DIR}/modules/demo-multi/dev-b.dml" "dev-b.dml should be formatted"
assert_is_formatted "${PROJ_DIR}/modules/demo-multi/extra-regs.dml" "extra-regs.dml should be formatted"
assert_max_line_length "${PROJ_DIR}/modules/demo-multi/dev-a.dml" 80 "dev-a.dml must respect LINE_LENGTH 80"

log_step "Testing aggregate dmlfmt and dmlfmt-check targets"
cmake --build "${PROJ_DIR}/bt" --target dmlfmt
assert_is_formatted "${PROJ_DIR}/modules/common-dml/common-regs.dml" "aggregate dmlfmt should format common-regs.dml via demo-basic"
cmake --build "${PROJ_DIR}/bt" --target dmlfmt-check

log_step "Testing opt-in INCLUDE_EXTERNAL target (dmlfmt-demo-basic-with-vendor)"
if cmake --build "${PROJ_DIR}/bt" --target dmlfmt-demo-basic-with-vendor-check; then
    echo "FAIL: dmlfmt-demo-basic-with-vendor-check succeeded before formatting" >&2
    exit 1
fi
cmake --build "${PROJ_DIR}/bt" --target dmlfmt-demo-basic-with-vendor
assert_is_formatted "${EXT_LIB_DIR}/vendor-defs.dml" "vendor-defs.dml should be formatted with INCLUDE_EXTERNAL"
cmake --build "${PROJ_DIR}/bt" --target dmlfmt-demo-basic-with-vendor-check

log_step "Rebuilding all demo devices after formatting to verify dmlc compilation"
cmake --build "${PROJ_DIR}/bt" --target demo-basic demo-multi demo-linked

log_step "Testing non-git Simics CMake project protection"
cmake --build "${NOGIT_DIR}/bt" --target demo-nogit
if cmake --build "${NOGIT_DIR}/bt" --target dmlfmt-check-demo-nogit; then
    echo "FAIL: dmlfmt-check-demo-nogit succeeded before formatting" >&2
    exit 1
fi
cmake --build "${NOGIT_DIR}/bt" --target dmlfmt-demo-nogit
assert_is_formatted "${NOGIT_DIR}/modules/demo-nogit/demo-nogit.dml" "demo-nogit.dml should be formatted"
assert_is_formatted "${NOGIT_DIR}/modules/demo-nogit/nogit-helper.dml" "nogit-helper.dml should be formatted"
cmake --build "${NOGIT_DIR}/bt" --target dmlfmt-check-demo-nogit
cmake --build "${NOGIT_DIR}/bt" --target demo-nogit

echo ""
echo "PASS: All Simics CMake dmlfmt integration tests succeeded (${GENERATOR})!"
