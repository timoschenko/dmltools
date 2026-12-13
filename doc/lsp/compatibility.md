# LSP API Compatibility & Limitations

This document provides the **Language Server Protocol (LSP 3.17)**
compatibility matrix for `dmlsp`, listing all supported LSP commands,
their specific limitations, and unsupported LSP commands.

---

## 1. Protocol Overview

| Property | Value |
| :--- | :--- |
| **LSP Specification** | 3.17 |
| **Transport** | JSON-RPC 2.0 over `stdin` / `stdout` |
| **Position Encoding** | `utf-16` (UTF-16 code units, including full surrogate-pair support) |
| **Document Sync Mode** | Incremental (`openClose: true`, `change: 2`, `save: {}`) |

---

## 2. Supported LSP API Commands

| Method | Direction | Type | Support Level | Summary |
| :--- | :--- | :--- | :--- | :--- |
| `initialize` | Client -> Server | Request | Supported (with limitations) | Negotiates capabilities, sets primary workspace root, and parses `initializationOptions.dmlsp`. |
| `initialized` | Client -> Server | Notification | Supported | Completes initialization handshake and pulls `dmlsp` settings via `workspace/configuration` when applicable. |
| `shutdown` | Client -> Server | Request | Supported | Transitions server to shut-down state prior to `exit`. |
| `exit` | Client -> Server | Notification | Supported | Terminates server process (`0` after `shutdown`, `1` otherwise). |
| `workspace/didChangeConfiguration` | Client -> Server | Notification | Supported (with limitations) | Atomically applies pushed `"dmlsp"` settings or pulls section `"dmlsp"` via `workspace/configuration`. |
| `workspace/configuration` | Server -> Client | Request | Supported | Pulls `"dmlsp"` configuration when client supports `workspace.configuration`. |
| `client/registerCapability` | Server -> Client | Request | Supported | Dynamically registers `textDocument/formatting` when `dmlsp.format.enable` is `true` and the client supports dynamic registration. |
| `client/unregisterCapability` | Server -> Client | Request | Supported | Dynamically unregisters `textDocument/formatting` when `dmlsp.format.enable` becomes `false`. |
| `window/showMessage` | Server -> Client | Notification | Supported | Reports invalid `"dmlsp"` configuration payloads (`MessageType.Error`). |
| `textDocument/didOpen` | Client -> Server | Notification | Supported | Registers in-memory buffer and runs immediate push diagnostics (for non-pull clients). |
| `textDocument/didChange` | Client -> Server | Notification | Supported (with limitations) | Applies incremental or full edits and schedules debounced push diagnostics (for non-pull clients). |
| `textDocument/didSave` | Client -> Server | Notification | Supported (with limitations) | Updates buffer if text is provided and runs immediate push diagnostics (for non-pull clients). |
| `textDocument/didClose` | Client -> Server | Notification | Supported (with limitations) | Clears push diagnostics (for non-pull clients) and drops the in-memory buffer. |
| `textDocument/diagnostic` | Client -> Server | Request | Supported (with limitations) | Pulls syntax errors and DML 1.2 `EUNIMPL` warnings (`full` or `unchanged` via `resultId`). |
| `textDocument/publishDiagnostics` | Server -> Client | Notification | Supported (with limitations) | Pushes syntax errors and DML 1.2 `EUNIMPL` warnings when the client does not advertise `textDocument.diagnostic`. |
| `textDocument/declaration` | Client -> Server | Request | Supported (with limitations) | Resolves root-most abstract/default declarations and forward/extern declarations. |
| `textDocument/definition` | Client -> Server | Request | Supported (with limitations) | Resolves symbols, hierarchies, composite fields, templates, `in each`, and `import` paths. |
| `textDocument/typeDefinition` | Client -> Server | Request | Supported (with limitations) | Resolves explicit types, `sequence(T)`, `typeof`, and object-applied templates. |
| `textDocument/implementation` | Client -> Server | Request | Supported (with limitations) | Resolves transitive template implementers, member overrides, and `implement` blocks. |
| `textDocument/references` | Client -> Server | Request | Supported (with limitations) | Finds all workspace/file references and template member families. |
| `textDocument/documentSymbol` | Client -> Server | Request | Supported (with limitations) | Computes hierarchical document symbol tree for outline and breadcrumbs. |
| `textDocument/completion` | Client -> Server | Request | Supported (with limitations) | Provides context-aware DML 1.4 autocomplete with eager signatures and documentation. |
| `textDocument/semanticTokens/full` | Client -> Server | Request | Supported (with limitations) | Computes semantic highlighting tokens for an entire document. |
| `textDocument/semanticTokens/range` | Client -> Server | Request | Supported (with limitations) | Computes semantic highlighting tokens overlapping a requested range. |
| `textDocument/formatting` | Client -> Server | Request | Supported (with limitations) | Formats an entire DML 1.4 document when `dmlsp.format.enable` is `true`. |

