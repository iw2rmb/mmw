package sanitize

import "testing"

func TestEscapeMarkdownTextUnderscoreDelimiters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "keeps identifier underscores",
			in:   "user_id",
			want: "user_id",
		},
		{
			name: "escapes surrounding emphasis underscores",
			in:   "_user_id_",
			want: "\\_user_id\\_",
		},
		{
			name: "escapes strong underscores",
			in:   "__user__",
			want: "\\_\\_user\\_\\_",
		},
		{
			name: "keeps double underscore inside word",
			in:   "user__id",
			want: "user__id",
		},
		{
			name: "escapes trailing closing underscore",
			in:   "user_",
			want: "user\\_",
		},
		{
			name: "escapes leading opening underscore",
			in:   "_user",
			want: "\\_user",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := EscapeMarkdownText(tt.in)
			if got != tt.want {
				t.Fatalf("EscapeMarkdownText(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestEscapeMarkdownTextEscapesOtherMarkdownTokens(t *testing.T) {
	t.Parallel()

	got := EscapeMarkdownText(`x*y [z] <a|b>`)
	want := `x\*y \[z\] \<a\|b\>`
	if got != want {
		t.Fatalf("EscapeMarkdownText() = %q, want %q", got, want)
	}
}
