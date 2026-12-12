# VS Code Extension for DML (`dmlsp`)

Visual Studio Code extension for **Device Modeling Language (DML)** powered by [`dmlsp`](https://github.com/timoschenko/dmltools).

The packaged `.vsix` bundles prebuilt `dmlsp` binaries for **Linux** (`x64`, `arm64`), **macOS** (`x64`, `arm64`), and **Windows** (`x64`) so it works out of the box without a separate `dmlsp` install.

## Features

- Real-time syntax diagnostics for `.dml` files
- Go to Definition, Declaration, Type Definition, Implementation, and Find All References
- Document symbols (outline & breadcrumbs)
- Semantic tokens highlighting (`textDocument/semanticTokens/full` and `range`)
- Opt-in whole-document formatting (`dmlsp.format.enable`)
- `DML: Restart Language Server` command (`dml.restartServer`)

## Installation

### From a Release `.vsix`

1. Download `dml-vscode-extension_<version>.vsix` from [GitHub Releases](https://github.com/timoschenko/dmltools/releases).
2. Install via CLI or VS Code UI (`Extensions: Install from VSIX...`):

```bash
code --install-extension dml-vscode-extension_<version>.vsix
```

## `dmlsp` Binary Resolution

When opening a `.dml` file, the extension resolves `dmlsp` in the following order:

1. **Explicit override (`dml.server.path`)** in VS Code settings (useful for testing custom/local `dmlsp` builds).
2. **Bundled binary** inside `bin/<platform>-<arch>/dmlsp` (or `dmlsp.exe` on Windows).
3. **`PATH` lookup** (`dmlsp` on the system `PATH`).

## Configuration (`settings.json`)

```json
{
  "dmlsp.include": {
    "*": ["/path/to/simics/dml"],
    "common/*": ["extra/include"]
  },
  "dmlsp.define": {
    "pci*": {
      "pcie_version": "6p1",
      "use_common": true
    }
  },
  "dmlsp.format.enable": true,
  "dmlsp.format.lineLength": 99,
  "dmlsp.format.fast": false
}
```

### Custom `dmlsp` Binary & Debug Logging

```json
{
  "dml.server.path": "/path/to/dmltools/build/bin/dmlsp",
  "dml.server.args": ["--verbose", "--log-file", "/tmp/dmlsp.log"],
  "dml.trace.server": "verbose"
}
```

## Building, Testing & Packaging

Prerequisites: Node.js 20+ and `npm`.

```bash
# Typecheck, run unit tests, and bundle dist/extension.js
make check

# Package a universal .vsix from a directory containing <platform>-<arch>/dmlsp[.exe]
make package BIN_DIR=/path/to/bin

# Or from the repository root (builds all 5 dmlsp targets and packages the .vsix):
make package-vscode-plugin
```

## License

This extension is licensed under the GNU General Public License v2.0 only — see [LICENSE](LICENSE).
