# Native Confluence Converter: Current State

Related docs:
- `README.md`
- `design/xml.md`
- `design/macro.md`
- `roadmap/xml.md`
- `roadmap/macro.md`
- `specs/xml.md`

## Conversion API and Contracts

| Feature | Supported | One-liner / implementation notes |
|---|---|---|
| Public entrypoint (`confcvt.Convert`) | Yes | Validates input, routes parser by `Format`, normalizes IR, renders markdown, and returns `model.ConvertResult`. |
| Input formats | Yes | `storage` (`body.storage`) and `adf` (`body.adf`) are supported. |
| Typed request errors | Yes | Returns `ErrInvalidFormat`, `ErrMissingStorageBody`, `ErrMissingADFBody`, `ErrInvalidStorageXML`, `ErrInvalidADFJSON`, `ErrDateParse`. |
| Context cancellation | Yes | `Convert` checks `ctx.Err()` before parsing. |
| Metadata passthrough | Yes | Preserves `Title`, `Breadcrumbs`, `Author`, `Labels`; parses RFC3339 `DateISO8601` into `Date`. |

## Storage XML Parser (`parser/storage`)

| Feature | Supported | One-liner / implementation notes |
|---|---|---|
| XML wrapping + namespaces | Yes | Storage body is wrapped in synthetic root with `ac`, `ri`, `at` namespaces before parse. |
| Named entity normalization | Yes | Non-XML named entities (for example `&rarr;`) are normalized before XML parse. |
| Block tags | Yes | Supports `h1..h6`, `p`, `ul`, `ol`, `blockquote`, `pre`/`code`, `table`, `hr`. |
| Inline tags | Yes | Supports `strong/b`, `em/i`, `code/tt`, `a`, `img`, `br`, plus generic inline container traversal (`span`, `u`, `sub`, `sup`, `small`, `big`, `s`, `del`). |
| Table parsing | Yes | Reads `thead/tbody/tfoot/tr/th/td`, keeps spans, then relies on normalizer for rectangular expansion. |
| Confluence task list | Yes | Supports `ac:task-list` + `ac:task` into task list IR (`BlockTaskItem` with checked state). |
| Confluence layout | Yes | Supports `ac:layout` + `ac:layout-section` + `ac:layout-cell` by flattening cell content in document order. |
| Confluence link/image | Yes | Supports `ac:link`/`ac:image`, including rich/plain link bodies and resource resolution. |
| Wrapper unwrapping | Yes | `ac:rich-text-body`, `ac:plain-text-body`, `ac:parameter`, `ac:inline-comment-marker`, `ac:placeholder` are unwrapped and parsed recursively. |
| `ri:*` resources | Yes | Supports `ri:url`, `ri:attachment`, `ri:page`, `ri:user` with deterministic pseudo-URLs (`attachment://`, `page://`, `user://`). |
| Unsupported `ac:*` node fallback | Partial | Unknown non-structured `ac:*` elements are emitted as raw XML (`BlockRawHTML`/`InlineRaw`). |

## Structured Macro Support (`ac:structured-macro`, `ac:macro`)

| Feature | Supported | One-liner / implementation notes |
|---|---|---|
| Dispatcher by `ac:name` | Yes | Macro payload (`name`, params, rich/plain body) is normalized first, then dispatched to explicit handlers. |
| Explicitly supported macro names | Yes | `code`, `info`, `note`, `warning`, `status`, `expand`, `details`, `anchor`, `section`, `column`, `localtabgroup`, `localtab`, `multiexcerpt`, `htmlcomment`, `toc`, `children`, `jira`, `plantumlrender`, `gliffy`. |
| Unsupported structured macro fallback | Yes | Unknown macro names render as raw XML and emit warning code `unsupported_storage_macro`. |
| Deterministic param handling | Yes | Macro params are normalized to lowercase; marker-like outputs use sorted key/value pairs. |

## ADF Parser (`parser/adf`)

