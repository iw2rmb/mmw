package confcvt

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

// Convert validates a conversion request and returns a typed output envelope.
// Phase 1 only validates input and passes through metadata.
func Convert(ctx context.Context, req model.ConvertRequest) (model.ConvertResult, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return model.ConvertResult{}, err
		}
	}

	if err := validateRequest(req); err != nil {
		return model.ConvertResult{}, err
	}

	result := model.ConvertResult{
		Title:       req.Title,
		Breadcrumbs: cloneBreadcrumbs(req.Breadcrumbs),
		Author:      req.Author,
		Labels:      cloneStrings(req.Labels),
	}

	if req.DateISO8601 != "" {
		parsedDate, err := time.Parse(time.RFC3339, req.DateISO8601)
		if err != nil {
			return model.ConvertResult{}, fmt.Errorf("%w: %v", ErrDateParse, err)
		}
		result.Date = parsedDate
	}

	return result, nil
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

func cloneBreadcrumbs(in []model.Breadcrumb) []model.Breadcrumb {
	if len(in) == 0 {
		return nil
	}

	out := make([]model.Breadcrumb, len(in))
	copy(out, in)
	return out
}

func cloneStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}

	out := make([]string, len(in))
	copy(out, in)
	return out
}
