# Storage Macro Coverage (No Raw `ac:*` Leakage)

Scope: Implement complete Storage macro handling for the macro set defined in `design/macro.md`, so supported macros are converted deterministically without emitting raw XML wrappers (for example `ac:rich-text-body`, `ac:structured-macro`).

Documentation: `design/macro.md`, `design/xml.md`, `docs/xml.md`, `specs/xml.md`, `roadmap/xml.md`

Legend: [ ] todo, [x] done.

## Phase 1: Macro Parsing Foundation
- [x] Add explicit structured-macro dispatch and normalized macro input model — remove ad-hoc fallback-first flow and make behavior deterministic per macro name
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/storage/parser.go`, `pkg/confcvt/parser/storage/macros.go`
  - Scope: Introduce dispatcher by `ac:name`; centralize helpers to read `ac:parameter`, `ac:rich-text-body`, `ac:plain-text-body`; keep unknown macros on explicit fallback path
  - Snippets:
    ```go
    type macroPayload struct {
      Name       string
      Params     map[string]string
      RichBody   *xmlquery.Node
      PlainBody  string
    }
    ```
    ```go
    func (p *parser) parseStructuredMacro(node *xmlquery.Node) parseFragment
    ```
  - Tests: Unit tests for payload extraction (name/params/body precedence) — stable parse output for equivalent XML ordering

- [x] Normalize warning model for unsupported macros — ensure unsupported cases are transparent but isolated
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/storage/macros.go`, `pkg/confcvt/model/ir.go`
  - Scope: Keep `unsupported_storage_macro` warnings only for truly unsupported macro names; remove warnings for macros moved to explicit handlers
  - Snippets:
    ```go
    p.addWarning("unsupported_storage_macro", "unsupported storage macro rendered as raw HTML", node)
    ```
  - Tests: Warning-count assertions on macro fixtures — supported macros emit zero unsupported warnings

## Phase 2: Nested `ac:*` and `ri:*` Primitives
- [x] Implement mandatory unwrap behavior for nested macro body elements — prevent wrapper leakage into markdown
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/storage/macros.go`, `pkg/confcvt/parser/storage/parser.go`
  - Scope: Add shared helpers for `ac:rich-text-body`, `ac:plain-text-body`, `ac:parameter`, `ac:inline-comment-marker`; parse body content recursively as normal blocks/inlines
  - Snippets:
    ```go
    func firstMacroRichBody(node *xmlquery.Node) *xmlquery.Node
    func macroParams(node *xmlquery.Node) map[string]string
    ```
  - Tests: Cases where body includes nested links/lists/tables/macros — resulting markdown contains no `ac:*` wrappers for supported macros

- [x] Extend resource handling for macro body links with `ri:user` — avoid raw fallback on user mentions
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/storage/resources.go`, `pkg/confcvt/parser/storage/macros_test.go`
  - Scope: Add deterministic target/label mapping for `ri:user` in `resolveResourceTarget`; ensure `ac:link` with `ri:user` does not fallback to raw XML
  - Snippets:
    ```go
    case "ri:user":
      return "user://" + url.PathEscape(userKey), displayNameOrKey
    ```
  - Tests: `ac:link` + `ri:user` fixture — parsed as `InlineLink` with stable URL/text

## Phase 3: Core Content Macros (P0)
- [x] Implement code-like and callout-like macros — cover highest-frequency macros with semantic rendering
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/storage/macros.go`, `pkg/confcvt/parser/storage/macros_test.go`
  - Scope: Handle `code`, `info`, `note`, `warning`, `status` using existing IR (`BlockCode`, `BlockQuote`, inline code token for status) without raw fallback for supported names
  - Snippets:
    ```go
    case "code":
      return p.parseMacroCode(payload)
    ```
  - Tests: Macro parser tests for language/title extraction, callout body rendering, inline status token, and zero `unsupported_storage_macro` warnings for supported names

- [x] Implement disclosure/navigation basics — handle `expand`, `details`, `anchor`
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/storage/macros.go`, `pkg/confcvt/parser/storage/macros_test.go`
  - Scope: Convert titles/ids and rich body content deterministically in parser output; emit explicit anchor markers (`{#...}`) without raw macro wrappers
  - Snippets:
    ```go
    case "anchor":
      return p.parseMacroAnchor(payload)
    ```
  - Tests: Expand/details/anchor parser tests — no raw XML tags and deterministic anchor marker normalization