---

### Detailed Behavior & Limitations

#### Lifecycle

- **`initialize`** *(Request, Client -> Server)*
  - **Behavior**: Records client info, determines the workspace root, reads optional `initializationOptions.dmlsp` (`include` and `define` per-file wildcard rules), transitions the server to the initialized state, and advertises:
    - `positionEncoding`: `"utf-16"`
    - `textDocumentSync`: `{ openClose: true, change: 2 (Incremental), save: {} }`
    - `declarationProvider`: `true`
    - `definitionProvider`: `true`
    - `typeDefinitionProvider`: `true`
    - `implementationProvider`: `true`
    - `referencesProvider`: `true`
    - `documentSymbolProvider`: `true`
    - `completionProvider`: `{ triggerCharacters: [".", ">", "\"", "/"] }`
    - `documentFormattingProvider`: `true` *(when the client does not advertise `textDocument.formatting.dynamicRegistration`; omitted when dynamic registration is supported)*
    - `semanticTokensProvider`: `{ legend: { tokenTypes: [...], tokenModifiers: [...] }, full: true, range: true }`
    - `diagnosticProvider`: `{ interFileDependencies: false, workspaceDiagnostics: false }`
  - **Limitations**:
    - **Single Workspace Root**: Only `workspaceFolders[0].uri` (or `rootUri` if `workspaceFolders` is empty) is used as the workspace root for `import` path lookup. Additional folders in multi-root workspaces are ignored.
    - **Single Initialization**: Calling `initialize` more than once returns an `already initialized` error.

- **`initialized`** *(Notification, Client -> Server)*
  - **Behavior**: Logs completion of the initialization handshake, reports any deferred `initializationOptions` validation error via `window/showMessage`, pulls section `"dmlsp"` via `workspace/configuration` if the client advertised `capabilities.workspace.configuration` and no initial config was set, and dynamically registers `textDocument/formatting` via `client/registerCapability` when `dmlsp.format.enable` is `true` and dynamic registration is supported.
  - **Limitations**: Dynamic capability registration is used only for `textDocument/formatting`.

- **`workspace/didChangeConfiguration`** *(Notification, Client -> Server)*
  - **Behavior**: When `settings` contains a `"dmlsp"` object, validates and applies it atomically (including synchronizing dynamic `textDocument/formatting` registration when `dmlsp.format.enable` changes); on validation errors (such as unknown keys or malformed globs/options), keeps the previous valid configuration and notifies the client via `window/showMessage`. When `settings` is `null` or `{}` and the client supports `workspace/configuration`, pulls section `"dmlsp"` instead.
  - **Limitations**: Does not re-publish diagnostics for already-open files on config change (configured `define` values are not yet evaluated in `#if` diagnostics).

- **`shutdown`** *(Request, Client -> Server)*
  - **Behavior**: Transitions the server to the shut-down state so the subsequent `exit` notification exits cleanly.
  - **Limitations**: Calling `shutdown` before `initialize` returns a `server not initialized` error.

- **`exit`** *(Notification, Client -> Server)*
  - **Behavior**: Closes the JSON-RPC connection and terminates the process with exit code `0` if `shutdown` was previously received, or exit code `1` if `exit` was sent without a prior `shutdown`.
  - **Limitations**: None.

---

#### Document Synchronization

- **`textDocument/didOpen`** *(Notification, Client -> Server)*
  - **Behavior**: Stores the opened document content in the server's in-memory overlay (taking precedence over the on-disk file) and immediately publishes syntax diagnostics unless the client advertised `capabilities.textDocument.diagnostic`.
  - **Limitations**: None.

