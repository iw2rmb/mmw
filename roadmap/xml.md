# Native Confluence Converter (Storage XML + ADF)

Scope: Implement a pure Go conversion library that accepts native Confluence content payloads and returns programmatic conversion output (`markdown`, `title`, `breadcrumbs`, `author`, `date`, `labels`) without any Atlassian API or filesystem side effects.

Documentation: `README.md`, `design/xml.md`, `specs/README.md`, `specs/xml.md`, `research/high.md`

Legend: [ ] todo, [x] done.

## Phase 1: Library Skeleton and Contracts
- [x] Create package skeleton and public contracts — lock API and prevent parser-first drift
  - Repository: `github.com/iw2rmb/mmw` (target implementation repo layout spec)
  - Component: `pkg/confcvt`, `pkg/confcvt/model`
  - Scope: Add contract files described in `design/xml.md` (`convert.go`, `errors.go`, `model/contract.go`, `model/ir.go`)
  - Snippets:
    ```go
    func Convert(ctx context.Context, req model.ConvertRequest) (model.ConvertResult, error)
    ```
    ```go
    type ConvertResult struct {
      Markdown string
      Title string
      Breadcrumbs []Breadcrumb
      Author Author
      Date time.Time
      Labels []string
    }
    ```
  - Tests: Contract unit tests for request validation and metadata passthrough — invalid format and missing body fail with typed errors

- [x] Add typed errors and validation matrix — make failure modes stable for callers
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/errors.go`, `pkg/confcvt/convert.go`
  - Scope: Define `ErrInvalidFormat`, `ErrMissingStorageBody`, `ErrMissingADFBody`, `ErrInvalidADFJSON`, `ErrInvalidStorageXML`, `ErrDateParse`
  - Snippets:
    ```go
    var ErrInvalidFormat = errors.New("invalid format")
    ```
  - Tests: Table-driven tests for all validation branches — each error is asserted with `errors.Is`

## Phase 2: Shared IR, Normalization, and Renderer
- [x] Implement shared IR node model — enforce maximum reuse after parser split
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/model/ir.go`
  - Scope: Define block/inline IR for headings, paragraphs, lists, task items, links, code blocks, images, tables, quotes, horizontal rules, raw HTML blocks
  - Snippets:
    ```go
    type BlockKind string
    const (
      BlockHeading BlockKind = "heading"
      BlockParagraph BlockKind = "paragraph"
    )
    ```
  - Tests: IR construction tests for complex nested lists/tables — canonical JSON snapshots for IR shape

- [x] Implement markdown renderer from IR — central reusable output path for both formats
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/render/markdown`
  - Scope: Create deterministic renderer with stable newline policy and escaping rules
  - Snippets:
    ```go
    func Render(doc model.IRDocument) (string, error)
    ```
  - Tests: Golden tests for headings/lists/links/tables/code blocks — markdown output exactly matches expected fixtures

- [x] Implement normalization passes — keep parsers thin and semantics centralized
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/normalize`, `pkg/confcvt/sanitize`
  - Scope: Add heading-id normalization, list tightening, table flattening (`rowspan`/`colspan`), link normalization, markdown escaping
  - Snippets:
    ```go
    func Normalize(doc *model.IRDocument, opts NormalizeOptions) error
    ```
  - Tests: Normalizer tests for edge cases from `specs/xml.md` (task lists, merged cells, anchor links) — idempotent output on repeated normalization

## Phase 3: Storage Format Parser
- [x] Implement Storage XML/XHTML parser to IR — deliver legacy/native coverage first
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/storage/parser.go`
  - Scope: Parse HTML/XML content and map to shared IR without rendering decisions
  - Snippets:
    ```go
    func ParseStorage(input string) (model.IRDocument, error)
    ```
  - Tests: Fixture tests from `specs/xml.md` patterns — each snippet parses without panic and maps to expected IR nodes

- [x] Implement Storage macro/resource handlers — isolate `ac:*` and `ri:*` semantics
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/storage/macros.go`, `pkg/confcvt/parser/storage/resources.go`
  - Scope: Handle tasks, links, images, page layouts, placeholders, resource identifiers; unsupported macros become explicit IR fallback nodes
  - Snippets:
    ```go
    func parseACLink(el *xmlquery.Node) (model.IRInline, error)
    ```
  - Tests: Macro-specific tests (task-list, link-body, image attributes, `ri:attachment`, `ri:url`) — unknown macros preserved as safe fallback text or HTML blocks

## Phase 4: ADF Parser
- [x] Implement ADF parser to IR — modern format parity via same downstream pipeline
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/adf/parser.go`, `pkg/confcvt/parser/adf/nodes.go`, `pkg/confcvt/parser/adf/marks.go`
  - Scope: Decode ADF JSON schema nodes/marks and map to same IR used by storage parser
  - Snippets:
    ```go
    func ParseADF(input []byte) (model.IRDocument, error)
    ```
  - Tests: Node/mark matrix tests (paragraph, heading, list, taskItem, codeBlock, table, link mark, emphasis marks) — equivalent semantic markdown vs storage fixtures where possible

- [x] Add unsupported ADF node strategy — prevent silent data loss
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/adf/parser.go`
  - Scope: Unsupported nodes produce typed warnings and fallback IR blocks
  - Snippets:
    ```go
    type Warning struct { Code string; Message string; Path string }
    ```
  - Tests: Unknown-node fixture — conversion succeeds with warning and stable fallback output

## Phase 5: Conversion Orchestrator
- [ ] Wire format-specific parsers into one public `Convert` pipeline — finalize reuse boundary
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/convert.go`, `pkg/confcvt/metadata/metadata.go`
  - Scope: Route by `req.Format`; parse -> normalize -> render; build `ConvertResult` with metadata
  - Snippets:
    ```go
    switch req.Format {
    case model.FormatStorage:
      doc, err = storage.ParseStorage(req.BodyStorage)
    case model.FormatADF:
      doc, err = adf.ParseADF(req.BodyADFJSON)
    }
    ```
  - Tests: End-to-end contract tests for both formats — metadata fields roundtrip and `Markdown` produced deterministically

## Phase 6: Test Fixtures and Quality Gates
- [ ] Build fixture corpus and golden outputs — ensure regression safety across both formats
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `testdata/storage`, `testdata/adf`, `testdata/golden`
  - Scope: Add minimal, medium, and complex fixtures including tables, task lists, anchors, macros, and mixed inline marks
  - Snippets:
    ```text
    testdata/storage/headings_links.xml
    testdata/adf/headings_links.json
    testdata/golden/headings_links.md
    ```
  - Tests: Golden-test suite compares full markdown output and selected metadata fields — no diff in golden snapshots

- [ ] Add CI checks for deterministic rendering — stop nondeterministic output drift
  - Repository: `github.com/iw2rmb/mmw`
  - Component: CI workflow and test command docs
  - Scope: Define one canonical test command and enforce no snapshot drift in CI
  - Snippets:
    ```sh
    go test ./... -count=1
    ```
  - Tests: CI run on clean checkout — all tests pass and no generated diff appears
