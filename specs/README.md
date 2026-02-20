# Confluence Native Format Specs

## Scope

This project targets native Confluence content parsing and Markdown conversion only.
Atlassian API integration is out of scope.

## Native Formats and Public Specs

There are two relevant native content formats:

1. Confluence Storage Format (older, XML/XHTML-like)
- Public doc: https://confluence.atlassian.com/doc/confluence-storage-format-790796544.html
- Local extracted notes: `specs/xml.md`

2. Atlassian Document Format (newer, JSON/ADF)
- Structure doc: https://developer.atlassian.com/cloud/jira/platform/apis/document/structure/
- JSON schema pointer: http://go.atlassian.com/adf-json-schema

## API Representation Notes

- Confluence content APIs expose `storage` and `atlas_doc_format` representations.
- References:
- https://developer.atlassian.com/cloud/confluence/rest/v2/api-group-page/
- https://developer.atlassian.com/cloud/confluence/rest/v1/api-group-content-body/

## Gap

No dedicated full public specification was identified for `body.editor2`; publicly documented primary formats are `storage` and `atlas_doc_format`.
