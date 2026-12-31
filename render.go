// Package cli lays out human-readable terminal conversations. Applications
// supply public display text and own their streams, checks and actions.
package cli

import (
	"os"
	"strconv"
	"strings"
)

// Renderer describes one output stream. The zero value renders plain text
// at 80 columns and never prompts. Set Interactive only for attended input.
type Renderer struct {
	Width       int
	Terminal    bool
	ASCII       bool
	Interactive bool
}

// Section groups related content in reading order. All parts are optional.
type Section struct {
	Title    string
	Fields   []Field
	Text     []string
	Commands []Command
	Checks   []Check
	Steps    []NextStep
}

// Field is a label and a readable value. Use NextStep.Literal for copyable text.
type Field struct{ Label, Value string }

// Command is an already validated and shell-quoted invocation in help.
type Command struct{ Text, Description string }

// NextStep can explain what to do, supply a literal command or URL, or both.
type NextStep struct{ Title, Text, Literal string }

// Check describes one observation supplied by the application.
type Check struct {
	Name   string
	Result Result
	Detail string
}

// Result distinguishes missing evidence from evidence of failure.
type Result string

const (
	Failed     Result = "failed"
	Unverified Result = "unverified"
	Passed     Result = "passed"
)

type layout struct {
	width              int
	cues, color, ascii bool
}

func (r Renderer) layout() layout {
	width := r.Width
	if width <= 0 {
		width = 80
	}
	term := strings.ToLower(os.Getenv("TERM"))
	_, plain := os.LookupEnv("NO_COLOR")
	cues := r.Terminal && !plain && term != "" && term != "dumb" && term != "unknown"
	ascii := r.ASCII || strings.HasPrefix(term, "linux") || strings.HasPrefix(term, "vt")
	return layout{width, cues, cues && !r.ASCII, ascii}
}

func (l layout) paint(s, tone string) string {
	if !l.color || tone == "" || s == "" {
		return s
	}
	return "\x1b[" + tone + "m" + s + "\x1b[0m"
}

// Render returns complete lines, with a blank line between sections.
// It never reads input or writes to a process stream.
func (r Renderer) Render(sections ...Section) string {
	l := r.layout()
	var blocks []string
	for _, section := range sections {
		var lines []string
		if title := l.wrap(section.Title, 0, "1;36"); title != "" {
			lines = append(lines, title)
		}
		for _, f := range section.Fields {
			label := prose(f.Label) + ":"
			line := l.wrap(label+" "+f.Value, 0, "")
			if rest, ok := strings.CutPrefix(line, label); ok {
				line = l.paint(label, "1") + rest
			}
			lines = append(lines, line)
		}
		for _, text := range section.Text {
			if line := l.wrap(text, 0, ""); line != "" {
				lines = append(lines, line)
			}
		}
		lines = append(lines, l.commands(section.Commands)...)
		lines = append(lines, l.checks(section.Checks)...)
		if len(lines) > 0 {
			blocks = append(blocks, strings.Join(lines, "\n"))
		}
		for _, step := range section.Steps {
			lines = nil
			if title := l.wrap(step.Title, 0, "1;36"); title != "" {
				lines = append(lines, title)
			}
			if text := l.wrap(step.Text, 2, ""); text != "" {
				lines = append(lines, text)
			}
			if step.Literal != "" {
				lines = append(lines, "  "+literal(step.Literal))
			}
			if len(lines) > 0 {
				blocks = append(blocks, strings.Join(lines, "\n"))
			}
		}
	}
	if len(blocks) == 0 {
		return ""
	}
	return strings.Join(blocks, "\n\n") + "\n"
}

func (l layout) commands(commands []Command) []string {
	var longest, description int
	for _, c := range commands {
		longest = max(longest, cells(literal(c.Text)))
		description = max(description, cells(prose(c.Description)))
	}
	// Switch the whole group together. A long invocation stays on one line.
	stack := 2+longest+3+description > l.width
	var lines []string
	for _, c := range commands {
		cmd, detail := literal(c.Text), prose(c.Description)
		line := "  " + cmd
		if detail != "" {
			if stack {
				line += "\n" + l.wrap(detail, 4, "")
			} else {
				line += strings.Repeat(" ", longest-cells(cmd)+3) + detail
			}
		}
		lines = append(lines, line)
	}
	return lines
}

func (l layout) checks(checks []Check) []string {
	if len(checks) == 0 {
		return nil
	}
	groups := make(map[Result][]Check)
	for _, check := range checks {
		result := check.Result
		if result != Passed && result != Failed {
			result = Unverified
		}
		groups[result] = append(groups[result], check)
	}
	// The same observations drive both the totals and every visible row.
	order := []struct {
		result                      Result
		label, mark, fallback, tone string
	}{
		{Failed, "Failed", "×", "x", "1;31"},
		{Unverified, "Unverified", "!", "!", "1;33"},
		{Passed, "Passed", "✓", "+", "1;32"},
	}
	var totals []string
	longest := 0
	for _, status := range order {
		if n := len(groups[status.result]); n != 0 {
			totals = append(totals, strconv.Itoa(n)+" "+string(status.result))
			longest = max(longest, len(status.label))
		}
	}
	// Keep each count with its result in narrow terminals.
	var lines []string
	if summary := strings.Join(totals, ", "); len(summary) <= l.width {
		lines = append(lines, summary)
	} else {
		for _, count := range totals {
			lines = append(lines, l.wrap(count, 0, ""))
		}
	}
	lines = append(lines, "")
	for _, status := range order {
		if len(groups[status.result]) == 0 {
			continue
		}
		label := status.label
		if l.cues {
			mark := status.mark
			if l.ascii {
				mark = status.fallback
			}
			label = mark + " " + label
		}
		padding := strings.Repeat(" ", longest-len(status.label)+2)
		for _, check := range groups[status.result] {
			name := prose(check.Name)
			if name != "" && cells(label)+len(padding)+cells(name) <= l.width {
				lines = append(lines, l.paint(label, status.tone)+padding+name)
			} else {
				lines = append(lines, l.wrap(label, 0, status.tone))
				if name != "" {
					lines = append(lines, l.wrap(name, 2, ""))
				}
			}
			if detail := l.wrap(check.Detail, 2, ""); detail != "" {
				lines = append(lines, detail, "")
			}
		}
	}
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
