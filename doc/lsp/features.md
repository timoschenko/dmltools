# DML Language Server Features

This guide describes the editing and navigation features provided by `dmlsp`
and how they behave in day-to-day DML development.

---

## 1. Real-Time Syntax Diagnostics

`dmlsp` validates DML source syntax and delivers diagnostics to your editor's Problems/Diagnostics view using either LSP 3.17 **pull diagnostics** (`textDocument/diagnostic`) or **push diagnostics** (`textDocument/publishDiagnostics`), depending on client capabilities.

### Pull Diagnostics (`textDocument/diagnostic`)

When your editor advertises `capabilities.textDocument.diagnostic` during initialization (such as VS Code and Neovim 0.10+), `dmlsp` switches to pull mode and suppresses automatic `textDocument/publishDiagnostics` pushes to avoid duplicate markers:

- **On-Demand & Unopened Files**: Serves diagnostics for both unsaved in-memory buffers and unopened `.dml` files on disk (automatically falling back to disk when a buffer is closed).
- **Content-Hash `resultId` Caching**: Returns a `RelatedFullDocumentDiagnosticReport` (`kind: "full"`) with a deterministic content-hash `resultId`, or a `RelatedUnchangedDocumentDiagnosticReport` (`kind: "unchanged"`) when `previousResultId` matches the current document contents.
- **Client-Controlled Debouncing & Cancellation**: Scheduling, debouncing, and request cancellation are handled natively by the editor client.

### Push Diagnostics Fallback (`textDocument/publishDiagnostics`)

For clients that do not advertise `capabilities.textDocument.diagnostic`, `dmlsp` pushes diagnostics automatically:

| Editor Action | Behavior |
| :--- | :--- |
| **Open file** | Validates the file immediately and publishes diagnostics. |
| **Edit file** | Debounces validation for **150 ms** after the last keystroke so rapid typing does not flood the editor with transient errors. |
| **Save file** | Cancels any pending debounce timer and validates immediately. |
| **Close file** | Clears diagnostics for the closed file in your editor. |

### Syntax & Lexical Errors

Syntax and tokenization errors are reported with `Error` severity (source: `dml`)
highlighting the offending token or position:

```dml
dml 1.4;
device my_device; // Valid

bank regs {
    register ctrl size 4 @ 0x00 // Missing ';' -> reported as an Error diagnostic
}
```

As soon as you fix the syntax error, the diagnostic clears automatically.

### DML 1.2 Version Warning (`EUNIMPL`)

`dmlsp` targets **DML 1.4**. Opening a file with an earlier language tag (such as `dml 1.2;`) produces a `Warning` diagnostic with code `EUNIMPL` on the version number:

```dml
dml 1.2; // Warning [EUNIMPL]: dml 1.2 syntax is not supported yet
device legacy_dev;
```

### Diagnostic Scope

`dmlsp` performs **syntax and lexical validation only**. It does not currently emit diagnostics for:
- Type mismatches, undeclared identifiers, or semantic errors checked by `dmlc`
- Unresolved `import` paths (missing imported files)
- C syntax or compiler errors inside `header %{ ... %}` and `footer %{ ... %}` blocks

---

## 2. Go to Definition

Triggering **Go to Definition** (`textDocument/definition`) in your editor resolves DML identifiers,
dotted and arrow member paths, composite fields, hierarchy keywords, templates, `in each` members,
and `import` statements across the current file, imported files, and sibling-imported files in the same compilation unit.

### Navigating `import` Statements

Placing the cursor anywhere on an `import` statement
jumps to line 1, column 1 of the imported file:

```dml
dml 1.4;
device my_device;

import "common/helpers.dml"; // Go to Definition opens common/helpers.dml
```

#### Import Search Path Order

`dmlsp` resolves imported file paths using the following precedence:

1. **`./` paths** (e.g., `import "./local.dml";`): Resolved strictly relative to the directory of the file containing the `import`.
2. **`../` paths** (e.g., `import "../shared.dml";`): Checked relative to the importing file's directory first; if not found, falls back to the search order below.
3. **Bare paths** (e.g., `import "dml-builtins.dml";` or `import "sub/defs.dml";`): Searched in order across the importing file's directory, per-file configured `dmlsp.include` directories (ordered from less-specific to more-specific matching wildcard rules), and the primary workspace root:
   - `<importing_file_dir>/1.4/<path>`
   - `<importing_file_dir>/<path>`
   - `<include_dir>/1.4/<path>` *(for each matching `dmlsp.include` directory)*
   - `<include_dir>/<path>`
   - `<workspace_root>/1.4/<path>`
   - `<workspace_root>/<path>`

### Templates & Template Inheritance (`template`, `is`)

You can jump to a template definition either from the template name itself
or from the `is` keyword in an `is <template>` clause:

```dml
dml 1.4;
device my_device;

template base_reg {
    param reset_val = 0;
}

template rw_reg is base_reg {
    param writable = true;
}

bank regs {
    register ctrl size 4 @ 0x00 is rw_reg { // Cursor on 'is' or 'rw_reg' -> template rw_reg
        method check() -> (int) {
            return reset_val; // Resolves through rw_reg -> template base_reg
        }
    }
}
```

Multi-level template inheritance and device-level templates (`is my_device_template;` at file top level) are both supported.

### Device Hierarchy, Dotted Chains & Keywords (`this`, `parent`, `dev`)

For dotted member chains, `dmlsp` resolves **up to the specific segment under your cursor**:

```dml
dml 1.4;
device my_device;

bank regs {
    register r1 size 4 @ 0x00 {
        field f1 @ [7:0];
        method inspect() {
            this.parent.r2; // Cursor on 'r2' -> register r2; on 'parent' -> bank regs
        }
    }
    register r2 size 4 @ 0x04 {
        field f2 @ [0];
    }
}

method top() {
    regs.r1.f1; // Cursor on 'regs' -> bank regs; on 'r1' -> register r1; on 'f1' -> field f1
    dev.regs;   // 'dev' resolves to device my_device
}
```

Supported hierarchy keywords:
- **`this`**: Resolves to the nearest enclosing object (`bank`, `register`, `field`, `group`, `template`, etc.).
- **`parent`**: Resolves to the enclosing object's parent (works both at the start of a chain and mid-chain like `this.parent.r2`).
- **`dev`**: Resolves to the top-level `device` declaration and its children or attached templates.

### Methods, Parameters & Named Return Values

Go to Definition resolves:
- Method calls (`compute(5);`) to the `method` declaration or definition.
- Input parameters (`int count`) and named output parameters (`-> (int out_val)`) used inside a method body back to their declaration in the method signature:

```dml
method compute(int count) -> (int out_val) {
    local int step = 1;
    out_val = count + step; // 'out_val', 'count', and 'step' all jump to their declarations
}
```

### Variables & Declarations

The following DML declarations are indexed and navigable within their lexical, object, and imported scopes:
- **Objects**: `device`, `bank`, `register`, `field`, `attribute`, `connect`, `event`, `group`, `implement`, `interface`, `port`, `subdevice`
- **Templates**: `template`
- **Methods & Parameters**: `method` declarations and definitions, method input parameters, and named return parameters
- **Parameters & Constants**: `param`, `constant`
- **Variables & State**: `local`, `session`, `saved`
- **Other Declarations**: `hook`, `loggroup`, `typedef`, `extern`, `extern typedef`

### Cross-File & Unsaved Buffer Resolution

`dmlsp` follows both direct and transitive `import` chains (with cycle detection so circular imports terminate cleanly), as well as sibling files that share an importing device compilation unit (for example, when `device.dml` imports both `defs.dml` and `impl.dml`), while keeping unrelated devices isolated.
- If a target file is **open in your editor**, `dmlsp` resolves definitions against your live, unsaved in-memory edits.
- If a target file is **not open**, `dmlsp` automatically reads it from disk.

