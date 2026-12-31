package cli

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

type cancelWriter struct{ cancel context.CancelFunc }

func (w cancelWriter) Write(p []byte) (int, error) {
	w.cancel()
	return len(p), nil
}

func TestNoUnattendedOrBlankQuestion(t *testing.T) {
	q := examples(t).Question
	r := Renderer{Terminal: true, Interactive: true}
	for _, test := range []struct {
		Renderer
		Question
	}{
		{Renderer{}, q},
		{Renderer{Terminal: true}, q},
		{r, Question{Review: q.Review, Prompt: "\u200b", OnEnter: q.OnEnter}},
		{r, Question{Review: q.Review, Prompt: "\ufe0f", OnEnter: q.OnEnter}},
		{r, Question{Review: Section{Fields: []Field{{"Host", "\u0301"}}}, Prompt: q.Prompt, OnEnter: q.OnEnter}},
		{r, Question{Review: q.Review, Prompt: q.Prompt}},
		{r, Question{Review: Section{Title: "\r"}, Prompt: q.Prompt, OnEnter: q.OnEnter}},
	} {
		var out bytes.Buffer
		if got := test.Ask(t.Context(), test.Question, &out, nil); got != NotAsked || out.Len() != 0 {
			t.Fatalf("got %q, output %q", got, out.String())
		}
	}
}

func TestDisconnectAndCancellation(t *testing.T) {
	q := examples(t).Question
	r := Renderer{Terminal: true, Interactive: true}
	// Both a direct short write and a failed flush must stop before reading.
	for _, out := range []io.Writer{shortWriter{}, bufio.NewWriter(shortWriter{})} {
		if got := r.Ask(t.Context(), q, out, nil); got != Interrupted {
			t.Errorf("incomplete prompt: %q", got)
		}
	}
	duringWrite, stop := context.WithCancel(t.Context())
	defer stop()
	if got := r.Ask(duringWrite, q, cancelWriter{stop}, nil); got != Interrupted {
		t.Errorf("canceled as prompt appeared: %q", got)
	}
	if got := r.Ask(t.Context(), q, io.Discard, func() (string, error) {
		return "yes\n", io.ErrClosedPipe
	}); got != Interrupted {
		t.Errorf("read error: %q", got)
	}
	output := bufio.NewWriter(io.Discard)
	if got := r.Ask(t.Context(), q, output, func() (string, error) {
		output.Reset(shortWriter{})
		return "yes\n", nil
	}); got != Interrupted {
		t.Errorf("output lost while waiting: %q", got)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var terminal bytes.Buffer
	if got := r.Ask(ctx, q, &terminal, func() (string, error) {
		terminal.WriteString("y") // Some terminals don't echo a newline on Ctrl+C.
		cancel()
		return "yes\n", nil
	}); got != Interrupted || !strings.HasSuffix(terminal.String(), "y\n") {
		t.Errorf("canceled during read: %q in %q", got, terminal.String())
	}
	if got := r.Ask(ctx, q, io.Discard, nil); got != Interrupted {
		t.Errorf("already canceled: %q", got)
	}
}

func TestPromptVisibleBeforeReadAndNoEcho(t *testing.T) {
	capableTerminal(t)
	r := Renderer{Width: 44, Terminal: true, Interactive: true}
	var out bytes.Buffer
	input := bufio.NewReader(strings.NewReader("unrecognized\nn\n"))
	calls := 0
	got := r.Ask(t.Context(), examples(t).Question, bufio.NewWriter(&out), func() (string, error) {
		calls++
		if !strings.HasSuffix(out.String(), "[y/N]\x1b[0m ") || !strings.Contains(out.String(), "\x1b[1m? ") {
			t.Fatalf("prompt missing at read %d: %q", calls, out.String())
		}
		return input.ReadString('\n')
	})
	if got != No || calls != 2 || strings.Contains(out.String(), "unrecognized") ||
		strings.Count(out.String(), "Press Enter") != 1 || strings.Count(out.String(), "[y/N]") != 2 {
		t.Errorf("got %q, output %q", got, out.String())
	}
}