- **`textDocument/didChange`** *(Notification, Client -> Server)*
  - **Behavior**: Supports both incremental range-based edits (`range` + `text`) and full-document replacements (`text`). Invalidates stale cached state for the modified file and schedules syntax diagnostics after a **150 ms** debounce delay unless the client advertised `capabilities.textDocument.diagnostic`.
  - **Limitations**: The 150 ms debounce interval is fixed and cannot be customized via client settings.

- **`textDocument/didSave`** *(Notification, Client -> Server)*
  - **Behavior**: Cancels any pending diagnostic debounce timer, refreshes the in-memory buffer if `params.text` is included in the notification, and immediately publishes diagnostics unless the client advertised `capabilities.textDocument.diagnostic`.
  - **Limitations**: Does not instruct the client to always include full text on save (`save.includeText` is omitted).

- **`textDocument/didClose`** *(Notification, Client -> Server)*
  - **Behavior**: Cancels any pending diagnostic debounce timer, publishes an empty diagnostics list (`[]`) to clear editor markers when using push diagnostics, and removes the file from the in-memory overlay so subsequent cross-file lookups and pull diagnostic requests read from disk.
  - **Limitations**: Because push diagnostics are cleared on close, syntax errors in closed files do not persist in push-only Problems panels (though `textDocument/diagnostic` can still query unopened files on disk).

---

#### Diagnostics

- **`textDocument/diagnostic`** *(Request, Client -> Server)*
  - **Behavior**: Serves pull-based diagnostics on demand for open editor buffers and unopened on-disk `.dml` files, returning parser and lexical errors (`Severity: Error`, `Source: "dml"`) and DML version compatibility warnings (`Severity: Warning`, `Code: "EUNIMPL"`, `Source: "dml"`). Returns a `RelatedFullDocumentDiagnosticReport` (`kind: "full"`) containing a content-hash `resultId` and `items`, or a `RelatedUnchangedDocumentDiagnosticReport` (`kind: "unchanged"`) when `params.previousResultId` matches the current document hash.
  - **Limitations**:
    - **Syntax Only & DML 1.4 Target**: Same syntax-only, `dml 1.2;` `EUNIMPL`, no import validation, and opaque C block limitations as `textDocument/publishDiagnostics`.
    - **No Related Documents or Workspace Pulls**: `relatedDocuments` is omitted (`interFileDependencies: false`) and `workspace/diagnostic` is unsupported (`workspaceDiagnostics: false`).
    - **Unopened Missing Files**: Requesting diagnostics for an unopened path that does not exist on disk returns an error.

- **`textDocument/publishDiagnostics`** *(Notification, Server -> Client)*
  - **Behavior**: Pushes parser and lexical errors (`Severity: Error`, `Source: "dml"`) and DML version compatibility warnings (`Severity: Warning`, `Code: "EUNIMPL"`, `Source: "dml"` for non-1.4 version headers such as `dml 1.2;`). Automatically suppressed when the client advertises `capabilities.textDocument.diagnostic` during `initialize` to prevent duplicate diagnostics in pull-capable editors.
  - **Limitations**:
    - **Syntax Only**: Reports grammar and lexical errors only; does not perform semantic analysis (such as type checking, undeclared symbol detection, or duplicate definition checks).
    - **DML 1.4 Target**: Files starting with `dml 1.2;` emit an `EUNIMPL` warning and skip further parsing of the file body.
    - **No Import Validation**: Unresolved or missing `import` file paths do not generate diagnostic errors or warnings.
    - **Opaque C Blocks**: Embedded C code inside `header %{ ... %}` and `footer %{ ... %}` blocks is not parsed or checked for C syntax errors.

---

#### Language Features

- **`textDocument/definition`** *(Request, Client -> Server)*
  - **Behavior**: Resolves DML identifiers, dotted/arrow member chains (`a.b.c`, `p->f`), composite `struct`/`union`/`layout`/`bitfields` fields, designated initializers (`{ .f = v }`), hierarchy keywords (`this`, `parent`, `dev`, `default()`), `template` references (`is ...`), scoped `in each` members, and `import "..."` targets across open buffers, imported files, and sibling-imported compilation-unit files. Returns `Location[]` (`null` when unresolved).
  - **Limitations**:
    - **Import Search Scope**: Searches the importing file's directory, matching configured `dmlsp.include` directories, and the primary workspace root (plus their `1.4/` subdirectories).
    - **Embedded C Blocks**: Symbols defined inside `header %{ ... %}` and `footer %{ ... %}` C blocks are not indexed.
    - **DML 1.2 Fallback**: Files with a `dml 1.2;` header return `null`.
    - **Files with Syntax Errors**: When a buffer contains syntax errors, resolution falls back to best-effort partial parse and line-based chain extraction, so symbols after a parse failure may not resolve.

