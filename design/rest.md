# Storage XML Remaining Coverage Design (Markdown-Visible Only)

Related docs:
- `design/xml.md`
- `design/macro.md`
- `docs/xml.md`
- `roadmap/xml.md`
- `specs/xml.md`

## Goal

Cover remaining `specs/xml.md` areas only when they produce visible markdown output.

Target:
- deterministic markdown output
- no raw Confluence XML leakage for supported constructs
- no HTML fallback for semantics that do not render in markdown

## Scope

In scope:
- Text-effect semantics with markdown-native representation (`strikethrough`).
- Missing `ri:*` resource kinds (`ri:blog-post`, `ri:shortcut`, `ri:space`, `ri:content-entity`).
- `at:*` template declarations and variable references.
- `ac:layout` section-type semantics.
- `ac:placeholder` type semantics.
- Markdown-visible handling contract for merged tables and rich image attributes.

Out of scope:
- Atlassian API calls.
- Reverse conversion from markdown back to storage XML.
- Visual parity with Confluence renderer for layout geometry.
- Preserving semantics that do not have markdown-visible representation (for example: text color, font size, paragraph alignment, image spacing attributes).

## Current Gaps

The current implementation supports core blocks, links/images, task lists, and a defined macro set, but it still drops or downgrades several storage constructs from `specs/xml.md`.

Missing or downgraded coverage:
- Text-effect metadata is mostly flattened to plain text except strong/em/code.
- Only `ri:url`, `ri:attachment`, `ri:page`, `ri:user` resolve to deterministic targets.
- `at:*` nodes are not represented.
- `ac:layout-section ac:type` is ignored during flattening.
- `ac:placeholder ac:type` is ignored.
- Table spans are flattened, so merged-cell semantics are lost.
- Extra image attributes are parsed but not emitted in markdown output.

## Design

### 1) Text Effects (Markdown-Visible)

Parser changes:
- Extend inline parsing for markdown-visible strikethrough:
  - `s`
  - `del`
  - `span` with `text-decoration: line-through`
- Keep non-markdown-visible styles dropped (underline/sub/sup/color/small/big/alignment).

IR changes:
- Add inline kind:
  - `InlineStrike`

Renderer changes:
- Render `InlineStrike` as `~~...~~`.

### 2) `ri:*` Resource Coverage Completion

Parser changes in resource resolver:
- Add support for:
  - `ri:blog-post`
  - `ri:shortcut`
  - `ri:space`
  - `ri:content-entity`

Target URL mapping contract:
- `ri:blog-post` -> `blog://<space>/<posting-day>/<title-or-id>`
- `ri:shortcut` -> `shortcut://<key>/<parameter>`
- `ri:space` -> `space://<space-key>`
- `ri:content-entity` -> `content://<content-id>`

Label contract:
- Use explicit title/key/id when present.
- Fallback labels: `blog-post`, `shortcut`, `space`, `content`.

### 3) Template Variables (`at:*`)

Parser changes:
- Parse and preserve:
  - `at:declarations`
  - `at:string`
  - `at:textarea`
  - `at:list` + `at:option`
  - `at:var`

IR changes:
- Add document-level template declarations:
  - `TemplateDecls []IRTemplateDecl` on `IRDocument`.
- Add inline kind:
  - `InlineTemplateVar` with variable name and type metadata.

Renderer changes:
- Render variable use as deterministic token:
  - `{{MyText}}`
- Do not render declaration blocks in markdown body.

### 4) Page Layout Semantics

Parser changes:
- Preserve `ac:layout-section` order and `ac:type`.
- Preserve per-section cell boundaries.

IR changes:
- Add block kind:
  - `BlockLayout`
- Add structures:
  - `IRLayoutSection{Type string, Cells [][]IRBlock}`

Renderer changes:
- Render layout as deterministic markdown-visible structure:
  - Section marker paragraph with section type.
  - Cell markers and cell content in source order.
- Marker format:
  - `Layout section: <type>`
  - `Layout cell <n>:`

This keeps layout metadata visible and deterministic without emitting raw Confluence wrappers.

### 5) Placeholders

Parser changes:
- Preserve `ac:placeholder` type attribute (`ac:type`) when present.

IR changes:
- Add optional placeholder type metadata on inline nodes.

Renderer changes:
- If type is absent: render current placeholder text behavior.
- If type is present: prefix deterministic marker inline:
  - `[placeholder:<type>] <text>`

### 6) Tables With Merged Cells

Renderer changes:
- Keep markdown table output only.
- For merged-cell tables, flatten to deterministic rectangular markdown table (current strategy).
- Do not emit HTML tables.

Rationale:
- merged-cell geometry is not markdown-visible in standard table syntax.
- flattened output remains deterministic and readable.

### 7) Image Attributes

Parser changes:
- Keep current full `ac:*` attribute capture.

Renderer changes:
- Render markdown image only: `![alt](src)`.
- Ignore non-markdown-visible attributes in markdown output.

## Fallback and Warning Policy

- Unsupported `ac:*` structured macros continue to use existing fallback path with `unsupported_storage_macro`.
- Unknown layout section type emits `unknown_layout_type`.
- Invalid template declaration nodes emit `invalid_template_declaration`.

Warnings must be deterministic and include source path as in current warning model.

## File-Level Blast Radius

Primary files:
- `pkg/confcvt/model/ir.go`
- `pkg/confcvt/parser/storage/parser.go`
- `pkg/confcvt/parser/storage/resources.go`
- `pkg/confcvt/normalize/tables.go`
- `pkg/confcvt/render/markdown/inlines.go`
- `pkg/confcvt/render/markdown/blocks.go`

Tests:
- `pkg/confcvt/parser/storage/parser_test.go`
- `pkg/confcvt/parser/storage/resources_test.go`
- `pkg/confcvt/render/markdown/renderer_test.go`
- `pkg/confcvt/fixtures_test.go`
- New fixtures in `testdata/storage/*.xml` and `testdata/golden/*.md` for template/layout/span/resource cases.

## Acceptance Criteria

- Every pattern listed in `specs/xml.md` under:
  - Text effects
  - Links/resources (`ri:*`)
  - Images attributes
  - Tables with merged cells
  - Page layouts
  - Template variables (`at:*`)
  - Instructional placeholders
  has deterministic markdown-visible handling with parser coverage and golden tests.
- No supported construct leaks raw wrapper XML (`ac:*`, `ri:*`, `at:*`) into markdown.
- Existing deterministic guarantees remain: repeated conversions produce byte-identical markdown.

## Implementation Sequence

1. Extend IR and parser for markdown-visible text effects + placeholders.
2. Complete `ri:*` resolver coverage.
3. Add template-variable parsing and rendering contract.
4. Add layout section/cell semantic rendering.
5. Keep merged tables flattened in markdown and document this policy in tests.
6. Keep image rendering markdown-only and document dropped attributes in tests.
7. Expand fixture corpus and golden tests.
