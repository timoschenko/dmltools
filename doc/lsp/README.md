# DML Language Server (`dmlsp`)

`dmlsp` is the Language Server Protocol (LSP) server for Device Modeling Language.
It provides IDE and editor integrations with real-time syntax feedback, semantic highlighting, and code navigation.

---

## Overview

`dmlsp` runs as a background process managed by your code editor or IDE and
communicates using the **Language Server Protocol (LSP 3.17)**
over **JSON-RPC 2.0** via standard I/O (`stdin`/`stdout`).

### Key Capabilities

- **Real-Time Syntax Diagnostics**: Validates `.dml` files via LSP 3.17 pull diagnostics (`textDocument/diagnostic`, with `resultId`/`unchanged` caching across open buffers and unopened on-disk files) and push fallback (`textDocument/publishDiagnostics` for non-pull clients), reporting syntax errors and DML version warnings directly in your editor.
- **Code Completion**: Context-aware autocomplete (`textDocument/completion`) for member chains (`.` and `->`), templates (`is`, `in each`, `each`, `sequence`), `import` file paths, designated initializers (`{ .field = ... }`), `param`/`method`/object overrides, types, scoped symbols, `-D` defines, and DML 1.4 keywords, with eager signatures and doc-comment documentation.
- **Code Navigation**: Navigates across symbols, types, implementations, references, and files:
  - **Go to Definition** (`textDocument/definition`): `import` statements, `template`s (and multi-level inheritance), device object hierarchies, dotted/arrow member chains (including `this`, `parent`, `dev`, `default()`, and composite `struct`/`union`/`layout`/`bitfields` fields), scoped `in each` members, methods, parameters, variables, constants, hooks, loggroups, typedefs, and externs (across direct imports and sibling-imported compilation units)
  - **Go to Declaration** (`textDocument/declaration`): Navigates from overrides or usages to root-most `shared`/`default` template method/param declarations and forward/`extern` struct declarations, falling back to the definition when no separate declaration exists
  - **Go to Type Definition** (`textDocument/typeDefinition`): Navigates from variables, parameters, typed `param`s, `extern`s, `after` hook bindings, `each` loops, `sequence(T)`, and `typeof` expressions to their `typedef`/`struct`/`union`/composite/`template` definitions, and from DML objects (`bank`, `register`, `field`, `this`, `parent`, `dev`) to their applied templates
  - **Go to Implementation** (`textDocument/implementation`): Finds transitive sub-templates, matching objects (`is`, body `is ...;`, `device`), and `in each` blocks for templates; overrides across implementers for template methods/params; and `implement` blocks for `interface`s
  - **Find All References** (`textDocument/references`): Searches across workspace `.dml` files (respecting `.gitignore`), open buffers, and template member families with `includeDeclaration` support
- **Semantic Tokens Highlighting**: Computes semantic tokens for full files (`textDocument/semanticTokens/full`) and viewport ranges (`textDocument/semanticTokens/range`) using a hybrid lexer-baseline and local AST/symbol pass that handles DML keywords used as identifiers, templates, objects, types, modifiers, and graceful fallback on syntax errors or `dml 1.2;` files.
- **Document Symbols (Outline & Breadcrumbs)**: Computes hierarchical document outlines (`textDocument/documentSymbol`) for DML files, organizing `device`, `template`, objects (`bank`, `register`, `field`, etc.), `in each` blocks, `method`s, `param`s, `session`/`saved` variables, `hook`s, `constant`s, `loggroup`s, `typedef`s (with nested composite struct/union/layout/bitfields members), and `extern`s.
- **Document Formatting**: Opt-in whole-document formatting (`textDocument/formatting` via `dmlsp.format.enable`) powered by the `dmlfmt` printer engine with configurable line length, `tabSize`, and post-format safety validation.
- **Live Editor Synchronization**: Tracks unsaved edits in memory (supporting incremental updates) while automatically falling back to on-disk files when resolving unopened imported files.

---

## Command-Line Usage

`dmlsp` is normally launched automatically by your editor's LSP client rather than run manually in a terminal.

```bash
dmlsp [options]
```

### Options

| Flag | Description |
| :--- | :--- |
| `--log-file <path>`, `--logfile <path>` | Write server logs to `<path>` instead of `stderr` (created or appended with `0600` permissions). |
| `-v`, `--verbose` | Enable verbose (`DEBUG`-level) logging. By default, logs at `INFO` level. |
| `-V`, `--version` | Print version, commit, build date, and license information and exit. |
| `-h`, `--help` | Print command usage information and exit. |

### Exit Codes

| Exit Code | Meaning |
| :--- | :--- |
| `0` | Clean shutdown (`shutdown` request received before `exit`), or `--help` / `--version` completed. |
| `1` | Unclean exit (`exit` notification received without a prior `shutdown` request), or startup/log-file error. |
| `2` | Invalid command-line flag or argument. |

---

## Documentation Guides

- [**Installation & Editor Setup**](setup.md): How to install `dmlsp` and configure it in Neovim, VS Code, and Zed.
- [**Configuration JSON Schema**](config.schema.json): JSON Schema (Draft 2020-12) for `"dmlsp"` `include` (`-I`) and `define` (`-D`) settings.
- [**Features & Navigation Guide**](features.md): Detailed examples of diagnostics, code navigation (definition, declaration, type definition, implementation, references), import path resolution, and user-visible limitations.
- [**LSP API Compatibility & Limitations**](compatibility.md): Complete reference of supported LSP 3.17 API commands, their limitations, and unsupported methods.
