# Simics CMake Integration for `dmlfmt`

[doc/format/dmlfmt.cmake](dmlfmt.cmake) integrates `dmlfmt --device` into an Intel Simics Simulator CMake build tree (`Simics.cmake`, CMake 3.22+). It reuses each module's Simics metadata (`SIMICS_DML_SOURCES`, `SIMICS_API`, `SIMICS_DMLC_FLAGS`, and transitive `INCLUDE_DIRECTORIES`) to create dedicated formatting and CI check targets without affecting regular builds (`ALL`).

---

## Prerequisites

- **CMake >= 3.22** (matching Simics Base's minimum CMake version)
- **Simics CMake project** (`find_package(Simics ...)` already loaded)
- **`dmlfmt`** in `PATH` or passed via `-DDMLFMT_EXECUTABLE=/path/to/dmlfmt`

By default (`DMLFMT_REQUIRED=OFF`), if `dmlfmt` is not installed on a developer machine, configuration prints a warning and skips creating formatting targets so normal Simics builds continue to work. Pass `-DDMLFMT_REQUIRED=ON` in CI to fail configuration if `dmlfmt` is missing.

---

## Quick Start

### Option A: Register Targets for All Project Devices (`config-user.cmake`)

Add the following to your Simics project's `config-user.cmake` (or root `CMakeLists.txt` after `simics_find_and_add_modules()`):

```cmake
include(/path/to/dmltools/doc/format/dmlfmt.cmake)
dmlfmt_add_project_targets()
```

`dmlfmt_add_project_targets()` defers registration until the end of top-level configuration and inspects the global `SIMICS_DML_MODULES` property, creating targets **only** for modules inside your project tree (Simics Base and add-on package modules are skipped automatically).

### Option B: Register Targets Per Module (`CMakeLists.txt`)

Inside a device module's `CMakeLists.txt`, after `simics_add_module()` and any `target_link_libraries()` / `set_target_properties(... SIMICS_DMLC_FLAGS ...)`:

```cmake
simics_add_module(my-device
  CLASSES my_device
  SOURCES my-device.dml
)
target_link_libraries(my-device PRIVATE dml-lib my-common-dml)

include(/path/to/dmltools/doc/format/dmlfmt.cmake)
dmlfmt_add_target(my-device)
```

You can combine both approaches: register custom options (such as `LINE_LENGTH 80` or `FOLLOW_ALL_IMPORT`) via `dmlfmt_add_target(my-device ...)` in the module's `CMakeLists.txt`, and call `dmlfmt_add_project_targets()` in `config-user.cmake` to cover all remaining project modules without duplicate targets.

---

## Running Formatting & Check Targets

```bash
# Configure Simics CMake build tree
cmake -S . -B bt -G Ninja -DCMAKE_BUILD_TYPE=Debug

# List all registered formatting targets
cmake --build bt --target list-dmlfmt-targets

# Format a single device (and its imported DML files inside the device's repo)
cmake --build bt --target dmlfmt-my-device

# Check a single device without modifying files (non-zero exit if unformatted)
cmake --build bt --target dmlfmt-check-my-device

# Format or check all registered project devices
cmake --build bt --target dmlfmt
cmake --build bt --target dmlfmt-check
```

---

## Repository Boundary & External Exclusion Behavior

Formatting targets invoke `dmlfmt --device <real-dml-path> -- <dmlc-flags...>`:

1. **Workspace / VCS boundary**: `dmlfmt` walks upward from each canonicalized (`REAL_PATH`) device `.dml` file to find the device repository root (`.git` or `.hg`). Imported files outside that repository—such as Simics Base headers (`utility.dml`, `dml-builtins.dml`, `simics/...`), `dml-lib`, add-on packages, and other external repositories—are **ignored by default**.
2. **Symlinked device repositories**: If `modules/<dev>` is a symlink to another repository on disk, `dmlfmt_add_target()` resolves `REAL_PATH` on each `.dml` source file so `dmlfmt` uses the symlinked device's own repository boundary rather than the host Simics project.
3. **`.gitignore` and `.ignore`**: Files matched by `.gitignore` or `.ignore` in the device repository (such as generated `.dml` files) are skipped automatically.
4. **Non-Git safety net (`DMLFMT_EXCLUDE_SIMICS_PACKAGES=ON`)**: When a project has no `.git`/`.hg` root, `dmlfmt`'s workspace boundary falls back to the filesystem root. To guarantee Simics Base, add-on packages (`PACKAGE_LIST_PKGS`), and `CMAKE_BINARY_DIR` are never modified, `doc/format/dmlfmt.cmake` automatically adds their paths to `--extend-exclude`.
5. **Opting in to external imports**: Pass `INCLUDE_EXTERNAL <regex>` to `dmlfmt_add_target()` or `dmlfmt_add_project_targets()` when you explicitly want to format an external library alongside the device (for example, `INCLUDE_EXTERNAL "my-shared-dml-repo"`).
6. **Generated `.dml` sources**: Entries in `SIMICS_DML_SOURCES` that do not exist in the module's `SOURCE_DIR` (generated in the build tree) are skipped automatically.

---

## Reference

### `dmlfmt_add_target(<module> ...)`

Registers formatting and optional check targets for a single Simics module created with `simics_add_module()`.

| Argument | Kind | Default | Description |
| :--- | :--- | :--- | :--- |
| `TARGET_NAME <name>` | One-value | `${PREFIX}${module}` | Override formatting target name (auxiliary targets with `TARGET_NAME` do not block `dmlfmt_add_project_targets()`). |
| `CHECK_TARGET_NAME <name>` | One-value | `${CHECK_PREFIX}${module}` (or `${TARGET_NAME}-check` when `TARGET_NAME` is set) | Override check target name. |
| `PREFIX <prefix>` | One-value | `dmlfmt-` | Prefix for the formatting target name. |
| `CHECK_PREFIX <prefix>` | One-value | `dmlfmt-check-` | Prefix for the check target name. |
| `NO_CHECK_TARGET` | Option | `OFF` | Do not create `dmlfmt-check-<module>`. |
| `NO_AGGREGATE` | Option | `OFF` | Do not attach targets to `dmlfmt` / `dmlfmt-check` / `list-dmlfmt-targets`. |
| `LINE_LENGTH <N>` | One-value | `dmlfmt` default (99) | Pass `--line-length <N>` to `dmlfmt`. |
| `FOLLOW_ALL_IMPORT` | Option | `OFF` | Pass `--follow-all-import` to fail if an imported file cannot be resolved. |
| `INCLUDE_EXTERNAL <regex>` | One-value | — | Pass `--include <regex>` to include matching external imports outside the repo boundary. |
| `EXCLUDE <regex>` | One-value | `dmlfmt` default | Pass `--exclude <regex>`. |
| `EXTEND_EXCLUDE <regex>` | One-value | — | Additional regex merged into `--extend-exclude`. |
| `FORCE_EXCLUDE <regex>` | One-value | — | Pass `--force-exclude <regex>`. |
| `NO_DEFAULT_SIMICS_EXCLUDE` | Option | `OFF` | Disable automatic `--extend-exclude` entries for Simics Base, packages, and `CMAKE_BINARY_DIR`. |
| `EXTRA_FLAGS <flag>...` | Multi-value | — | Extra flags passed to `dmlfmt` before `--`. |
| `EXTRA_DMLC_FLAGS <flag>...` | Multi-value | — | Extra `dmlc` flags passed after `--`. |
| `DML_SOURCES <file>...` | Multi-value | `SIMICS_DML_SOURCES` | Override the module's top-level DML files. |

### `dmlfmt_add_project_targets(...)`

Defers target creation until top-level configuration finishes and registers targets for every module in `SIMICS_DML_MODULES` under `SOURCE_ROOT` (excluding Simics Base/add-on packages by default).

Accepts the same formatting options as `dmlfmt_add_target()` (`PREFIX`, `CHECK_PREFIX`, `NO_CHECK_TARGET`, `LINE_LENGTH`, `FOLLOW_ALL_IMPORT`, `INCLUDE_EXTERNAL`, `EXCLUDE`, `EXTEND_EXCLUDE`, `FORCE_EXCLUDE`, `NO_DEFAULT_SIMICS_EXCLUDE`, `EXTRA_FLAGS`, `EXTRA_DMLC_FLAGS`) plus:

| Argument | Kind | Default | Description |
| :--- | :--- | :--- | :--- |
| `SOURCE_ROOT <dir>` | One-value | `${CMAKE_SOURCE_DIR}` | Only modules whose `SOURCE_DIR` is under `<dir>` are registered (unless `INCLUDE_PACKAGES` is set). |
| `INCLUDE_PACKAGES` | Option | `OFF` | Also register targets for Simics Base / add-on package modules. |
| `EXCLUDE_MODULES <mod>...` | Multi-value | — | Module names to skip during auto-discovery. |

### Cache Variables & Options

| Variable | Default | Description |
| :--- | :--- | :--- |
| `DMLFMT_EXECUTABLE` | Auto-detected (`find_program`) | Path to the `dmlfmt` binary. |
| `DMLFMT_REQUIRED` | `OFF` | Fail CMake configuration if `dmlfmt` cannot be found. |
| `DMLFMT_DEFAULT_FLAGS` | `""` | Semicolon-separated flags passed to every `dmlfmt` invocation. |
| `DMLFMT_FOLLOW_ALL_IMPORT` | `OFF` | Enable `--follow-all-import` globally for all targets. |
| `DMLFMT_EXCLUDE_SIMICS_PACKAGES` | `ON` | Exclude Simics Base, `PACKAGE_LIST_PKGS`, and `CMAKE_BINARY_DIR` via `--extend-exclude`. |
| `DMLFMT_ALL_TARGET` | `dmlfmt` | Name of the aggregate formatting target. |
| `DMLFMT_CHECK_ALL_TARGET` | `dmlfmt-check` | Name of the aggregate check target. |

---

## Portable Demo & End-to-End Test Script

[tools/test-cmake-integration.sh](../../tools/test-cmake-integration.sh) recreates a temporary multi-device Simics CMake workspace (without committing generated project files into the repository) and tests `doc/format/dmlfmt.cmake` end-to-end assuming `simics`/`project-setup`, `dmlc`, `cmake`, `git`, and `dmlfmt` are in `PATH`:

```bash
# Run full automated demo + verification suite
./tools/test-cmake-integration.sh

# Or create and keep the demo workspace in a custom folder without running tests
./tools/test-cmake-integration.sh --workdir /tmp/dmlfmt-demo --setup-only
```