### Composite Structs, Nested Block Scopes & `in each`

- **Composite Types & Designated Initializers**: Dotted/arrow chains and designated initializers (`s.field`, `p->field`, `{ .field = 1 }`) resolve member fields on `struct`, `union`, `layout`, and `bitfields` types, including `typedef` aliases and `typeof(...)` expressions.
- **Scoped `in each` Resolution**: Members and templates declared inside `in each <templates> { ... }` blocks resolve for objects matching those templates within the enclosing scope without leaking onto non-matching objects.
- **Lexical Block Scoping**: Local variables inside nested `{ ... }` blocks follow block-level lexical scoping rather than sharing a flat method scope.
- **`default()` Calls**: Jumping from `default(...)` inside an overriding method navigates to the overridden template method.

---

## 3. Go to Declaration, Type Definition, Implementation & References

### Go to Declaration (`textDocument/declaration`)

- **Template Methods & Parameters**: When invoked on an overriding method/param or a call/access site, jumps to the root-most abstract declaration (`shared method m();`, `param p;`, `param p : uint32;`) or `default` declaration in the template hierarchy.
- **Forward & `extern` Declarations**: Navigates from `struct` / `typedef` / `extern` definitions or usages to `extern` / forward declarations when present.
- **Fallback**: If no separate abstract/forward declaration exists (e.g., local variables, constants, standalone methods), falls back to the symbol's definition.

### Go to Type Definition (`textDocument/typeDefinition`)

- **Typed Declarations & Expressions**: Navigates from variables, method parameters/return values, typed `param`s, `extern`s, composite fields, `after h -> (arg)` hook bindings, `foreach`/`select` `each T` variables, `sequence(T)`, and `typeof(...)` expressions to the underlying `typedef`, `struct`, `union`, inline composite (`layout`/`bitfields`), or `template`. Built-in primitive types (`int`, `uint32`, `bool`, etc.) return no target.
- **DML Objects & Templates**: Triggering Go to Type Definition on a DML object (`bank`, `register`, `field`, etc., or `this`/`parent`/`dev`) navigates to all templates applied to that object.

### Go to Implementation (`textDocument/implementation`)

Discovers candidate `.dml` files on demand across the workspace (respecting `.gitignore` and open unsaved buffers) and resolves transitively:
- **Templates**: Navigating from a `template` declaration, `is <template>`, `in each <template>`, `sequence(<template>)`, or `each <template>` finds all sub-templates, objects (`is`, body `is ...;`, `device`), and `in each` blocks implementing that template.
- **Template Methods & Parameters**: Finds all overriding `method` and `param` definitions across transitive implementers of the owning template.
- **Interfaces**: Navigating from an `interface <name>` object finds all matching `implement <name> { ... }` blocks across the compilation unit.

### Find All References (`textDocument/references`)

- **Workspace-Wide & Lexical Fast Path**: Method/block-local variables and parameters are searched within the current file only; workspace-visible symbols, templates, objects, types, composite fields, and `import` paths are searched across `.gitignore`-filtered workspace `.dml` files and open buffers within the symbol's compilation unit(s).
- **Template Member Families**: Searching references on a template `method` or `param` (whether triggered on the base template declaration, an override, or a call/access site) groups the base declaration and all overrides into a single reference family.
- **`includeDeclaration`**: Includes declarations and overrides when `includeDeclaration` is `true`, and excludes them when `false`.

---

## 4. Semantic Tokens Highlighting

`dmlsp` advertises `semanticTokensProvider` (`full: true`, `range: true`) and serves both `textDocument/semanticTokens/full` and `textDocument/semanticTokens/range` requests (incremental `full/delta` is not supported).

