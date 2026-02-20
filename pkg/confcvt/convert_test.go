package confcvt

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func TestConvertValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		req     model.ConvertRequest
		wantErr error
	}{
		{
			name: "invalid format",
			req: model.ConvertRequest{
				Format: "unknown",
			},
			wantErr: ErrInvalidFormat,
		},
		{
			name: "missing storage body",
			req: model.ConvertRequest{
				Format:      model.FormatStorage,
				BodyStorage: "\n\t ",
			},
			wantErr: ErrMissingStorageBody,
		},
		{
			name: "missing adf body",
			req: model.ConvertRequest{
				Format:      model.FormatADF,
				BodyADFJSON: []byte("\n\t "),
			},
			wantErr: ErrMissingADFBody,
		},
		{
			name: "invalid date",
			req: model.ConvertRequest{
				Format:      model.FormatStorage,
				BodyStorage: "<p>x</p>",
				DateISO8601: "not-a-date",
			},
			wantErr: ErrDateParse,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := Convert(context.Background(), tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected errors.Is(err, %v) to be true, got err=%v", tt.wantErr, err)
			}
		})
	}
}

func TestConvertMetadataPassthroughStorage(t *testing.T) {
	t.Parallel()

	req := model.ConvertRequest{
		Format:      model.FormatStorage,
		BodyStorage: "<p>hello</p>",
		Title:       "My Page",
		Breadcrumbs: []model.Breadcrumb{{Title: "Root", ID: "1"}, {Title: "Section", ID: "2"}},
		Author:      model.Author{DisplayName: "Alice", AccountID: "acc-1"},
		DateISO8601: "2024-12-31T23:59:59Z",
		Labels:      []string{"alpha", "beta"},
	}

	got, err := Convert(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	wantDate := time.Date(2024, time.December, 31, 23, 59, 59, 0, time.UTC)
	if got.Markdown != "" {
		t.Fatalf("expected empty markdown in phase 1, got %q", got.Markdown)
	}
	if got.Title != req.Title {
		t.Fatalf("title mismatch: got %q, want %q", got.Title, req.Title)
	}
	if !reflect.DeepEqual(got.Breadcrumbs, req.Breadcrumbs) {
		t.Fatalf("breadcrumbs mismatch: got %#v, want %#v", got.Breadcrumbs, req.Breadcrumbs)
	}
	if !reflect.DeepEqual(got.Author, req.Author) {
		t.Fatalf("author mismatch: got %#v, want %#v", got.Author, req.Author)
	}
	if !got.Date.Equal(wantDate) {
		t.Fatalf("date mismatch: got %s, want %s", got.Date, wantDate)
	}
	if !reflect.DeepEqual(got.Labels, req.Labels) {
		t.Fatalf("labels mismatch: got %#v, want %#v", got.Labels, req.Labels)
	}

	req.Breadcrumbs[0].Title = "Mutated"
	req.Labels[0] = "changed"
	if got.Breadcrumbs[0].Title != "Root" {
		t.Fatalf("breadcrumbs were not copied defensively")
	}
	if got.Labels[0] != "alpha" {
		t.Fatalf("labels were not copied defensively")
	}
}

func TestConvertMetadataPassthroughADF(t *testing.T) {
	t.Parallel()

	req := model.ConvertRequest{
		Format:      model.FormatADF,
		BodyADFJSON: []byte("{\"type\":\"doc\",\"version\":1,\"content\":[]}"),
		Title:       "ADF Page",
		Breadcrumbs: []model.Breadcrumb{{Title: "Root", ID: "1"}},
		Author:      model.Author{DisplayName: "Bob", AccountID: "acc-2"},
		Labels:      []string{"gamma"},
	}

	got, err := Convert(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got.Markdown != "" {
		t.Fatalf("expected empty markdown in phase 1, got %q", got.Markdown)
	}
	if got.Title != req.Title {
		t.Fatalf("title mismatch: got %q, want %q", got.Title, req.Title)
	}
	if !reflect.DeepEqual(got.Breadcrumbs, req.Breadcrumbs) {
		t.Fatalf("breadcrumbs mismatch: got %#v, want %#v", got.Breadcrumbs, req.Breadcrumbs)
	}
	if !reflect.DeepEqual(got.Author, req.Author) {
		t.Fatalf("author mismatch: got %#v, want %#v", got.Author, req.Author)
	}
	if !got.Date.IsZero() {
		t.Fatalf("expected zero date when DateISO8601 is empty, got %s", got.Date)
	}
	if !reflect.DeepEqual(got.Labels, req.Labels) {
		t.Fatalf("labels mismatch: got %#v, want %#v", got.Labels, req.Labels)
	}
}
