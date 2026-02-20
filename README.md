# mark

## Goal

confluence native format to markdown convertion golang package.

Scope lock:
- Focus only on parsing native Confluence content formats (`body.storage`, `body.editor2`, `body.export_view`) and converting them to correct Markdown.
- Do not implement Atlassian API integration, remote crawling, or authentication flows.

## Documentation

- Current state: `docs/xml.md`
- Roadmap: `roadmap/xml.md`
- Design: `design/xml.md`
- Research: `research/high.md`
- Specs: `specs/README.md`, `specs/xml.md`

## Current Status

- Phase 1 completed: library skeleton, public contracts, typed validation errors, and contract tests.
- Markdown rendering and parser pipeline are pending (Phase 2+ in `roadmap/xml.md`).