Highlighting uses a two-stage hybrid pipeline:
1. **Lexer Baseline**: Classifies comments (splitting multi-line block comments per line), string/char literals, numeric literals, operators, qualifiers, and keywords from the token stream, ensuring incomplete buffers mid-edit and `dml 1.2;` files continue to highlight reliably.
2. **AST & Same-File Symbol Refinement**: Walks the parse tree with same-file symbol resolution to reclassify keywords used as identifiers (e.g., `size`, `data`, `register`), declaration/definition sites, local/object/template members, `this`/`parent`/`dev`, method/function calls, types, and `struct`/`layout`/`bitfields` members.

### Supported Token Types & Modifiers

| Semantic Token Type | DML Constructs |
| :--- | :--- |
| `comment` | Line comments (`// ...`) and block comments (`/* ... */`, per-line spans) |
| `keyword` | Control/declaration keywords, `#if`/`#else`/`#foreach`/`#select`, `true`/`false`/`NULL`/`undefined`, `log` kind, time unit (`s`, etc.) |
| `modifier` | Method/storage/type qualifiers (`inline`, `shared`, `independent`, `startup`, `memoized`, `throws`, `const`, `static`, `vect`, `signed`, `unsigned`, etc.) |
| `string` | String and character literals |
| `number` | Integer, hex, binary, and float literals |
| `operator` | Arithmetic, bitwise, logical, relational, assignment, ternary (`?`, `#?`), `->`, `@`, `...` |
| `interface` | `template` definitions and `is` / `in each` / `each` / `sequence()` template references |
| `class` | `device`, `subdevice`, `bank`, `group`, `port`, `connect`, `implement`, `interface`, `register`, `field`, `attribute`, `event` |
| `property` | `param`, `struct`/`union`/`layout`/`bitfields` fields, `.field` designated initializers, unresolved member accesses |
| `method` | `method` declarations/definitions, resolved method references, unresolved member calls (`obj.m()`) |
| `function` | `extern` functions and unresolved bare calls (`fn()`) |
| `parameter` | Method input/output parameters and `after h -> (x, y)` message bindings |
| `variable` | `local`, `session`, `saved`, `static`, loop (`for`/`foreach`/`select`), and array-index variables; `this`, `parent`, `dev` |
| `enumMember` | `constant` and `loggroup` declarations/references |
| `event` | `hook` declarations and references |
| `type` | Primitive C/DML types (`int`, `uint32`, `bool`, standalone `unsigned`/`signed`, etc.) and `typedef`s |
| `struct` | `struct`, `union`, `layout`, `bitfields` tags and aliases |
| `label` | `goto` labels |

Token modifiers emitted in bitmask form: `declaration`, `definition`, `readonly` (`constant` and `const`-qualified variables/parameters), `static` (`static`/`session`/`saved`), `abstract` (`shared method ...;`), and `defaultLibrary` (`this`, `parent`, `dev`, and built-in primitive types).

---

## 5. Document Symbols (Outline & Breadcrumbs)

`dmlsp` advertises `documentSymbolProvider: true` and serves `textDocument/documentSymbol` requests by emitting a hierarchical `DocumentSymbol` tree for editor Outline views, Quick Open / Go-to-Symbol (`@`), and Breadcrumbs.

### Structure & Hierarchy

- **Syntactic File Outline**:
  - `device <name>;` appears as a top-level symbol at its declaration range.
  - Top-level declarations (`template`, `bank`, `register`, `field`, `group`, `port`, `connect`, `implement`, `interface`, `attribute`, `event`, `subdevice`, `param`, `method`, `session`, `saved`, `hook`, `constant`, `loggroup`, `typedef`, `extern`) appear at the file root in source order.
  - Container constructs (`template`, DML objects, and `in each` blocks) recursively contain their nested member declarations.
  - `#if` / `#else` blocks (`toplevelIf` and `objectIf`) are flattened transparently, attaching declarations from both branches directly into the enclosing parent.
  - Methods are leaf symbols: method parameters and method-local variables are omitted to keep outlines concise and navigation-focused.
  - `typedef struct`, `typedef layout`, and `typedef bitfields` declarations recursively expose their member fields as children with field types.

### Symbol Kind & Detail Mapping

