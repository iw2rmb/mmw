package confcvt

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/iw2rmb/mmw/pkg/confcvt/metadata"
	"github.com/iw2rmb/mmw/pkg/confcvt/model"
	"github.com/iw2rmb/mmw/pkg/confcvt/normalize"
	"github.com/iw2rmb/mmw/pkg/confcvt/parser/adf"
	"github.com/iw2rmb/mmw/pkg/confcvt/parser/storage"
	"github.com/iw2rmb/mmw/pkg/confcvt/render/markdown"
)

// Convert validates a conversion request and returns a typed output envelope.
// It routes parsing by format and applies shared normalization + rendering.
func Convert(ctx context.Context, req model.ConvertRequest) (model.ConvertResult, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return model.ConvertResult{}, err
		}
	}

	if err := validateRequest(req); err != nil {
		return model.ConvertResult{}, err
	}

	parsedDate, err := metadata.ParseDateISO8601(req.DateISO8601)
	if err != nil {
		return model.ConvertResult{}, fmt.Errorf("%w: %v", ErrDateParse, err)
	}

	var doc model.IRDocument
	switch req.Format {
	case model.FormatStorage:
		doc, err = storage.ParseStorage(req.BodyStorage)
		if err != nil {
			return model.ConvertResult{}, fmt.Errorf("%w: %v", ErrInvalidStorageXML, err)
		}
	case model.FormatADF:
		doc, err = adf.ParseADF(req.BodyADFJSON)
		if err != nil {
			return model.ConvertResult{}, fmt.Errorf("%w: %v", ErrInvalidADFJSON, err)
		}
	default:
		return model.ConvertResult{}, fmt.Errorf("%w: %q", ErrInvalidFormat, req.Format)
	}

	if err := normalize.Normalize(&doc, normalize.NormalizeOptions{}); err != nil {
		return model.ConvertResult{}, err
	}

	renderedMarkdown, err := markdown.Render(doc)
	if err != nil {
		return model.ConvertResult{}, err
	}

	return metadata.BuildResult(req, renderedMarkdown, parsedDate), nil
}

func validateRequest(req model.ConvertRequest) error {
	switch req.Format {
	case model.FormatStorage:
		if strings.TrimSpace(req.BodyStorage) == "" {
			return fmt.Errorf("%w: body.storage is required", ErrMissingStorageBody)
		}
	case model.FormatADF:
		if len(bytes.TrimSpace(req.BodyADFJSON)) == 0 {
			return fmt.Errorf("%w: body.adf is required", ErrMissingADFBody)
		}
	default:
		return fmt.Errorf("%w: %q", ErrInvalidFormat, req.Format)
	}

	return nil
}
