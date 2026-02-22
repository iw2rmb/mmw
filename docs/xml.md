# Native Confluence Converter: Current State

Related docs:
- `README.md`
- `roadmap/xml.md`
- `roadmap/macro.md`
- `design/xml.md`
- `design/macro.md`
- `design/rest.md`
- `research/high.md`
- `specs/README.md`
- `specs/xml.md`

## Implemented

Completed roadmap phase:
- Phase 1: Library Skeleton and Contracts
- Phase 2: Shared IR, Normalization, and Renderer
- Phase 3: Storage Format Parser
- Phase 4: ADF Parser
- Phase 5: Conversion Orchestrator
- Phase 6: Test Fixtures and Quality Gates

Implemented packages and files:
- `pkg/confcvt/convert.go`
- `pkg/confcvt/metadata/metadata.go`
- `pkg/confcvt/errors.go`
- `pkg/confcvt/model/contract.go`
- `pkg/confcvt/model/ir.go`
- `pkg/confcvt/convert_test.go`
- `pkg/confcvt/fixtures_test.go`
- `pkg/confcvt/model/ir_test.go`
- `pkg/confcvt/normalize/normalize.go`
- `pkg/confcvt/normalize/headings.go`
- `pkg/confcvt/normalize/lists.go`
- `pkg/confcvt/normalize/links.go`
- `pkg/confcvt/normalize/tables.go`
- `pkg/confcvt/normalize/normalize_test.go`
- `pkg/confcvt/render/markdown/renderer.go`
- `pkg/confcvt/render/markdown/blocks.go`
- `pkg/confcvt/render/markdown/inlines.go`
- `pkg/confcvt/render/markdown/renderer_test.go`
- `pkg/confcvt/sanitize/text.go`
- `pkg/confcvt/parser/storage/parser.go`
- `pkg/confcvt/parser/storage/macros.go`
- `pkg/confcvt/parser/storage/resources.go`
- `pkg/confcvt/parser/storage/parser_test.go`
- `pkg/confcvt/parser/storage/macros_test.go`
- `pkg/confcvt/parser/storage/resources_test.go`
- `pkg/confcvt/parser/adf/parser.go`
- `pkg/confcvt/parser/adf/nodes.go`
- `pkg/confcvt/parser/adf/marks.go`
- `pkg/confcvt/parser/adf/parser_test.go`
- `pkg/confcvt/parser/adf/nodes_test.go`
- `pkg/confcvt/parser/adf/marks_test.go`
- `pkg/confcvt/parser/adf/parity_test.go`
- `.github/workflows/ci.yml`
- `testdata/storage/*.xml`
- `testdata/adf/*.json`
- `testdata/golden/*.md`

## Public API Available Today

- `confcvt.Convert(ctx, req)` validates request format/body, routes format parser, applies normalization, renders markdown, and returns `model.ConvertResult`.
- Shared IR model is available in `pkg/confcvt/model` for parser/renderer integration.
- Internal markdown renderer `render/markdown.Render(doc)` is implemented and deterministic.
- Inline emphasis boundary spacing is normalized so glued `strong`/`em` markers are separated from adjacent token text for stable markdown rendering.
- Empty inline formatting markers (`strong`, `em`, `code`) are dropped when their rendered payload is whitespace-only, so empty wrappers do not emit marker-only artifacts like `****`.
- Markdown escaping now treats underscores contextually:
  - plain text escapes `_` only when it can act as an emphasis delimiter (`_wrapped_`), and keeps identifier underscores unchanged (`user_id`)
  - inline code keeps raw code text (except backtick escaping), so markdown metacharacters like `*`, `_`, `[`, `]` are not escaped inside code spans
- Internal normalizer `normalize.Normalize(doc, opts)` is implemented for heading ids, lists, links, and tables.
- Internal storage parser `parser/storage.ParseStorage(input)` is implemented and returns shared IR with warnings.
- Internal ADF parser `parser/adf.ParseADF(input)` is implemented and returns shared IR with warnings.
- Storage macros/resources support includes:
  - `ac:task-list`, `ac:link`, `ac:image`, `ac:layout`, `ac:placeholder`
  - structured macro support for `code`, `info`, `note`, `warning`, `status`, `expand`, `details`, `anchor`, `section`, `column`, `localtabgroup`, `localtab`, `multiexcerpt`, `htmlcomment`, `toc`, `children`, `jira`, `plantumlrender`, `gliffy`
  - unwrap handling for nested `ac:rich-text-body`, `ac:plain-text-body`, `ac:parameter`, `ac:inline-comment-marker`
  - `ri:url`, `ri:attachment`, `ri:page`, `ri:user`
  - unsupported `ac:*` macros outside explicitly handled names fallback to `BlockRawHTML`/`InlineRaw` with warnings
  - macro rendering policy:
    - `code` -> fenced code block, with optional title paragraph
    - `info`/`note`/`warning` -> block quote with deterministic header and parsed body
    - `status` -> deterministic inline code token (`status:<title> [<colour>]`)
    - `expand`/`details` -> deterministic title paragraph + parsed rich body
    - `anchor` -> deterministic marker form (`{#id}`)
    - `section`/`column`/`localtabgroup`/`multiexcerpt`/`htmlcomment` -> container flattening of parsed body blocks
    - `localtab` -> deterministic tab title paragraph (`Tab: <title>`) plus parsed body blocks
    - `toc`/`children` -> deterministic visible marker paragraphs/code tokens with sorted normalized params
    - `jira` -> deterministic link rendering via pseudo URL (`jira://<key>` or `jira://jql?...`)
    - `plantumlrender` -> deterministic `plantuml` fenced code block sourced from plain/rich macro body, optional title paragraph
    - `gliffy` -> deterministic visible marker paragraph/code token (`Gliffy diagram`)