| DML Construct | LSP `SymbolKind` | Display `Detail` | Children |
| :--- | :--- | :--- | :--- |
| `device <name>;` | `Class` | `"device"` | None |
| `template <name> { ... }` | `Interface` | `"template"` | Template body declarations |
| `in each <templates> { ... }` | `Namespace` | `"in each"` | Block declarations |
| `bank`, `register`, `field`, `group`, `port`, `connect`, `implement`, `interface`, `attribute`, `event`, `subdevice` | `Class` | Object keyword (`"bank"`, `"register"`, `"field"`, etc.) | Object body declarations |
| `method <name>(...)` | `Method` | `"method"` | None (leaf symbol) |
| `param <name> ...;` | `Property` | `"param"` | Struct members (if typed with composite struct) |
| `session <cvar>;` | `Variable` / `Function` / `Struct` | `"session"` | Struct members (if struct-like) |
| `saved <cvar>;` | `Variable` / `Function` / `Struct` | `"saved"` | Struct members (if struct-like) |
| `hook(...) <name>;` | `Event` | `"hook"` | None |
| `constant <name> = ...;` | `Constant` | `"constant"` | None |
| `loggroup <name>;` | `EnumMember` | `"loggroup"` | None |
| `typedef <cdecl>;` (scalar) | `TypeParameter` | `"typedef"` | None |
| `typedef <cdecl>;` (composite) | `Struct` | `"typedef"` | Composite member fields |
| `extern typedef <cdecl>;` | `TypeParameter` / `Struct` | `"extern typedef"` | Composite member fields (if any) |
| `extern <cdecl>;` | `Function` / `Variable` / `Struct` | `"extern"` | Composite member fields (if any) |
| Composite member field | `Field` / `Struct` | Field type string (e.g. `uint32`, `int*`, `struct`) | Nested composite members (if any) |

---

## 6. Code Completion

`dmlsp` advertises `completionProvider` (`triggerCharacters: [".", ">", "\"", "/"]`) and serves `textDocument/completion` requests with plain-text `TextEdit` items, eager declaration signatures/types in `detail`, and cleaned doc-comment and inline object descriptions in `documentation`.

### Context-Aware Suggestions

- **Member Access (`.` and `->`)**: Suggests direct children, inherited template and `in each` members, implicit built-in object template members (`dml-builtins.dml`), `parent`, `dev.` members, `each T` loop variables, and `struct`/`union`/`layout`/`bitfields` fields (including through `typedef` aliases, pointers, arrays, `typeof(...)`, `cast(...)`, and method return values).
- **Templates & Interfaces**: Typing after `is`, inside `is (...)`, `in each ...`, `each ...`, or `sequence(...)` suggests visible `template` definitions while excluding self-inheritance and duplicates already listed in the clause; `implement ` suggests visible `interface` declarations.
- **Import Paths**: Inside `import "..."`, suggests `.dml` files and subdirectories along `dmlsp`'s import search path (`./`, `../`, bare paths, `1.4/` subdirectories, per-file `dmlsp.include` directories, and open unsaved buffers) with segment-level `TextEdit` replacements.
- **Designated Initializers**: Inside `{ .` or `{ .a = 1, .`, suggests remaining uninitialized fields of the target `struct`, `union`, `layout`, or `bitfields`.
- **Overrides & Directives**: Typing after `param `, `[qualifiers] method `, or `in <objectKind> ` suggests overridable/extendable declarations from inherited templates or matching objects; specialized contexts also complete `log` kinds (`info`, `warning`, `error`, `spec_viol`, `unimpl`, `critical`), `loggroup`s, `bitorder` (`be`, `le`), `provisional` features, and `dml 1.4`.
- **Types, Scoped Symbols & Keywords**: Suggests visible `typedef`/`struct`/`union` tags and built-in DML/C types in type positions, lexical locals (declared before the cursor) and parameters, enclosing object/inherited members, `this`/`parent`/`dev`/`default`, compilation-unit globals, configured `-D` defines, and context-valid DML 1.4 keywords (including `#`-prefixed directives).

