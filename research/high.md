# High-Level Research: Confluence Native Format -> Markdown

Related goal: `README.md` (Goal section)
Implementation tracking: `docs/xml.md`, `roadmap/xml.md`

## Current Implementation Snapshot

- Phases 1-6 are implemented (contracts, shared IR, normalization passes, markdown renderer, storage parser, ADF parser, conversion orchestration, fixture corpus, deterministic CI quality gates, tests).
- Fixture corpus is available in `testdata/storage`, `testdata/adf`, and `testdata/golden`.
- This document remains a capability research reference for upcoming phases.

## Inspected Codebase

- Path: `github.com/iw2rmb/mmw`
- Primary files inspected:
- `README.md`
- `pyproject.toml`
- `confluence_markdown_exporter/confluence.py`
- `confluence_markdown_exporter/utils/table_converter.py`
- `confluence_markdown_exporter/utils/drawio_converter.py`
- `confluence_markdown_exporter/utils/export.py`
- `tests/unit/test_plantuml_conversion.py`
- `tests/unit/utils/test_export.py`

## Scope Lock

In scope:
- Parse native Confluence content payloads (`body.storage`, `body.editor2`, `body.export_view`).
- Convert parsed content into correct Markdown output.
- Produce deterministic links, tables, metadata, and macro renderings in Markdown.

Out of scope:
- Atlassian API clients and authentication.
- Remote page/space discovery and download.
- Network retries/backoff and API connection management.

## Target Features (Parser + Converter Focus)

- Document title injection control (`include_document_title`) before conversion.
- Breadcrumb rendering from ancestor pages.
- Front matter generation from labels and page properties.
- Heading, paragraph, emphasis, and generic inline text conversion.
- Ordered/unordered list conversion.
- Task list conversion from Confluence inline tasks (`[ ]` / `[x]` in Markdown).
- Page-like link conversion and anchor-link normalization to Markdown-safe targets.
- Broken create-page link handling with fallback behavior.
- Attachment-link conversion with fallback when attachment metadata is incomplete.
- Standard image conversion to Markdown image syntax.
- Draw.io preview image handling with Mermaid extraction fallback.
- Code block conversion (`<pre>`) with language extraction from syntaxhighlighter params.
- Subscript and superscript conversion (including footnote-like superscript output).
- Time element normalization (`datetime` preferred).
- User mention normalization (remove `(Unlicensed)` / `(Deactivated)` suffixes).
- Native table conversion to Markdown pipe tables.
- Rowspan/colspan padding normalization for table correctness.
- Nested list and multi-line table-cell preservation strategy.
- Alert macro conversion (`info`, `panel`, `tip`, `note`, `warning`) to GitHub-style alert blocks.
- `details` macro conversion to extracted properties in front matter.
- Expand container conversion to HTML `<details><summary>...</summary>`.
- Hidden-content macro conversion to HTML comments.
- TOC and Jira-table macro handling via `body.export_view` parsing.
- Attachments macro rendering to Markdown table with file and modification metadata.
- Draw.io macro conversion linking preview image to `.drawio` source attachment.
- Explicit Draw.io missing-asset comments when assets are unavailable.
- PlantUML conversion by matching `macro-id` in `editor2` XML.
- PlantUML JSON extraction and fenced `plantuml` block emission.
- Explicit PlantUML comments for missing/invalid content.
- Filename/key sanitization used for Markdown path and front-matter-key correctness.
- Relative/absolute href style resolution for generated links.

## Dropped API-Centric Features

These exist in the inspected Python project but are intentionally excluded from the Go package target:
- Confluence/Jira API client factories.
- Interactive auth/config flows for remote instances.
- CLI export commands that fetch pages/spaces from Confluence.
- Attachment downloading over HTTP.
- Retry/backoff/SSL verification network concerns.

## Python Libraries -> Go Mapping

### Primary (In Scope for Parser/Converter Package)

| Python library | Role in source project | Go equivalent |
|---|---|---|
| `markdownify` | HTML -> Markdown conversion base | `github.com/PuerkitoBio/goquery` + `github.com/yuin/goldmark` (custom conversion rules) |
| `lxml` | XML parsing support (used via BeautifulSoup parser backend) | `github.com/antchfx/xmlquery` (or stdlib `encoding/xml` for simpler paths) |
| `pyyaml` | YAML front matter serialization | `gopkg.in/yaml.v3` |
| `tabulate` | Markdown table formatting | `github.com/jedib0t/go-pretty/v6/table` (or custom Markdown table emitter) |
| `python-dateutil` | Relative time formatting helpers | Go stdlib `time` |

### Explicitly Not Required for Target Scope

| Python library | Why excluded |
|---|---|
| `atlassian-python-api` | API integration is out of scope |
| `pydantic-settings` | runtime app config/auth model not required for pure parser/converter core |
| `questionary` | interactive CLI config not required |
| `tqdm` | export progress UI not required |
| `typer` | CLI shell not required for core package |
| `jmespath` | config menu traversal concern, not parser core |

## High-Level Logical Components (Target Go Package)

- `nativeinput`
- Input contracts for native Confluence payloads (`storage`, `editor2`, `export_view`, labels, properties, ancestry context).
- `normalize`
- Parse HTML/XML and normalize DOM/AST before conversion.
- `convert`
- Tag-level and macro-level rule engine that transforms normalized nodes into Markdown fragments.
- `render`
- Assemble final Markdown document sections: front matter, breadcrumbs, body.
- `links`
- Resolve and format page/attachment hrefs (relative/absolute policy, path escaping).
- `sanitize`
- Filename/path/key normalization for filesystem and Markdown safety.
- `extensions`
- Draw.io/Mermaid and PlantUML extractors from native representations.
- `fixtures`
- Golden-input/golden-output test assets for regression-safe conversion correctness.

## High-Level Data Flow

1. Load native Confluence content payload.
2. Parse and normalize HTML/XML fragments.
3. Apply conversion rules (tags, macros, links, tables, media, metadata).
4. Render front matter + breadcrumbs + Markdown body.
5. Validate output against golden Markdown fixtures.
