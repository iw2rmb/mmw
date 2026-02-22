# Native Confluence Converter Design

Related docs:
- `README.md`
- `design/rest.md`
- `research/high.md`
- `specs/README.md`
- `specs/xml.md`

## Scope

This library is strictly a converter.

In scope:
- Parse native Confluence formats (`storage` XML/XHTML and ADF JSON).
- Convert content into programmatic output.

Out of scope:
- Atlassian API calls.
- Auth, retries, crawling pages/spaces.
- Filesystem/network side effects.

## Output Contract (Programmatic)

The conversion output is a struct, not a file.

```go
package model

import "time"

type Breadcrumb struct {
    Title string
    ID    string
}

type Author struct {
    DisplayName string
    AccountID   string
}

type ConvertResult struct {
    Markdown    string
    Title       string
    Breadcrumbs []Breadcrumb
    Author      Author
    Date        time.Time
    Labels      []string
}
```

Rules:
- `Markdown` is final rendered markdown.
- `Title`, `Breadcrumbs`, `Author`, `Date`, `Labels` are always returned as structured fields.
- If metadata is missing in source, fields are zero-value (`""`, empty slice, zero `time.Time`).

## Input Contracts

```go
package model

type Format string

const (
    FormatStorage Format = "storage"
    FormatADF     Format = "adf"
)

type ConvertRequest struct {
    Format      Format
    BodyStorage string
    BodyADFJSON []byte
    Title       string
    Breadcrumbs []Breadcrumb
    Author      Author
    DateISO8601 string
    Labels      []string
}
```

Rules:
- `FormatStorage` uses `BodyStorage`.
- `FormatADF` uses `BodyADFJSON`.
- Non-selected body field is ignored.
- Metadata fields are passthrough inputs for the output envelope.

## Pipeline

1. Validate request.
- Check `Format`.
- Check required body field for selected format.

2. Parse source format.
- Storage parser for XML/XHTML.
- ADF parser for JSON nodes/marks.

3. Normalize to shared IR.
- Convert source-specific nodes to one internal document model.

4. Apply conversion transforms.
- Resolve headings, lists, links, media, tables, macros, code blocks.
- Apply sanitization and escaping.

5. Render markdown.
- IR to markdown renderer emits deterministic markdown text.

6. Build `ConvertResult`.
- Attach markdown plus structured metadata (`Title`, `Breadcrumbs`, `Author`, `Date`, `Labels`).

## Code Reuse Between Formats

Design decision: split parsers, share everything downstream.

| Layer | Storage XML | ADF | Reuse expectation |
|---|---|---|---|
| Format parser | dedicated | dedicated | Low |
| IR model | shared | shared | High |
| Normalization helpers | shared | shared | High |
| Markdown renderer | shared | shared | High |
| Sanitization/escaping | shared | shared | High |
| Metadata envelope | shared | shared | High |

Reason:
- Syntax and node grammars differ strongly at ingest.
- Conversion semantics converge after normalization.

## Detailed Package Structure

```text
pkg/confcvt/
  convert.go                   # public Convert(ctx, req) entrypoint
  errors.go                    # typed validation/conversion errors
  model/
    contract.go                # ConvertRequest, ConvertResult, metadata structs
    ir.go                      # shared internal representation (IR) node types
  parser/
    storage/
      parser.go                # storage XML/XHTML -> IR
      macros.go                # ac:* handling
      resources.go             # ri:* handling
    adf/
      parser.go                # ADF JSON -> IR
      marks.go                 # marks to IR formatting nodes
      nodes.go                 # ADF node mapping
  normalize/
    normalize.go               # Normalize(doc, opts) pass orchestrator
    headings.go                # heading id/text normalization
    lists.go                   # ordered/unordered/task list normalization
    links.go                   # link normalization before rendering
    tables.go                  # table normalization (rowspan/colspan flattening)
  render/
    markdown/
      renderer.go              # IR -> markdown
      blocks.go                # block nodes rendering
      inlines.go               # inline nodes rendering
  sanitize/
    text.go                    # markdown escaping, whitespace normalization
  metadata/
    metadata.go                # metadata validation/parsing (date parsing, labels cleanup)
```

