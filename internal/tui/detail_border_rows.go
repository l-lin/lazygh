package tui

import (
	"strings"
	"unicode"
)

// commentBorderGlyphs are the only glyphs a comment box border row may contain.
// '├' comes from the reply tree top prefix ('├─', '╰─'), and '│' from the
// reply tree continuation prefix ('│ ').
const commentBorderGlyphs = "╭╮╰╯─├│"

// isCommentBorderRow reports whether the visible text of a line is a comment
// box decoration row: every glyph is a border glyph or whitespace, at least
// one glyph is present, and the row is not a box content row. Horizontal
// borders and rail-only rows ('│') are decoration rows. Box content rows,
// including blank ones ('│   │'), stay reachable so vertical motion can land
// on them.
func isCommentBorderRow(line []rune) bool {
	firstGlyph, lastGlyph := -1, -1
	for index, character := range line {
		if unicode.IsSpace(character) {
			continue
		}
		if !strings.ContainsRune(commentBorderGlyphs, character) {
			return false
		}
		if firstGlyph < 0 {
			firstGlyph = index
		}
		lastGlyph = index
	}
	if firstGlyph < 0 {
		return false
	}

	// A box content row opens and closes with '│'. A single '│' is a reply
	// rail, not a content row.
	if firstGlyph != lastGlyph && line[firstGlyph] == '│' && line[lastGlyph] == '│' {
		return false
	}

	return true
}

// commentBoxContentBounds returns the selectable column range [start, end) of
// a box content row (│ content │), or ok=false when the row is not a box
// content row. A leading reply prefix (spaces and tree glyphs such as '│ ' or
// '  ') is skipped before the box border. The left border glyph plus padding
// is skipped, and the right border glyph plus padding is excluded.
func commentBoxContentBounds(line []rune) (start int, end int, ok bool) {
	if len(line) < 2 || line[len(line)-1] != '│' {
		return 0, 0, false
	}

	// Find the left box border: the last border or indent glyph before the
	// first content character. Reply rows keep a prefix like '  ' or '│ '.
	// Stop at the right border so a blank row does not consume its own '│'.
	rightBorder := len(line) - 1
	leftBorder := -1
	for index, character := range line {
		if index >= rightBorder {
			break
		}
		if character == '│' || character == '├' || character == '╰' || character == '─' {
			leftBorder = index
			continue
		}
		if !unicode.IsSpace(character) {
			break
		}
	}
	if leftBorder < 0 || leftBorder+1 >= len(line) {
		return 0, 0, false
	}

	start = leftBorder + 1 + commentBoxHorizontalPadding
	end = len(line) - 1 - commentBoxHorizontalPadding
	if start >= end {
		// Blank content row: keep the padding columns reachable.
		return leftBorder + 1, len(line) - 1, true
	}

	return start, end, true
}
