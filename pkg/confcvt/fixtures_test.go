package confcvt

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
	storageparser "github.com/iw2rmb/mmw/pkg/confcvt/parser/storage"
)

var parityFixtureScenarios = []string{
	"headings_links",
	"tasks_tables_anchors",
	"macros_mixed_marks",
}

var storageMacroFixtureScenarios = []string{
	"macro_phase6_core",
	"macro_phase6_layout",
	"macro_phase6_integration",
	"macro_phase6_mixed",
}

const fixtureDateISO8601 = "2025-01-02T03:04:05Z"

var fixtureDate = time.Date(2025, time.January, 2, 3, 4, 5, 0, time.UTC)

var macroWrapperLeakTokens = []string{
	"ac:structured-macro",
	"ac:rich-text-body",
	"ac:parameter",
	"ac:plain-text-body",
}

func TestConvertFixtureCorpusGoldenParityAndMetadata(t *testing.T) {
	t.Parallel()

	for _, scenario := range parityFixtureScenarios {
		scenario := scenario
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			storageBody := string(readFixtureFile(t, filepath.Join("storage", scenario+".xml")))
			adfBody := readFixtureFile(t, filepath.Join("adf", scenario+".json"))
			wantMarkdown := string(readFixtureFile(t, filepath.Join("golden", scenario+".md")))

			title := "Fixture " + scenario
			labels := []string{"fixture", scenario}

			storageReq := model.ConvertRequest{
				Format:      model.FormatStorage,
				BodyStorage: storageBody,
				Title:       title,
				DateISO8601: fixtureDateISO8601,
				Labels:      labels,
			}
			storageFirst := mustConvert(t, storageReq)
			storageSecond := mustConvert(t, storageReq)

			assertSelectedMetadata(t, storageFirst, title, labels)
			if storageFirst.Markdown != storageSecond.Markdown {
				t.Fatalf("storage output is not deterministic:\nfirst=%q\nsecond=%q", storageFirst.Markdown, storageSecond.Markdown)
			}
			if storageFirst.Markdown != wantMarkdown {
				t.Fatalf("storage markdown mismatch:\n--- got ---\n%s\n--- want ---\n%s", storageFirst.Markdown, wantMarkdown)
			}

			adfReq := model.ConvertRequest{
				Format:      model.FormatADF,
				BodyADFJSON: adfBody,
				Title:       title,
				DateISO8601: fixtureDateISO8601,
				Labels:      labels,
			}
			adfFirst := mustConvert(t, adfReq)
			adfSecond := mustConvert(t, adfReq)

			assertSelectedMetadata(t, adfFirst, title, labels)
			if adfFirst.Markdown != adfSecond.Markdown {
				t.Fatalf("adf output is not deterministic:\nfirst=%q\nsecond=%q", adfFirst.Markdown, adfSecond.Markdown)
			}
			if adfFirst.Markdown != wantMarkdown {
				t.Fatalf("adf markdown mismatch:\n--- got ---\n%s\n--- want ---\n%s", adfFirst.Markdown, wantMarkdown)
			}

			if storageFirst.Markdown != adfFirst.Markdown {
				t.Fatalf("storage/adf parity mismatch:\n--- storage ---\n%s\n--- adf ---\n%s", storageFirst.Markdown, adfFirst.Markdown)
			}
		})
	}
}

func TestConvertStorageMacroFixtureCorpusGoldenParityAndWarnings(t *testing.T) {
	t.Parallel()

	for _, scenario := range storageMacroFixtureScenarios {
		scenario := scenario
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			storageBody := string(readFixtureFile(t, filepath.Join("storage", scenario+".xml")))
			wantMarkdown := string(readFixtureFile(t, filepath.Join("golden", scenario+".md")))

			title := "Fixture " + scenario
			labels := []string{"fixture", scenario}

			req := model.ConvertRequest{
				Format:      model.FormatStorage,
				BodyStorage: storageBody,
				Title:       title,
				DateISO8601: fixtureDateISO8601,
				Labels:      labels,
			}
			first := mustConvert(t, req)
			second := mustConvert(t, req)

			assertSelectedMetadata(t, first, title, labels)
			if first.Markdown != second.Markdown {
				t.Fatalf("storage output is not deterministic:\nfirst=%q\nsecond=%q", first.Markdown, second.Markdown)
			}
			if first.Markdown != wantMarkdown {
				t.Fatalf("storage markdown mismatch:\n--- got ---\n%s\n--- want ---\n%s", first.Markdown, wantMarkdown)
			}

			assertNoMacroWrapperLeakage(t, first.Markdown)

			parsed, err := storageparser.ParseStorage(storageBody)
			if err != nil {
				t.Fatalf("ParseStorage error: %v", err)
			}
			for _, warning := range parsed.Warnings {
				if warning.Code == "unsupported_storage_macro" {
					t.Fatalf("unexpected unsupported macro warning for %q: %#v", scenario, warning)
				}
			}
		})
	}
}

func mustConvert(t *testing.T, req model.ConvertRequest) model.ConvertResult {
	t.Helper()

	got, err := Convert(context.Background(), req)
	if err != nil {
		t.Fatalf("Convert error: %v", err)
	}
	return got
}

func assertNoMacroWrapperLeakage(t *testing.T, markdown string) {
	t.Helper()

	for _, token := range macroWrapperLeakTokens {
		if strings.Contains(markdown, token) {
			t.Fatalf("unexpected storage wrapper leakage %q in markdown:\n%s", token, markdown)
		}
	}
}

func assertSelectedMetadata(t *testing.T, got model.ConvertResult, wantTitle string, wantLabels []string) {
	t.Helper()

	if got.Title != wantTitle {
		t.Fatalf("title mismatch: got %q, want %q", got.Title, wantTitle)
	}
	if !got.Date.Equal(fixtureDate) {
		t.Fatalf("date mismatch: got %s, want %s", got.Date, fixtureDate)
	}
	if !reflect.DeepEqual(got.Labels, wantLabels) {
		t.Fatalf("labels mismatch: got %#v, want %#v", got.Labels, wantLabels)
	}
}

func readFixtureFile(t *testing.T, relPath string) []byte {
	t.Helper()

	path := filepath.Join("..", "..", "testdata", relPath)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %q: %v", path, err)
	}
	return content
}