- **`textDocument/declaration`** *(Request, Client -> Server)*
  - **Behavior**: Resolves root-most abstract (`shared method`, untyped/typed `param`) or `default` declarations in the template inheritance hierarchy, as well as forward/`extern` declarations for `struct`/`typedef`/`extern` symbols. Falls back to `textDocument/definition` when no distinct base/forward declaration exists. Returns `Location[]` (`null` when unresolved).
  - **Limitations**:
    - **DML 1.2 Fallback & Embedded C Blocks**: Same scope and syntax-error limitations as `textDocument/definition`.

- **`textDocument/typeDefinition`** *(Request, Client -> Server)*
  - **Behavior**: Resolves variable, parameter, typed `param`, `extern`, composite field, `after h -> (arg)` hook binding, `each` loop, `sequence(T)`, and `typeof(...)` types to `typedef`, `struct`, `union`, inline composite (`layout`/`bitfields`), or `template` locations; resolves DML objects (`bank`, `register`, `field`, `this`, `parent`, `dev`) to their applied templates. Returns `Location[]` (`null` for built-in primitive types or unresolved symbols).
  - **Limitations**:
    - **Built-in Types**: C/DML primitive types (`int`, `uint32`, `bool`, `size_t`, etc.) have no user source location and return `null`.
    - **DML 1.2 Fallback & Embedded C Blocks**: Same scope and syntax-error limitations as `textDocument/definition`.

- **`textDocument/implementation`** *(Request, Client -> Server)*
  - **Behavior**: Scans `.dml` files in the workspace on demand (respecting `.gitignore` and open buffers) to resolve: (1) `template`s -> transitive sub-templates, matching objects (`is`, body `is ...;`, `device`), and `in each` blocks; (2) template `method`s/`param`s -> overrides across transitive implementers; and (3) `interface <name>` -> matching `implement <name>` blocks. Returns `Location[]` (`null` when none found).
  - **Limitations**:
    - **Workspace & Import Scope**: Only searches `.dml` files under `workspaceRoot`, open editor buffers, and their transitive imports.
    - **DML 1.2 Fallback**: Files declaring `dml 1.2;` are skipped.

- **`textDocument/references`** *(Request, Client -> Server)*
  - **Behavior**: Finds all references across the current file (fast path for lexical method/block locals) or `.gitignore`-filtered workspace compilation unit(s). Groups template `method`/`param` declarations and overrides into one reference family, supports `import "..."` references, and honors `context.includeDeclaration`. Returns `Location[]` (`null` when none found).
  - **Limitations**:
    - **Workspace & Import Scope**: Same workspace discovery scope as `textDocument/implementation`; symbols inside `header %{ ... %}` / `footer %{ ... %}` C blocks are not indexed.
    - **DML 1.2 Fallback**: Files declaring `dml 1.2;` return `null`.

- **`textDocument/documentSymbol`** *(Request, Client -> Server)*
  - **Behavior**: Returns a hierarchical `DocumentSymbol[]` outline representing `device`, `template`, objects (`bank`, `register`, `field`, `group`, `port`, `connect`, `implement`, `interface`, `attribute`, `event`, `subdevice`), `in each` blocks, `method`s, `param`s, `session`/`saved` variables, `hook`s, `constant`s, `loggroup`s, `typedef`s (with nested composite struct/union/layout/bitfields members), and `extern`s. `#if` and `#else` branches are flattened into the enclosing parent.
  - **Limitations**:
    - **Methods Are Leaves**: Method input/output parameters and method-local variables are omitted from the document symbol tree to keep the outline clean.
    - **DML 1.2 Fallback**: Files with a `dml 1.2;` header return an empty symbol list (`[]`).
    - **Files with Syntax Errors**: When a buffer contains syntax errors, symbol extraction performs a best-effort traversal of the partial AST, returning symbols up to the unparseable region.