| Feature | Supported | One-liner / implementation notes |
|---|---|---|
| ADF root/JSON validation | Yes | Requires root node type `doc`, rejects empty/trailing JSON payloads. |
| Block nodes | Yes | Supports `paragraph`, `heading`, `bulletList`, `orderedList`, `listItem`, `taskList`, `taskItem`, `codeBlock`, `blockquote`, `rule`, `table`, `tableRow`, `tableCell`, `tableHeader`. |
| Inline nodes | Yes | Supports `text` and `hardBreak`. |
| Marks | Yes | Supports `link`, `strong`, `em`, `code`. |
| Unsupported node behavior | Yes | Emits warning `adf_unsupported_node` and deterministic raw comment fallback nodes/inlines. |
| Unsupported mark behavior | Yes | Emits warning `adf_unsupported_mark`; known marks still applied in fixed order (`code` -> `em` -> `strong` -> `link`). |

## IR Normalization (`normalize`)

| Feature | Supported | One-liner / implementation notes |
|---|---|---|
| Heading normalization | Yes | Clamps heading level to 1..6, slugifies ids, and deduplicates (`-2`, `-3`, ...). |
| Link normalization | Yes | Trims targets, percent-encodes spaces, and slugifies `#fragment` anchors. |
| List normalization | Yes | Normalizes ordered list `start`, computes `tight`, and defaults task items to unchecked when absent. |
| Table normalization | Yes | Expands colspan/rowspan into a rectangular grid and fills missing cells deterministically. |
| Inline cleanup | Yes | Merges adjacent text nodes and trims outer whitespace around inline sequences. |

## Markdown Renderer (`render/markdown` + `sanitize`)

| Feature | Supported | One-liner / implementation notes |
|---|---|---|
| Block rendering | Yes | Renders headings, paragraphs, lists/tasks, blockquotes, code fences, tables, horizontal rules, images, and raw HTML blocks. |
| Inline rendering | Yes | Renders text, strong/emphasis, code spans, links, inline images, and raw inline fragments. |
| Table cell line breaks | Yes | Converts multiline table cell content to single-line markdown cells using `<br />`; non-table content keeps literal newlines. |
| Emphasis boundary spacing | Yes | Inserts boundary spaces where needed so adjacent emphasis markers do not glue to token text. |
| Empty inline marker suppression | Yes | Drops empty/whitespace-only `strong`, `em`, and `code` wrappers. |
| Markdown escaping | Yes | Escapes markdown symbols in text; underscore escaping is contextual to avoid mangling identifiers (`user_id`). |
| Code safety | Yes | Escapes backticks in code spans and escapes triple-fence sequences inside fenced code text. |
| Deterministic output framing | Yes | Produces stable markdown with a single trailing newline for non-empty output. |

## Tooling and Quality Gates

| Feature | Supported | One-liner / implementation notes |
|---|---|---|
| Fixture corpus and golden snapshots | Yes | Storage/ADF fixtures and markdown goldens are maintained under `testdata/`. |
| Parser/renderer/normalizer unit tests | Yes | Dedicated tests cover storage macros, resources, ADF nodes/marks, normalization, and rendering behavior. |
| End-to-end parity tests | Yes | Fixture tests assert storage-vs-ADF parity, deterministic reruns, and warning expectations. |
| Batch runner for local corpus | Yes | `testdocs/run_mmw.sh` and `testdocs/.tools/mmw_batch/main.go` convert real `testdocs` pages to markdown. |
| CI quality gate | Yes | CI runs `go test ./... -count=1` and verifies no generated diff. |

## Deliberate Non-Goals (Current Build)

| Feature area | Supported | One-liner / implementation notes |
|---|---|---|
| Rich visual-only formatting fidelity | No | Color, size, alignment, and similar non-markdown-visible semantics are intentionally not preserved. |
| Network/API crawling/auth flows | No | Package scope is local body conversion only (no Atlassian REST crawling/auth integration). |

## Macro Coverage Details (Merged)

This section consolidates detailed macro coverage directly in this XML current-state document.

### Structured Macros (`ac:structured-macro` / `ac:macro`)

