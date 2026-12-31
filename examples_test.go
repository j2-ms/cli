package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type fixtures struct {
	Examples []struct {
		Name    string
		Widths  []int
		Section Section
	}
	External  struct{ Name, Display, VisibleName, Command, URL string }
	BlankText []string
	Question  Question
	After     map[Answer][]string
	Resume    NextStep
	Answers   []struct {
		Name      string
		Width     int
		Lines     []string
		Interrupt bool
		Want      Answer
	}
}

func (f fixtures) section(t *testing.T, name string) Section {
	t.Helper()
	for _, example := range f.Examples {
		if example.Name == name {
			return example.Section
		}
	}
	t.Fatalf("missing example %q", name)
	return Section{}
}

func examples(t *testing.T) fixtures {
	t.Helper()
	f, err := os.Open("testdata/examples.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var data fixtures
	decoder := json.NewDecoder(f)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&data); err != nil {
		t.Fatal(err)
	}
	return data
}

func transcript(t *testing.T, name string, width int, got string) {
	t.Helper()
	expected, err := os.ReadFile(fmt.Sprintf("testdata/%s-%d.txt", name, width))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(expected) {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

func TestExamples(t *testing.T) {
	data := examples(t)
	t.Setenv("TERM", "xterm")
	t.Setenv("NO_COLOR", "")
	for _, example := range data.Examples {
		t.Run(example.Name, func(t *testing.T) {
			for _, width := range example.Widths {
				r := Renderer{Width: width}
				transcript(t, example.Name, width, r.Render(example.Section))
				r.Terminal = true
				transcript(t, example.Name, width, r.Render(example.Section))
			}
		})
	}
	for _, example := range data.Answers {
		t.Run(example.Name, func(t *testing.T) {
			r := Renderer{Width: example.Width, Terminal: true, Interactive: true}
			var out bytes.Buffer
			lines := example.Lines
			read := func() (string, error) {
				if example.Interrupt {
					out.WriteString("^C\n")
					return "", context.Canceled
				}
				if len(lines) == 0 {
					return "", io.EOF
				}
				line := lines[0]
				lines = lines[1:]
				if example.Width != 0 { // Simulate terminal echo only in the transcripts.
					out.WriteString(line)
				}
				return line, nil
			}
			answer := r.Ask(t.Context(), data.Question, &out, read)
			if answer != example.Want || len(lines) != 0 {
				t.Fatalf("got %q with %d unread lines, want %q", answer, len(lines), example.Want)
			}
			if example.Width != 0 {
				// The example application knows no start was requested.
				after := Section{Text: data.After[answer], Steps: []NextStep{data.Resume}}
				seen := strings.ReplaceAll(out.String(), "[y/N] \n", "[y/N]\n")
				transcript(t, example.Name, example.Width, seen+r.Render(after))
			}
		})
	}
}