Public API boundary:
- Export only `pkg/confcvt` and `pkg/confcvt/model`.
- Keep parser/normalize/render internals replaceable without API break.

## Non-Goals and Guardrails

- No API client package in this library.
- No CLI inside the core conversion package.
- No direct disk writes from `Convert`.

## Acceptance Criteria

- Same semantic content converted from Storage and ADF yields equivalent markdown structure.
- `ConvertResult` always returns requested programmatic fields.
- Parser-specific bugs do not leak across formats because parser implementations are isolated.

## Phase 2 Implemented Rules

- IR now includes list/task controls (`Ordered`, `Start`, `Tight`, `Checked`) and table rows/cells with span metadata.
- Normalizer implemented with shared entrypoint:
  - heading level clamp and deterministic id generation with dedupe
  - list tightening and default task-state normalization
  - link target normalization (trim + anchor slug normalization)
  - table flattening for `rowspan`/`colspan` into rectangular rows
- Markdown renderer implemented with deterministic output and single trailing newline policy.

## Phase 3 Implemented Rules

- Storage parser implemented in `pkg/confcvt/parser/storage` with `xmlquery` backend and namespace-aware wrapping (`ac`, `ri`, `at`).
- Storage XML/XHTML to IR mapping implemented for headings, paragraphs, lists, task lists, links, images, code blocks, block quotes, tables, horizontal rules, layouts, and placeholders.
- Resource handlers implemented for:
  - `ri:url` -> direct URL
  - `ri:attachment` -> `attachment://<filename>` pseudo-URI
  - `ri:page` -> `page://<space>/<title>` pseudo-URI
- Unsupported `ac:*` macros produce explicit `BlockRawHTML` fallback nodes and warning entries in `IRDocument.Warnings`.
- Phase-3 parser tests now cover macro/resource paths and core storage fixtures.

## Phase 4 Implemented Rules

- ADF parser implemented in `pkg/confcvt/parser/adf` with JSON decode and root `doc` validation.
- ADF JSON to IR mapping implemented for:
  - blocks: paragraph, heading, ordered/bullet lists, list items, task list/items, code block, block quote, rule, table/row/cell/header
  - marks: link, strong, emphasis, code
- Unsupported ADF nodes produce explicit `BlockRawHTML` fallback blocks and warning entries in `IRDocument.Warnings`.
- Unsupported ADF marks preserve text, emit warning entries, and do not fail parsing.
- Phase-4 parser tests now cover node matrix, mark nesting order, and unknown-node/unknown-mark warning behavior.

## Phase 5 Implemented Rules

- `Convert` now routes request bodies through format-specific parsers:
  - storage: `parser/storage.ParseStorage`
  - ADF: `parser/adf.ParseADF`
- `Convert` now applies shared normalization and markdown rendering:
  - `normalize.Normalize`
  - `render/markdown.Render`
- `ConvertResult.Markdown` now contains deterministic rendered markdown for both formats.
- Parser failures are mapped to typed public errors:
  - storage parse failures -> `ErrInvalidStorageXML`
  - ADF parse failures -> `ErrInvalidADFJSON`
- Metadata handling moved into `pkg/confcvt/metadata/metadata.go` for reusable date parsing and defensive-copy envelope assembly.

## Phase 6 Implemented Rules

- Fixture corpus added under:
  - `testdata/storage`
  - `testdata/adf`
  - `testdata/golden`
- New fixture-driven end-to-end suite in `pkg/confcvt/fixtures_test.go` validates:
  - golden markdown equality
  - storage/adf semantic parity
  - deterministic output on repeated conversions
  - selected metadata passthrough checks (`Title`, `Date`, `Labels`)
- Deterministic CI quality gate added in `.github/workflows/ci.yml`:
  - `go test ./... -count=1`
  - `git diff --exit-code`

## Implementation Status

- Current implementation state is tracked in `docs/xml.md`.
- Phases 1-6 (`pkg/confcvt` skeleton/contracts/validation + IR/normalize/renderer + storage parser + ADF parser + conversion orchestrator + fixture corpus + deterministic CI gates) are implemented.
- Phase 7+ remain design targets and are tracked in `roadmap/xml.md`.
