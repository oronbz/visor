package render

import (
	"slices"
	"strings"
	"unicode"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/go-text/typesetting/bidi"
)

var rtlScripts = []*unicode.RangeTable{
	unicode.Hebrew, unicode.Arabic, unicode.Syriac, unicode.Thaana, unicode.Nko,
	unicode.Samaritan, unicode.Mandaic, unicode.Adlam,
}

var mirrored = map[string]string{
	"(": ")", ")": "(", "[": "]", "]": "[", "{": "}", "}": "{", "<": ">", ">": "<",
	"«": "»", "»": "«", "‹": "›", "›": "‹", "≤": "≥", "≥": "≤",
}

// visual is a drawn line with its right-to-left text in display order, each
// cell keeping its style. Terminals draw cells as given, left to right, so
// visor reorders them itself, after truncating so a cut keeps the logical
// start of the text.
func visual(s string) string {
	if !strings.ContainsFunc(s, func(r rune) bool { return unicode.In(r, rtlScripts...) }) {
		return s
	}
	buf := uv.NewScreenBuffer(ansi.StringWidth(s), 1)
	buf.Method = ansi.GraphemeWidth
	uv.NewStyledString(s).Draw(buf, buf.Bounds())

	var cells []uv.Cell
	var text []rune
	var starts []int
	for _, c := range buf.Line(0) {
		if c.IsZero() {
			continue
		}
		cells = append(cells, c)
		starts = append(starts, len(text))
		text = append(text, []rune(c.Content)...)
	}

	var p bidi.Paragraph
	runs := p.Segment(text, bidi.Neutral)
	runeLevels := make([]bidi.Level, len(text))
	for i := range runs.NumRuns() {
		r := runs.Run(i)
		for j := r.Start; j < r.End; j++ {
			runeLevels[j] = r.Level
		}
	}
	levels := make([]bidi.Level, len(cells))
	for i, at := range starts {
		levels[i] = runeLevels[at]
		if levels[i]%2 == 1 {
			if m, ok := mirrored[cells[i].Content]; ok {
				cells[i].Content = m
			}
		}
	}

	line := make(uv.Line, 0, len(buf.Line(0)))
	for _, i := range displayOrder(levels) {
		line = append(line, cells[i])
		for range cells[i].Width - 1 {
			line = append(line, uv.Cell{})
		}
	}
	return line.Render()
}

// displayOrder is rule L2 of the Unicode Bidirectional Algorithm: from the
// highest level down to the lowest odd one, reverse every run of cells at
// that level or higher.
func displayOrder(levels []bidi.Level) []int {
	order := make([]int, len(levels))
	for i := range order {
		order[i] = i
	}
	if len(levels) == 0 {
		return order
	}
	highest := slices.Max(levels)
	lowestOdd := highest + 1
	for _, l := range levels {
		if l%2 == 1 && l < lowestOdd {
			lowestOdd = l
		}
	}
	for lvl := highest; lvl >= lowestOdd; lvl-- {
		for i := 0; i < len(order); {
			if levels[order[i]] < lvl {
				i++
				continue
			}
			j := i
			for j < len(order) && levels[order[j]] >= lvl {
				j++
			}
			slices.Reverse(order[i:j])
			i = j
		}
	}
	return order
}
