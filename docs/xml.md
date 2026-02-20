# Native Confluence Converter: Current State

Related docs:
- `README.md`
- `roadmap/xml.md`
- `design/xml.md`
- `research/high.md`
- `specs/README.md`
- `specs/xml.md`

## Implemented

Completed roadmap phase:
- Phase 1: Library Skeleton and Contracts

Implemented packages and files:
- `pkg/confcvt/convert.go`
- `pkg/confcvt/errors.go`
- `pkg/confcvt/model/contract.go`
- `pkg/confcvt/model/ir.go`
- `pkg/confcvt/convert_test.go`

## Public API Available Today

- `confcvt.Convert(ctx, req)` validates request format/body and returns `model.ConvertResult` envelope.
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
  - `ErrInvalidADFJSON` (reserved for later parser stages)
  - `ErrInvalidStorageXML` (reserved for later parser stages)
  - `ErrDateParse`

## Current Limitations

- Markdown rendering is not implemented yet; `ConvertResult.Markdown` is empty.
- Storage XML parsing is not implemented yet.
- ADF parsing is not implemented yet.
- Normalization and renderer pipeline are not implemented yet.

These are planned in Phase 2+ in `roadmap/xml.md`.