- ADF parser supports:
  - `paragraph`, `heading`, `bulletList`, `orderedList`, `listItem`, `taskList`, `taskItem`
  - `codeBlock`, `blockquote`, `rule`, `table`, `tableRow`, `tableCell`, `tableHeader`
  - marks: `link`, `strong`, `em`, `code`
  - unsupported ADF nodes and marks recorded in `IRDocument.Warnings` with deterministic fallback nodes
- Metadata passthrough supported:
  - `Title`
  - `Breadcrumbs`
  - `Author`
  - `Date` (from RFC3339 `DateISO8601`)
  - `Labels`
- Typed validation errors supported:
  - `ErrInvalidFormat`
  - `ErrMissingStorageBody`
  - `ErrMissingADFBody`
  - `ErrInvalidADFJSON` (used when ADF parsing fails in `Convert`)
  - `ErrInvalidStorageXML` (used when storage parsing fails in `Convert`)
  - `ErrDateParse`

## Phase 6 Additions

- Fixture corpus added for minimal/medium/complex scenarios:
  - `headings_links`
  - `tasks_tables_anchors`
  - `macros_mixed_marks`
- Golden markdown snapshots are now stored in `testdata/golden`.
- End-to-end fixture tests now verify:
  - storage and ADF parity
  - deterministic output on repeated runs
  - selected metadata fields (`Title`, `Date`, `Labels`)
- CI quality gate now runs:
  - `go test ./... -count=1`
  - `git diff --exit-code`
- Storage macro phase fixture corpus added:
  - `macro_phase6_core`
  - `macro_phase6_layout`
  - `macro_phase6_integration`
  - `macro_phase6_mixed`
- Macro fixture quality gates now verify:
  - storage-only golden parity and deterministic reruns
  - zero markdown leakage of wrapper tags (`ac:structured-macro`, `ac:rich-text-body`, `ac:parameter`, `ac:plain-text-body`)
  - zero `unsupported_storage_macro` warnings for supported macro fixtures

## Testdocs Runner

- Batch runner for local `testdocs` corpus added:
  - `testdocs/run_mmw.sh`
  - `testdocs/.tools/mmw_batch/main.go`
- Runner behavior:
  - Processes all `testdocs/<page_id>/` folders with `content.json` + `body.storage.xml`, or only provided page IDs.
  - Uses `confcvt.Convert` with `storage` format and writes outputs to `testdocs/out/*.md` (or `MMW_OUT_DIR`).
  - Applies body-source fallbacks (`body.storage.xml`, `content.json` storage/export values) with XML-only normalization (entity decoding + bare-ampersand sanitization), without HTML parser fallback.
- Automated test coverage:
  - `testdocs/.tools/mmw_batch/main_test.go` validates full corpus conversion into temp output, deterministic reruns, and no wrapper leakage in generated markdown.

## Macro Coverage Plan Status

- Comprehensive required macro handling inventory and contracts are documented in `design/macro.md`.
- Phased implementation plan is documented in `roadmap/macro.md`.
- `roadmap/macro.md` Phase 1 is implemented:
  - structured macro parsing now uses explicit dispatcher entrypoints with normalized payload extraction (`ac:name`, `ac:parameter`, `ac:rich-text-body`, `ac:plain-text-body`)
  - `unsupported_storage_macro` warnings are emitted through isolated unsupported structured macro fallback paths
- `roadmap/macro.md` Phase 2 is implemented:
  - nested wrappers `ac:rich-text-body`, `ac:plain-text-body`, `ac:parameter`, and `ac:inline-comment-marker` are unwrapped and parsed as normal content
  - `ri:user` targets are resolved deterministically (`user://...`) for `ac:link` parsing
- `roadmap/macro.md` Phase 3 is implemented:
  - structured macro handlers added for `code`, `info`, `note`, `warning`, `status`, `expand`, `details`, and `anchor`
  - supported Phase 3 macros no longer emit `unsupported_storage_macro` warnings or raw structured-macro fallback wrappers
- `roadmap/macro.md` Phase 4 is implemented:
  - structured macro handlers added for `section`, `column`, `localtabgroup`, `localtab`, `multiexcerpt`, and `htmlcomment`
  - supported Phase 4 macros no longer emit `unsupported_storage_macro` warnings or raw structured-macro fallback wrappers
- `roadmap/macro.md` Phase 5 is implemented:
  - structured macro handlers added for `toc`, `children`, `jira`, `plantumlrender`, and `gliffy`
  - supported Phase 5 macros no longer emit `unsupported_storage_macro` warnings or raw structured-macro fallback wrappers
- `roadmap/macro.md` Phase 6 is implemented:
  - macro-focused storage fixture corpus and goldens added for core, container/layout, integration, and mixed page scenarios
  - fixture tests enforce deterministic markdown, zero wrapper leakage, and zero `unsupported_storage_macro` warnings for supported macros
  - batch runner corpus validation is automated with deterministic and wrapper-leak checks across all `testdocs` pages
