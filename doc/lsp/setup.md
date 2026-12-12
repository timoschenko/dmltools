# Installation & Editor Setup

This guide explains how to install `dmlsp` and configure it in Neovim, VS Code, and Zed.

---

## 1. Installing `dmlsp`

Choose one of the following installation methods, then verify that `dmlsp` is available on your `PATH`.

### Via `go install`

With Go installed:

```bash
go install github.com/timoschenko/dmltools/cmd/dmlsp@latest
```

Make sure `$(go env GOPATH)/bin` is in your `PATH`.

### Prebuilt Binaries

While `dmlsp` is in preview, precompiled binaries (`linux_amd64`) are included
in the `dmltools-debug` archive on the
[GitHub Releases](https://github.com/timoschenko/dmltools/releases) page.
Extract `dmlsp` and place it in a directory on your `PATH`.

### Building from Source

Clone the repository and build `dmlsp` using GNU Make (for build prerequisites,
see [BUILD.md](../../BUILD.md)):

```bash
make release
```

Copy `build/bin/dmlsp` to a directory on your `PATH` or reference its full path in your editor configuration.

### Verifying Installation

Run:

```bash
dmlsp --version
```

You should see the installed version and license details printed to standard output.

---

## 2. Editor Configuration

### Neovim

First, ensure Neovim recognizes `.dml` files with the `dml` filetype
by adding the following to your `init.lua` __(`~/.config/nvim/init.lua`)__:

```lua
vim.filetype.add({
  extension = {
    dml = "dml",
  },
})
```

Then configure `dmlsp` using one of the options below depending on your Neovim version or plugin setup.

#### Neovim 0.11+ (`vim.lsp.config`)

```lua
vim.lsp.config("dmlsp", {
  cmd = { "dmlsp" },
  filetypes = { "dml" },
  root_markers = { ".git" },
  single_file_support = true,
})

vim.lsp.enable("dmlsp")
```

#### Neovim 0.10 (`vim.lsp.start` Autocmd)

```lua
vim.api.nvim_create_autocmd("FileType", {
  pattern = "dml",
  callback = function(args)
    vim.lsp.start({
      name = "dmlsp",
      cmd = { "dmlsp" },
      root_dir = vim.fs.root(args.buf, { ".git" }) or vim.fn.getcwd(),
    })
  end,
})
```

#### Using `nvim-lspconfig`

```lua
local lspconfig = require("lspconfig")
local configs = require("lspconfig.configs")

if not configs.dmlsp then
  configs.dmlsp = {
    default_config = {
      cmd = { "dmlsp" },
      filetypes = { "dml" },
      root_dir = lspconfig.util.find_git_ancestor,
      single_file_support = true,
    },
  }
end

lspconfig.dmlsp.setup({})
```

---

### VS Code

The official VS Code extension lives under `plugin/vscode/` and bundles prebuilt `dmlsp` binaries for Linux (`x64`, `arm64`), macOS (`x64`, `arm64`), and Windows (`x64`).

1. **Install the extension:**
   - Download `dml-vscode-extension_<version>.vsix` from [GitHub Releases](https://github.com/timoschenko/dmltools/releases) (or build it locally with `make package-vscode-plugin`).
   - Install via CLI or the Extensions view (**Install from VSIX...**):

```bash
code --install-extension dml-vscode-extension_<version>.vsix
```

2. **`dmlsp` binary resolution:** By default, the extension uses the bundled `dmlsp` binary for your platform (falling back to `dmlsp` on `PATH`). To use a custom local `dmlsp` build, set `"dml.server.path"` in VS Code `settings.json`:

```json
{
  "dml.server.path": "/path/to/dmltools/build/bin/dmlsp"
}
```

> **Alternative (Generic LSP Client):** If you prefer to manage `dmlsp` manually without installing the official extension, you can connect any generic `stdio` LSP client (such as `glspc`) with `"files.associations": { "*.dml": "dml" }`, `"glspc.serverPath": "dmlsp"`, and `"glspc.languageId": "dml"`.

---

### Zed

TBD

---

## 3. Server Configuration (`include`, `define` & `format`)

`dmlsp` accepts per-file wildcard configuration under the `"dmlsp"` settings key via:
- `initializationOptions` (`{ "dmlsp": { ... } }`),
- `workspace/didChangeConfiguration` (`{ "dmlsp": { ... } }`), or
- `workspace/configuration` pull (section `"dmlsp"`) when the client supports `workspace.configuration` and initial settings are omitted.

### Configuration Schema

See [`config.schema.json`](config.schema.json) for the formal JSON Schema (Draft 2020-12).

```json
{
  "dmlsp": {
    "include": {
      "*": ["/path/to/simics/dml"],
      "common/*": [
        "/path/that/unlocks/only/for/files/in/common",
        "and/some/more"
      ]
    },
    "define": {
      "pci*": {
        "pcie_version": "6p1",
        "use_common": true,
        "lanes": 16,
        "deprecated_flag": null
      }
    },
    "format": {
      "enable": true,
      "lineLength": 99,
      "fast": false
    }
  }
}
```

#### Rules & Precedence

- **Wildcard Matching** (gitignore-style globs against workspace-relative POSIX paths):
  - Patterns **without `/`** (such as `"*"` or `"pci*"`) match any file basename anywhere in the workspace (and out-of-workspace files).
  - Patterns **with `/`** (such as `"common/*"` or `"common/**"`) are anchored to `workspaceRoot`, with `*` matching a single path segment and `**` matching recursively.
- **`include` (`-I`)**:
  - Relative include directories are resolved against `workspaceRoot`; absolute paths are used as-is.
  - Matching patterns are merged from global/less-specific to more-specific (deduplicated).
  - Import search order for each file: importing file's directory -> matching `include` directories -> `workspaceRoot` (checking `<dir>/1.4/<import>` then `<dir>/<import>`).
- **`define` (`-D`)**:
  - Values may be DML literals (`bool`, integer, float, string) or `null` (which undefines an inherited define from a less-specific pattern).
  - Matching patterns are merged with more-specific overriding less-specific.
  - Note: `define` entries are currently validated and exposed via the `pkg/lsp` configuration API; `#if` / `#else` compile-time evaluation in diagnostics and navigation is planned for a follow-up.
- **`format`** (global formatting settings for `textDocument/formatting`):
  - `enable` (`boolean`, default `false`): Opt-in toggle for LSP whole-document formatting.
  - `lineLength` (`integer >= 1`, default `99`): Maximum line length before wrapping.
  - `fast` (`boolean`, default `false`): Skips post-format re-parse and idempotency validation when `true`.
- **Atomic Validation**: Unknown keys or invalid patterns/values reject the entire configuration update, preserve the previous valid configuration, and report an error via `window/showMessage`.

### Editor Examples

- **Neovim (`vim.lsp.config`)**:
  ```lua
  vim.lsp.config("dmlsp", {
    cmd = { "dmlsp" },
    filetypes = { "dml" },
    root_markers = { ".git" },
    settings = {
      dmlsp = {
        include = {
          ["*"] = { "/path/to/simics/dml" },
          ["common/*"] = { "extra/include" },
        },
        format = {
          enable = true,
          lineLength = 99,
        },
      },
    },
  })
  ```
- **VS Code (Official DML extension `settings.json`)**:
  ```json
  {
    "dmlsp.include": {
      "*": ["/path/to/simics/dml"],
      "common/*": ["extra/include"]
    },
    "dmlsp.format.enable": true,
    "dmlsp.format.lineLength": 99
  }
  ```
- **VS Code (`glspc`)**:
  ```json
  "glspc.initializationOptions": {
    "dmlsp": {
      "include": {
        "*": ["/path/to/simics/dml"]
      },
      "format": {
        "enable": true
      }
    }
  }
  ```

---

## 4. Troubleshooting & Debug Logging

If diagnostics or Go to Definition do not behave as expected,
enable verbose logging and write logs to a file by passing `--verbose`
and `--log-file` in your editor's `dmlsp` command arguments.

### Example Arguments

- **Neovim**:
  ```lua
  cmd = { "dmlsp", "--verbose", "--log-file", "/tmp/dmlsp.log" }
  ```
- **VS Code (Official DML extension)**:
  ```json
  "dml.server.args": ["--verbose", "--log-file", "/tmp/dmlsp.log"]
  ```
- **VS Code (`glspc`)**:
  ```json
  "glspc.serverArgs": ["--verbose", "--log-file", "/tmp/dmlsp.log"]
  ```
- **Zed**:
  ```json
  "arguments": ["--verbose", "--log-file", "/tmp/dmlsp.log"]
  ```

You can then inspect the server logs in real time:

```bash
tail -f /tmp/dmlsp.log
```

Logs include client initialization details, the detected workspace root URI,
document open/edit/save/close events, and code navigation lookup coordinates.
