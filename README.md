# mark

## Goal

confluence native format to markdown convertion golang package.

Scope lock:
- Focus only on parsing native Confluence content formats (`body.storage`, `body.editor2`, `body.export_view`) and converting them to correct Markdown.
- Do not implement Atlassian API integration, remote crawling, or authentication flows.

Research details: `research/high.md`