| Macro (`ac:name`) | Supported | One-liner behavior | Implementation notes |
|---|---|---|---|
| `code` | Yes | Renders fenced code block from macro body; optional title becomes leading paragraph. | Plain body is preferred over rich body; `language` param maps to fence language. |
| `info` | Yes | Renders callout as blockquote with `Info` header and parsed body blocks. | Shares callout pipeline with `note`/`warning`; inline form prefixes body text. |
| `note` | Yes | Renders callout as blockquote with `Note` header and parsed body blocks. | Same handler family as `info`/`warning`. |
| `warning` | Yes | Renders callout as blockquote with `Warning` header and parsed body blocks. | Same handler family as `info`/`note`. |
| `status` | Yes | Renders deterministic inline code token: `<title>`. | Uses `title` default `status`; ignores `colour`/`color` in output. |
| `expand` | Yes | Renders `Expand: <title>` paragraph plus parsed macro body. | Uses macro body blocks; falls back to label when title is absent. |
| `details` | Yes | Renders `Details: <title>` paragraph plus parsed macro body. | Adds normalized `(id: ...)` suffix when `id` exists. |
| `anchor` | Yes | Renders deterministic anchor marker `{#id}`. | Reads `anchor`/`id`/unnamed/title params; inline mode emits marker text inline. |
| `section` | Yes | Container macro, body is flattened into normal block stream. | No wrapper text is emitted. |
| `column` | Yes | Container macro, body is flattened into normal block stream. | No wrapper text is emitted. |
| `localtabgroup` | Yes | Container macro, parses nested tab macros from body. | Wrapper is removed; nested `localtab` output is preserved. |
| `localtab` | Yes | Renders optional `Tab: <title>` paragraph plus parsed body blocks. | Inline mode prefixes body with `Tab`/`Tab: <title>`. |
| `multiexcerpt` | Yes | Container macro, body is flattened into normal block stream. | Macro params are parsed but wrapper is not rendered. |
| `htmlcomment` | Yes | Container macro, body is flattened into normal block stream. | Wrapper is removed; content remains deterministic markdown. |
| `toc` | Yes | Renders deterministic marker text `TOC` with normalized params. | Block mode paragraph marker, inline mode code token marker. |
| `children` | Yes | Renders deterministic marker text `Children` with normalized params. | Block mode paragraph marker, inline mode code token marker. |
| `jira` | Yes | Renders deterministic Jira link or marker from macro params. | `key` -> `jira://<key>`, `jql/jqlquery` -> `jira://jql?query=...`; otherwise code marker. |
| `plantumlrender` | Yes | Renders `plantuml` fenced code block from macro source with optional title paragraph. | Plain body takes precedence over rich body text extraction. |
| `gliffy` | Yes | Renders deterministic marker text `Gliffy diagram` with normalized params. | Block mode paragraph marker, inline mode code token marker. |

### Other Supported Confluence Macro-Like Storage Elements

| Storage element | Supported | One-liner behavior | Implementation notes |
|---|---|---|---|
| `ac:task-list` | Yes | Converts tasks into markdown task list items (`- [ ]` / `- [x]`). | `ac:task-status=complete` maps to checked state. |
| `ac:layout` | Yes | Flattens layout sections/cells into linear block order. | `ac:layout-section` and `ac:layout-cell` wrappers are not emitted. |
| `ac:link` | Yes | Converts to markdown link with resolved resource target and optional anchor fragment. | Supports plain-text and rich link bodies; resource fallback text is used when body is empty. |
| `ac:image` | Yes | Converts to markdown image with resolved source and alt text. | Resolves `ri:*` source and keeps `ac:*` attributes in IR attrs map. |
| `ac:placeholder` | Yes | Wrapper is removed and inner inline content is preserved. | Block context emits paragraph only when inline payload exists. |
| `ac:inline-comment-marker` | Yes | Wrapper is removed and inner inline content is preserved. | Designed to avoid editor-wrapper leakage in output. |

### Unsupported Macro Policy

| Case | Supported | One-liner behavior | Implementation notes |
|---|---|---|---|
| Unknown structured macro name | Partial | Falls back to raw XML output block/inline. | Emits warning code `unsupported_storage_macro` with deterministic node path. |
| Unknown non-structured `ac:*` element | Partial | Falls back to raw XML output block/inline. | No macro-specific warning is emitted for this path today. |