## Phase 4: Container/Layout Macros
- [x] Implement layout-style macro flattening — parse body content while preserving deterministic order
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/storage/macros.go`, `pkg/confcvt/parser/storage/parser.go`
  - Scope: Handle `section`, `column`, `localtabgroup`, `localtab`, `multiexcerpt`, `htmlcomment`; flatten wrappers and parse nested rich bodies as block streams
  - Snippets:
    ```go
    case "section", "column":
      return p.parseMacroContainer(payload)
    ```
  - Tests: Nested section/column/localtab fixtures — output contains parsed content only, without macro wrapper XML

## Phase 5: Integration/Widget Macros
- [x] Implement deterministic placeholders/representations for integration macros — avoid lossy or raw fallback for required corpus macros
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `pkg/confcvt/parser/storage/macros.go`, `pkg/confcvt/render/markdown/*`
  - Scope: Handle `toc`, `children`, `jira`, `plantumlrender`, `gliffy`; define stable markdown representation policy per macro (content, params, and placeholders)
  - Snippets:
    ```go
    case "toc", "children", "jira", "plantumlrender", "gliffy":
      return p.parseMacroIntegration(payload)
    ```
  - Tests: Dedicated fixtures for each macro type — deterministic rendering and zero `unsupported_storage_macro` warnings

## Phase 6: Parity, Regressions, and Documentation Sync
- [x] Build macro fixture corpus and golden snapshots — lock behavior before broad corpus rollout
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `testdata/storage`, `testdata/golden`, `pkg/confcvt/fixtures_test.go`
  - Scope: Add scenario fixtures per macro group and mixed real-world pages; assert no `ac:rich-text-body`/`ac:structured-macro` leakage for supported macro names and no `unsupported_storage_macro` warnings in supported macro fixtures
  - Snippets:
    ```sh
    go test ./pkg/confcvt/parser/storage -count=1
    go test ./... -count=1
    ```
  - Tests: Golden parity + deterministic rerun checks — same output on repeated runs, no unexpected warnings

- [x] Validate against `testdocs` corpus via batch runner — prove migration on realistic pages
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `testdocs/run_mmw.sh`, `testdocs/.tools/mmw_batch/main.go`, `testdocs/.tools/mmw_batch/main_test.go`
  - Scope: Run full corpus and verify supported macros no longer emit raw wrappers; keep unsupported macros explicit and warning-tagged
  - Snippets:
    ```sh
    OUT_DIR="$(mktemp -d)"
    MMW_OUT_DIR="${OUT_DIR}" ./testdocs/run_mmw.sh
    rg -n "ac:rich-text-body|ac:structured-macro|ac:parameter|ac:plain-text-body" "${OUT_DIR}" -S
    ```
  - Tests: Automated corpus validation test verifies successful conversion across all `testdocs` pages, deterministic reruns, and zero wrapper leaks for supported macro list

- [x] Update state documentation after implementation phases complete — keep design/roadmap/docs aligned
  - Repository: `github.com/iw2rmb/mmw`
  - Component: `docs/xml.md`, `design/macro.md`, `roadmap/macro.md`
  - Scope: Mark completed phases, record final supported macro contracts, document residual fallback policy
  - Snippets:
    ```text
    Storage macro support includes: ...
    ```
  - Tests: Doc consistency review against code and tests — no stale claims across `design/`, `roadmap/`, `docs/`
