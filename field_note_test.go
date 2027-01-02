package huh

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestNoteRenderCodeblock(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple codeblock closes",
			input: "Run `huh` now",
			want:  "Run \033[0;37;40m huh \033[0m now\033[0m",
		},
		{
			name:  "formatting chars inside codeblock stay literal and subsequent formatting works",
			input: "code: `error_message: something with *` and *bold* _italic_",
			want:  "code: \033[0;37;40m error_message: something with * \033[0m and \033[1mbold\033[22m \033[3mitalic\033[23m\033[0m",
		},
		{
			name:  "trailing backslash inside codeblock does not prevent closing",
			input: "path `C:\\tmp\\` done",
			want:  "path \033[0;37;40m C:\\tmp\\ \033[0m done\033[0m",
		},
		{
			name:  "multiple codeblocks",
			input: "Use `foo_bar` or `baz*qux`.",
			want:  "Use \033[0;37;40m foo_bar \033[0m or \033[0;37;40m baz*qux \033[0m.\033[0m",
		},
		{
			name:  "codeblock inside bold restores bold on close",
			input: "*bold `code_here` still bold*",
			want:  "\033[1mbold \033[0;37;40m code_here \033[0m\033[1m still bold\033[22m\033[0m",
		},
		{
			name:  "codeblock inside italic restores italic on close",
			input: "_italic `code*here` still italic_",
			want:  "\033[3mitalic \033[0;37;40m code*here \033[0m\033[3m still italic\033[23m\033[0m",
		},
		{
			name:  "codeblock inside bold and italic restores both on close",
			input: "*_both `code` still both_*",
			want:  "\033[1m\033[3mboth \033[0;37;40m code \033[0m\033[1m\033[3m still both\033[23m\033[22m\033[0m",
		},
		{
			name:  "escaped backticks outside codeblock stay literal",
			input: "literal \\`not code\\` and *bold*",
			want:  "literal `not code` and \033[1mbold\033[22m\033[0m",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := render(tc.input)
			if got != tc.want {
				t.Fatalf("render(%q) =\n  %q\nwant:\n  %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNoteViewClosesCodeblock(t *testing.T) {
	t.Parallel()

	note := NewNote().
		Title("Verify").
		Description("Run `huh_v2` to *start*.")
	note.WithWidth(80)

	raw := note.View()
	stripped := ansi.Strip(raw)

	if strings.Contains(stripped, "`") {
		t.Fatalf("expected closing backtick not to appear literally in view, got:\n%s", stripped)
	}
	if !strings.Contains(raw, "\033[0;37;40m huh_v2 \033[0m") {
		t.Fatalf("expected closed codeblock ANSI sequence in view, got:\n%q", raw)
	}
	if !strings.Contains(raw, "\033[1mstart\033[22m") {
		t.Fatalf("expected bold formatting after codeblock in view, got:\n%q", raw)
	}
}