- **`textDocument/completion`** *(Request, Client -> Server)*
  - **Behavior**: Returns a `CompletionList` (`isIncomplete: false`) with plain-text single-line `TextEdit` items, eager `detail` signatures/types, and cleaned `plaintext` `documentation` from doc comments and inline object descriptions. Handles member chains (`.` and `->`), template references, `import` paths, designated struct/layout initializers, `param`/`method`/object overrides, `implement` interfaces, `log` kinds/groups, `bitorder`/`provisional`, types, scoped symbols, `-D` defines, and context-valid DML 1.4 keywords across direct/transitive imports and compilation-unit siblings.
  - **Limitations**:
    - **No `completionItem/resolve`**: All `detail` and `documentation` fields are populated eagerly in `textDocument/completion`; `completionItem/resolve` remains unsupported.
    - **Plain-Text Only**: Completion items use `InsertTextFormat.PlainText` without snippet tabstops or automatic parenthesis insertion.
    - **DML 1.2 & Embedded C Blocks**: Files declaring `dml 1.2;`, comments, `%{ ... %}` C blocks, character literals, and non-import string literals return an empty item list.
    - **Compile-Time `#if` Branches**: Configured `-D` defines are suggested in expression contexts, but `#if` / `#else` branches are not conditionally pruned when collecting completion candidates.

- **`textDocument/semanticTokens/full`** & **`textDocument/semanticTokens/range`** *(Requests, Client -> Server)*
  - **Behavior**: Returns UTF-16 delta-encoded `SemanticTokens` for the full document or overlapping `Range` using a hybrid lexer-baseline and local AST/symbol pass (`18` token types, `6` token modifiers). Multi-line comments are split per line with trailing horizontal whitespace stripped.
  - **Limitations**:
    - **Same-File Resolution Only**: Does not follow cross-file `import` statements; symbols defined only in imported files rely on syntactic call/member heuristics (`function` for bare calls, `method` for member calls, `property` for member accesses) or remain untokenized for bare identifiers.
    - **No Delta Updates**: `textDocument/semanticTokens/full/delta` is not implemented (`resultId` is omitted).
    - **Embedded C Blocks**: `C_CODE_BLOCK` regions (`%{ ... %}`) are left untokenized.
    - **DML 1.2 Fallback**: Documents with a `dml 1.2;` header use lexer-baseline tokens only.
    - **Files with Syntax Errors**: Unparsed regions fall back cleanly to lexer-baseline tokens (`keyword`, `modifier`, `comment`, `string`, `number`, `operator`, built-in types).

- **`textDocument/formatting`** *(Request, Client -> Server)*
  - **Behavior**: Formats the entire document using `pkg/printer` (the same engine as `dmlfmt`) when `dmlsp.format.enable` is `true`, honoring `dmlsp.format.lineLength` (default `99`), `dmlsp.format.fast` (default `false`, running post-format re-parse + idempotency safety validation), and `FormattingOptions.tabSize` (> 0, defaulting to `4`). Emits a single whole-document `TextEdit` from `(0, 0)` to EOF when changes occur, or `null` when unchanged.
  - **Limitations**:
    - **Opt-In by Default**: `dmlsp.format.enable` defaults to `false`; while disabled, requests return `null` (and capability is unregistered when dynamic registration is supported).
    - **Whole-Document Only**: Range formatting (`textDocument/rangeFormatting`) and on-type formatting (`textDocument/onTypeFormatting`) are not supported yet.
    - **`insertSpaces: false` Unsupported**: `dmlfmt` / `pkg/printer` always indents with spaces; `options.insertSpaces: false` is ignored.
    - **Syntax Errors & DML 1.2**: Documents with syntax errors, `dml 1.2;` headers (`EUNIMPL`), or empty contents return `null` silently without edits. Internal formatter panics or `FFORMAT` safety-check failures return a JSON-RPC error.

---

## 3. Unsupported LSP API Commands

Any LSP 3.17 request or notification not listed in Section 2 is **unsupported** (`dmlsp` does not advertise capabilities for these features and returns method-not-found or empty responses if invoked).

### Formatting

| Method | Direction | Notes |
| :--- | :--- | :--- |
| `textDocument/rangeFormatting` | Client -> Server | Unsupported in `dmlsp`. |
| `textDocument/onTypeFormatting` | Client -> Server | Unsupported in `dmlsp`. |

### Coding Assistance & Intelligence

