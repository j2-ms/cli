package cli

import (
	"context"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Question presents a review and one yes/no choice. OnEnter describes the
// effect of declining, e.g. "leave scout stopped". Enter always means no.
type Question struct {
	Review  Section
	Prompt  string
	OnEnter string
}

// Answer reports input, never permission, execution or success.
type Answer string

const (
	NotAsked    Answer = "not_asked"
	Interrupted Answer = "interrupted"
	No          Answer = "no"
	Yes         Answer = "yes"
)

func visible(text string) bool {
	// Hangul fillers, blank Braille and Egyptian blanks occupy cells but
	// cannot identify a target on their own. Preserve them in display text.
	const blanks = "\u115f\u1160\u3164\uffa0\u2800\U00013441\U00013442"
	return strings.IndexFunc(text, func(r rune) bool {
		return !unicode.IsSpace(r) && !unsafeRune(r) && runeCells(r) > 0 && !strings.ContainsRune(blanks, r)
	}) >= 0
}

func (q Question) ready() bool {
	review := q.Review
	return visible(q.Prompt) && visible(q.OnEnter) &&
		(visible(review.Title) || slices.ContainsFunc(review.Text, visible) ||
			slices.ContainsFunc(review.Fields, func(f Field) bool { return visible(f.Value) }))
}

// Ask writes the review and prompt to out before waiting for a complete line.
// The application supplies a reader that retains the newline and unblocks on
// cancellation. A read error, including EOF, invalidates any accompanying text.
// Only call Ask with public yes/no questions. It never echoes the input.
func (r Renderer) Ask(ctx context.Context, q Question, out io.Writer, readLine func() (string, error)) Answer {
	if !r.Terminal || !r.Interactive || !q.ready() {
		return NotAsked
	}
	l := r.layout()
	prompt := q.Prompt + " [y/N]"
	if l.cues {
		prompt = "? " + prompt
	}
	prompt = l.wrap(prompt, 0, "1") + " "
	message := r.Render(q.Review) + "\n" + l.wrap("Press Enter to "+q.OnEnter+".", 0, "") + "\n"
	for {
		if ctx.Err() != nil || !writePrompt(out, message+prompt) {
			return Interrupted
		}
		if answer := readAnswer(ctx, readLine); answer != "" {
			// Ctrl+C can leave the cursor beside a half-typed answer.
			if !writePrompt(out, "\n") || ctx.Err() != nil {
				return Interrupted
			}
			return answer
		}
		message = l.wrap("Enter y for yes or n for no.", 2, "1;33") + "\n"
	}
}

// An empty answer here means a typo. Only a complete line can be retried.
func readAnswer(ctx context.Context, readLine func() (string, error)) Answer {
	if ctx.Err() != nil {
		return Interrupted
	}
	line, err := readLine()
	if err != nil || ctx.Err() != nil || !strings.HasSuffix(line, "\n") {
		return Interrupted
	}
	line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
	if !utf8.ValidString(line) || strings.IndexFunc(line, unsafeRune) >= 0 {
		return Interrupted
	}
	switch strings.ToLower(line) {
	case "y", "yes":
		return Yes
	case "", "n", "no":
		return No
	}
	return ""
}

func writePrompt(out io.Writer, text string) bool {
	if n, err := io.WriteString(out, text); err != nil || n != len(text) {
		return false
	}
	if buffered, ok := out.(interface{ Flush() error }); ok {
		return buffered.Flush() == nil
	}
	return true
}
