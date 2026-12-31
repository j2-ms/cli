package cli

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"
)

// External text cannot insert a new line, terminal instruction or direction
// override. Only the renderer introduces line breaks and styling.
func unsafeRune(r rune) bool {
	return unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp)
}

func prose(s string) string {
	s = strings.Map(func(r rune) rune {
		if unsafeRune(r) {
			return '?'
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func literal(s string) string {
	// Never silently turn a malformed command into a different command.
	if !utf8.ValidString(s) || strings.IndexFunc(s, unsafeRune) >= 0 {
		return "[unsafe value omitted]"
	}
	return s
}

// Estimate cells for common terminal text. Combining marks attach to the
// preceding glyph. Wide characters may take two columns even in narrow help.
func runeCells(r rune) int {
	if unicode.In(r, unicode.Mn, unicode.Me) {
		return 0
	}
	switch width.LookupRune(r).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		return 2
	}
	return 1
}

func cells(s string) int {
	n := 0
	for _, r := range s {
		n += runeCells(r)
	}
	return n
}

// Wrap prose before applying style so escape sequences never cost columns.
// A single long word can span lines. Literals bypass this function.
func (l layout) wrap(text string, indent int, tone string) string {
	prefix := strings.Repeat(" ", min(indent, l.width-1))
	room := l.width - len(prefix)
	var lines []string
	var line strings.Builder
	used := 0
	flush := func() {
		lines = append(lines, prefix+l.paint(line.String(), tone))
		line.Reset()
		used = 0
	}
	for _, word := range strings.Fields(prose(text)) {
		if line.Len() != 0 {
			if used+1+cells(word) > room {
				flush()
			} else {
				line.WriteByte(' ')
				used++
			}
		}
		for _, r := range word {
			size := runeCells(r)
			if size > 0 && line.Len() != 0 && used+size > room {
				flush()
			}
			line.WriteRune(r)
			used += size
		}
	}
	if line.Len() != 0 {
		flush()
	}
	return strings.Join(lines, "\n")
}
