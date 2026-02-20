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

- Phases 1-4 completed: library skeleton, public contracts, typed validation errors, shared IR, normalization passes, deterministic markdown renderer, Storage XML parser, ADF parser, macro/resource handlers, and tests.
- Conversion orchestration and fixture/CI hardening remain pending (Phase 5+ in `roadmap/xml.md`).
