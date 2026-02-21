package metadata

import (
	"time"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

// ParseDateISO8601 parses RFC3339 timestamps used by ConvertRequest.DateISO8601.
func ParseDateISO8601(raw string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, nil
	}

	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, err
	}
	return parsed, nil
}

// BuildResult builds the public conversion result with defensively copied metadata.
func BuildResult(req model.ConvertRequest, markdown string, date time.Time) model.ConvertResult {
	return model.ConvertResult{
		Markdown:    markdown,
		Title:       req.Title,
		Breadcrumbs: cloneBreadcrumbs(req.Breadcrumbs),
		Author:      req.Author,
		Date:        date,
		Labels:      cloneStrings(req.Labels),
	}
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