### Suppression Rules

Completion intentionally returns no items inside comments (`//`, `/* ... */`), embedded C blocks (`%{ ... %}`), character literals, non-import string literals, float decimals (`123.`), ellipsis (`...`), `dml 1.2;` files, and fresh declaration-name slots (such as `template <name>`, `constant <name>`, or `local uint32 <name>`).

---

## 7. Document Formatting

`dmlsp` supports whole-document formatting via `textDocument/formatting` powered by the same `pkg/printer` formatting and safety-validation engine as `dmlfmt`.

### Enabling & Configuring Formatting

Document formatting is **opt-in** (`dmlsp.format.enable` defaults to `false`). Configure it under the `"dmlsp"` settings section:

```json
{
  "dmlsp": {
    "format": {
      "enable": true,
      "lineLength": 99,
      "fast": false
    }
  }
}
```

- **`enable`** (`boolean`, default `false`): Enables `textDocument/formatting`. When the editor supports `textDocument.formatting.dynamicRegistration`, `dmlsp` dynamically registers and unregisters `textDocument/formatting` as this setting changes; otherwise it advertises `documentFormattingProvider: true` statically and returns no edits while disabled.
- **`lineLength`** (`integer >= 1`, default `99`): Maximum line length before wrapping.
- **`fast`** (`boolean`, default `false`): Disables post-format re-parse and idempotency validation (`FFORMAT` safety check).

### `FormattingOptions` & Behavior

- **`tabSize`**: Honored when `> 0` (defaults to `4` spaces).
- **Trailing whitespace & final newline**: `dmlfmt` output always strips trailing whitespace and ends with a single newline, matching `trimTrailingWhitespace`, `insertFinalNewline`, and `trimFinalNewlines`.
- **`insertSpaces: false`**: Tab-based indentation is not yet supported by `dmlfmt` / `pkg/printer`; `dmlsp` always emits spaces.
- **Incremental / Partial Edits**: Returns minimal, non-overlapping, whole-line `TextEdit` hunks covering only changed regions when changes are needed, or `null` when already formatted.
- **Syntax Errors & DML 1.2**: Files with syntax errors, `dml 1.2;` headers, or empty contents return `null` silently (diagnostics already report those issues). Internal formatter panics or `FFORMAT` safety-check failures return an LSP error.

---

## 8. Known Limitations

- **Compile-Time Defines (`-D`) & `#if` Evaluation**: `dmlsp.define` entries are parsed, validated, and resolved via `pkg/lsp`, but `dmlsp` does not yet evaluate `#if` / `#else` preprocessor conditions using those defines; both branches continue to be indexed syntactically.
- **External Include Discovery Boundary**: Workspace-wide features (`textDocument/implementation`, `textDocument/references`) scan `.dml` files under `workspaceRoot` plus transitive imports discovered through configured `dmlsp.include` paths, rather than scanning every file inside external `-I` directories eagerly.
- **Embedded C Blocks (`%{ ... %}`)**: Symbols defined inside `header %{ ... %}` and `footer %{ ... %}` C blocks are not indexed for navigation and are left untokenized by semantic highlighting.
- **Same-File Scope for Semantic Tokens**: Semantic tokens resolve symbols and template inheritance within the current file only without following cross-file `import` statements; unresolved bare calls default to `function`, unresolved member calls to `method`, unresolved member accesses to `property`, and unresolved bare identifiers remain untokenized.
- **DML 1.2 Highlighting Fallback**: Files declaring `dml 1.2;` keep the lexer-baseline semantic tokens only without DML 1.4 AST refinement.
- **Buffers with Active Syntax Errors**: When a file currently contains syntax errors, navigation relies on a best-effort partial parse and line-based fallback, so symbols after the syntax error may fail to resolve until the error is fixed, while Semantic Tokens retain lexer-baseline tokens across broken regions.
