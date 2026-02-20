package model

import "time"

// Format identifies the source representation used for conversion.
type Format string

const (
	FormatStorage Format = "storage"
	FormatADF     Format = "adf"
)

// Breadcrumb represents one ancestor in page hierarchy.
type Breadcrumb struct {
	Title string
	ID    string
}

// Author contains source-author metadata.
type Author struct {
	DisplayName string
	AccountID   string
}

// ConvertRequest is the public conversion input envelope.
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

// ConvertResult is the public conversion output envelope.
type ConvertResult struct {
	Markdown    string
	Title       string
	Breadcrumbs []Breadcrumb
	Author      Author
	Date        time.Time
	Labels      []string
}