| Method | Direction | Notes |
| :--- | :--- | :--- |
| `textDocument/hover` | Client -> Server | Unsupported (no hover documentation or type tooltips). |
| `completionItem/resolve` | Client -> Server | Unsupported (`detail` and `documentation` are returned eagerly in `textDocument/completion`). |
| `textDocument/signatureHelp` | Client -> Server | Unsupported (no parameter hints while typing method calls). |
| `textDocument/inlayHint` | Client -> Server | Unsupported. |
| `inlayHint/resolve` | Client -> Server | Unsupported. |
| `textDocument/inlineValue` | Client -> Server | Unsupported. |
| `textDocument/moniker` | Client -> Server | Unsupported. |

### Symbols & Document Outline

| Method | Direction | Notes |
| :--- | :--- | :--- |
| `workspace/symbol` | Client -> Server | Unsupported (no workspace-wide symbol search). |
| `workspaceSymbol/resolve` | Client -> Server | Unsupported. |

### Refactoring & Code Actions

| Method | Direction | Notes |
| :--- | :--- | :--- |
| `textDocument/rename` | Client -> Server | Unsupported (no symbol renaming). |
| `textDocument/prepareRename` | Client -> Server | Unsupported. |
| `textDocument/codeAction` | Client -> Server | Unsupported (no quick fixes or refactorings). |
| `codeAction/resolve` | Client -> Server | Unsupported. |
| `textDocument/codeLens` | Client -> Server | Unsupported. |
| `codeLens/resolve` | Client -> Server | Unsupported. |

### Highlighting, Folding & Selection

| Method | Direction | Notes |
| :--- | :--- | :--- |
| `textDocument/documentHighlight` | Client -> Server | Unsupported. |
| `textDocument/semanticTokens/full/delta` | Client -> Server | Unsupported (use `textDocument/semanticTokens/full` or `textDocument/semanticTokens/range`). |
| `textDocument/foldingRange` | Client -> Server | Unsupported (folding relies on editor indentation/grammar). |
| `textDocument/selectionRange` | Client -> Server | Unsupported. |
| `textDocument/linkedEditingRange` | Client -> Server | Unsupported. |
| `textDocument/documentLink` | Client -> Server | Unsupported (use `textDocument/definition` on `import` statements instead). |
| `documentLink/resolve` | Client -> Server | Unsupported. |
| `textDocument/documentColor` | Client -> Server | Unsupported. |
| `textDocument/colorPresentation` | Client -> Server | Unsupported. |

### Call & Type Hierarchy

| Method | Direction | Notes |
| :--- | :--- | :--- |
| `textDocument/prepareCallHierarchy` | Client -> Server | Unsupported. |
| `callHierarchy/incomingCalls` | Client -> Server | Unsupported. |
| `callHierarchy/outgoingCalls` | Client -> Server | Unsupported. |
| `textDocument/prepareTypeHierarchy` | Client -> Server | Unsupported. |
| `typeHierarchy/supertypes` | Client -> Server | Unsupported. |
| `typeHierarchy/subtypes` | Client -> Server | Unsupported. |

### Pull Diagnostics

| Method | Direction | Notes |
| :--- | :--- | :--- |
| `workspace/diagnostic` | Client -> Server | Unsupported (`workspaceDiagnostics: false`; use per-document `textDocument/diagnostic`). |

### Document Sync (Will-Save)

| Method | Direction | Notes |
| :--- | :--- | :--- |
| `textDocument/willSave` | Client -> Server | Unsupported. |
| `textDocument/willSaveWaitUntil` | Client -> Server | Unsupported. |

### Workspace & File Operations

| Method | Direction | Notes |
| :--- | :--- | :--- |
| `workspace/didChangeWorkspaceFolders` | Client -> Server | Unsupported (restart server or reopen workspace to change workspace root). |
| `workspace/didChangeWatchedFiles` | Client -> Server | Unsupported. |
| `workspace/executeCommand` | Client -> Server | Unsupported. |
| `workspace/applyEdit` | Server -> Client | Unsupported. |
| `workspace/willCreateFiles` | Client -> Server | Unsupported. |
| `workspace/didCreateFiles` | Client -> Server | Unsupported. |
| `workspace/willRenameFiles` | Client -> Server | Unsupported. |
| `workspace/didRenameFiles` | Client -> Server | Unsupported. |
| `workspace/willDeleteFiles` | Client -> Server | Unsupported. |
| `workspace/didDeleteFiles` | Client -> Server | Unsupported. |
