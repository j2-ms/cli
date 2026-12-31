package cli

import (
	"io"
	"os"
	"strings"
	"testing"
)

func capableTerminal(t *testing.T) {
	t.Helper()
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "") // Restore the previous value at cleanup.
	if err := os.Unsetenv("NO_COLOR"); err != nil {
		t.Fatal(err)
	}
}

func TestCues(t *testing.T) {
	capableTerminal(t)
	report := examples(t).section(t, "mixed")
	r := Renderer{Terminal: true}
	color := r.Render(report)
	for _, cue := range []string{"1;36mChecks", "1;31m× Failed", "1;33m! Unverified", "1;32m✓ Passed"} {
		if !strings.Contains(color, "\x1b["+cue+"\x1b[0m") {
			t.Errorf("missing styled cue %q in %q", cue, color)
		}
	}
	r.ASCII = true
	ascii := r.Render(report)
	if !strings.Contains(ascii, "x Failed") || !strings.Contains(ascii, "! Unverified") ||
		!strings.Contains(ascii, "+ Passed") || strings.ContainsAny(ascii, "×✓\x1b") {
		t.Fatalf("ASCII cues: %q", ascii)
	}
	r.ASCII = false
	for _, term := range []string{"linux", "vt100"} {
		t.Setenv("TERM", term)
		if got := r.Render(report); !strings.Contains(got, "+ Passed") || strings.Contains(got, "✓") {
			t.Errorf("%s: %q", term, got)
		}
	}
	for _, term := range []string{"", "dumb", "unknown"} {
		t.Setenv("TERM", term)
		transcript(t, "mixed", 80, r.Render(report))
	}
	t.Setenv("TERM", "xterm")
	t.Setenv("NO_COLOR", "1")
	transcript(t, "mixed", 80, r.Render(report))
}

func TestExternalTextAndLiterals(t *testing.T) {
	capableTerminal(t)
	input := examples(t).External
	name, cmd, url := input.Name, input.Command, input.URL
	report := Section{
		Title: name, Fields: []Field{{"Host", name}}, Text: []string{name},
		Commands: []Command{{cmd, "Check access"}, {"bad\ncommand", name}},
		Checks:   []Check{{Name: name, Detail: name}},
		Steps:    []NextStep{{Title: name, Literal: url}, {Literal: "bad\x1bvalue"}},
	}
	for _, width := range []int{20, 44, 80} {
		for _, terminal := range []bool{false, true} {
			r := Renderer{Width: width, Terminal: terminal}
			got := r.Render(report)
			if strings.ContainsAny(got, "\r\a\u009b\u200b\u202e\u2028\u2029") ||
				strings.Contains(got, "\x1b[2J") || strings.Count(got, input.Display) != 7 {
				t.Errorf("unsafe or missing name in %q", got)
			}
			for _, literal := range []string{cmd, url} {
				if !strings.Contains(got, "\n  "+literal+"\n") {
					t.Errorf("literal changed: %q", got)
				}
			}
			if strings.Count(got, "[unsafe value omitted]") != 2 || strings.Contains(got, "bad") {
				t.Errorf("malformed literal: %q", got)
			}
		}
	}
}

func TestWrapping(t *testing.T) {
	r := Renderer{Width: 20}
	got := r.Render(Section{Text: []string{
		strings.Repeat("a", 21), strings.Repeat("界", 11), strings.Repeat("e\u0301", 20),
	}})
	want := strings.Repeat("a", 20) + "\na\n" + strings.Repeat("界", 10) + "\n界\n" +
		strings.Repeat("e\u0301", 20) + "\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMissingEvidence(t *testing.T) {
	r := Renderer{}
	if got := r.Render(Section{}); got != "" {
		t.Errorf("empty section produced %q", got)
	}
	report := Section{Checks: []Check{{Name: "File list", Result: "pending"}}}
	if got := r.Render(report); got != "1 unverified\n\nUnverified  File list\n" {
		t.Errorf("unknown result: %q", got)
	}
}

func TestPipeDoesNotPrompt(t *testing.T) {
	capableTerminal(t)
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	data := examples(t)
	r := Renderer{Width: 44, Interactive: true} // No terminal on the output stream.
	if _, err := io.WriteString(writer, r.Render(data.section(t, "help"))); err != nil {
		t.Fatal(err)
	}
	if got := r.Ask(t.Context(), data.Question, writer, nil); got != NotAsked {
		t.Errorf("got %q", got)
	}
	writer.Close()
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	transcript(t, "help", 44, string(got))
}
