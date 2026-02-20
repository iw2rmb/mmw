package confcvt

import "errors"

var (
	ErrInvalidFormat      = errors.New("invalid format")
	ErrMissingStorageBody = errors.New("missing storage body")
	ErrMissingADFBody     = errors.New("missing ADF body")
	ErrInvalidADFJSON     = errors.New("invalid ADF JSON")
	ErrInvalidStorageXML  = errors.New("invalid storage XML")
	ErrDateParse          = errors.New("date parse error")
)
