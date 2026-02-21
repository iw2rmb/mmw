# Storage Macro Handling Requirements

Related docs:
- `design/xml.md`
- `docs/xml.md`
- `roadmap/xml.md`
- `specs/xml.md`

## Goal

Define the complete macro handling scope required for Storage XML conversion so output markdown does not leak raw `ac:*` XML wrappers such as `ac:rich-text-body`.

## Inventory Source

Required macro set is based on the current local corpus:
- `testdocs/*/body.storage.xml`
- `testdocs/*/content.json` (`body.storage.value`)
- `testdata/storage/*.xml`

Observed `ac:structured-macro` names in `testdocs`:
- `code` (15)
- `expand` (7)
- `status` (6)
- `jira` (5)
- `toc` (4)
- `info` (4)
- `localtab` (3)
- `multiexcerpt` (2)
- `details` (2)
- `column` (2)
- `children` (2)
- `anchor` (2)
- `warning` (1)
- `section` (1)
- `plantumlrender` (1)
- `note` (1)
- `localtabgroup` (1)
- `htmlcomment` (1)
- `gliffy` (1)

## Required Structured Macro Handling

All listed `ac:structured-macro` names are required to be handled explicitly (no raw XML fallback blocks for these names).

| Macro | Required handling contract |
|---|---|
| `info` | Render contained rich text body as normal markdown blocks. Wrapper is not emitted. |
| `note` | Render contained rich text body as normal markdown blocks. Wrapper is not emitted. |
| `warning` | Render contained rich text body as normal markdown blocks. Wrapper is not emitted. |
| `expand` | Render title + rich text body in deterministic markdown representation. |
| `details` | Render title/id metadata + rich text body in deterministic markdown representation. |
| `section` | Treat as layout/container. Flatten body content to block stream. |
| `column` | Treat as layout/container. Flatten body content to block stream. |
| `localtabgroup` | Treat as container of tabs. Parse contained tab macros, do not emit raw wrapper XML. |
| `localtab` | Render tab title and rich text body in deterministic markdown representation. |
| `multiexcerpt` | Parse metadata params and render rich text body content. |
| `code` | Render fenced code block from `ac:plain-text-body` with language/title params when present. |
| `status` | Render inline status text from params (`title`, `colour`) without raw XML. |
| `anchor` | Convert to deterministic markdown anchor target/id marker. |
| `toc` | Render explicit deterministic marker text (`TOC` + sorted normalized params). |
| `children` | Render explicit deterministic marker text (`Children` + sorted normalized params). |
| `jira` | Render deterministic link from params: `jira://<key>` or `jira://jql?...` with stable label. |
| `plantumlrender` | Render deterministic PlantUML fenced code block (`plantuml`) from plain/rich body, with optional title paragraph. |
| `gliffy` | Render explicit deterministic marker text (`Gliffy diagram` + sorted normalized params). |
| `htmlcomment` | Ignore wrapper, parse body content deterministically, do not leak XML tags. |

## Required Nested `ac:*` Element Handling

The following nested `ac:*` elements are required for the macros above:

| Element | Required handling contract |
|---|---|
| `ac:rich-text-body` | Mandatory unwrap + recursive parse of block children. Never rendered as literal XML text. |
| `ac:plain-text-body` | Mandatory extraction of literal text payload (including CDATA) for macro-specific rendering (for example `code`). |
| `ac:parameter` | Mandatory key/value parameter extraction for macro semantics. |
| `ac:inline-comment-marker` | Drop wrapper and preserve nested textual/inline content. |
| `ac:plain-text-link-body` | Already required inside links; keep support while parsing macro bodies. |

## Required Resource Handling Inside Macro Bodies

Required `ri:*` resource support when present in supported macro bodies:
- `ri:page`
- `ri:url`
- `ri:attachment`
- `ri:user`

`ri:user` is currently present in corpus and must be resolved to deterministic markdown-safe representation instead of causing link fallback to raw XML.

## Acceptance Criteria

- No output markdown from supported macros includes raw wrapper tags such as `ac:structured-macro`, `ac:rich-text-body`, `ac:parameter`, `ac:plain-text-body`.
- For every macro name listed in this document, parser output is deterministic and covered by parser tests.
- Unsupported macros outside this list may continue to use explicit raw fallback with warning entries.

## Verification Coverage

- Storage fixture corpus for macro contracts is defined in:
  - `testdata/storage/macro_phase6_core.xml`
  - `testdata/storage/macro_phase6_layout.xml`
  - `testdata/storage/macro_phase6_integration.xml`
  - `testdata/storage/macro_phase6_mixed.xml`
- Golden markdown snapshots for these fixtures are defined in:
  - `testdata/golden/macro_phase6_core.md`
  - `testdata/golden/macro_phase6_layout.md`
  - `testdata/golden/macro_phase6_integration.md`
  - `testdata/golden/macro_phase6_mixed.md`
- Automated checks:
  - `pkg/confcvt/fixtures_test.go` validates deterministic reruns, storage/golden parity, no wrapper leakage strings, and no `unsupported_storage_macro` warnings for supported macro fixtures.
  - `testdocs/.tools/mmw_batch/main_test.go` validates full `testdocs` corpus conversion, deterministic reruns, and no wrapper leakage in generated markdown outputs.
- Manual command for corpus run:
  - `MMW_OUT_DIR="$(mktemp -d)" ./testdocs/run_mmw.sh`
