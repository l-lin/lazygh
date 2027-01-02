package tui

import "strings"

func newReviewDiffDetailDocument(rows []reviewDiffRenderedRow, width int) detailDocument {
	return newReviewDiffDetailDocumentWithWordWrap(rows, width, false)
}

func newReviewDiffDetailDocumentWithWordWrap(rows []reviewDiffRenderedRow, width int, wordWrapEnabled bool) detailDocument {
	lines := make([]detailDocumentLine, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, reviewDiffDetailDocumentLine(row))
	}
	return newDetailDocumentFromLines(lines, width, wordWrapEnabled)
}

func newBrowserChangesDetailDocumentWithWordWrap(rows []reviewDiffRenderedRow, width int, wordWrapEnabled bool) detailDocument {
	lines := make([]detailDocumentLine, 0, len(rows))
	for _, row := range rows {
		line := reviewDiffDetailDocumentLine(row)
		if row.OwningHeaderLine >= 0 && strings.TrimSpace(row.FilePath) != "" {
			line.owningHeaderLine = row.OwningHeaderLine
			line.hasOwningHeaderContext = true
		}
		lines = append(lines, line)
	}
	return newDetailDocumentFromLines(lines, width, wordWrapEnabled)
}

func reviewDiffDetailDocumentLine(row reviewDiffRenderedRow) detailDocumentLine {
	styledLine := firstStyledTextLineFromText(row.Text)
	// Diff lines split after the gutter bar. Thread block rows keep the
	// gutter rail (indent + '│') in the non-selectable prefix, so the cursor
	// cannot move into the gutter. Rows without a prefix keep the whole line
	// in the body.
	//
	// A split row carries its own prefix width: the first '│' is the left cell
	// border, not the end of the prefix, so the scan below cannot find it.
	// SplitBodyStartColumn counts terminal columns; the split needs a rune
	// offset, which differs when the prefix holds wide runes.
	prefixColumns := row.GutterRailColumns
	if row.Kind == reviewDiffRenderedRowKindDiffLine {
		prefixColumns = row.SplitBodyStartColumn
		if prefixColumns > 0 {
			prefixColumns = splitPrefixRuneOffset(styledLine, prefixColumns)
		} else {
			prefixColumns = reviewDiffStyledLineBodyStartColumn(styledLine)
		}
	}
	if prefixColumns > 0 {
		prefix, body := splitStyledTextLine(styledLine, prefixColumns)
		return detailDocumentLine{prefix: prefix, body: body, preserveSingleRow: row.Prewrapped, commentDecorations: row.Kind == reviewDiffRenderedRowKindInlineCommentDecoration}
	}
	return detailDocumentLine{body: styledLine, preserveSingleRow: row.Prewrapped, commentDecorations: row.Kind == reviewDiffRenderedRowKindInlineCommentDecoration}
}

// splitPrefixRuneOffset converts a display-column prefix boundary to the rune
// offset where splitStyledTextLine cuts the line. Terminal columns and runes
// differ when the prefix holds wide runes: the offset must include every
// complete grapheme cluster up to the boundary.
func splitPrefixRuneOffset(line styledTextLine, columns int) int {
	used := 0
	for index, runeWidth := range graphemeClusterRuneWidths(line.runes) {
		if runeWidth > 0 && used+runeWidth > columns {
			return index
		}
		used += runeWidth
	}
	return len(line.runes)
}

func firstStyledTextLineFromText(text string) styledTextLine {
	lines := parseStyledTextLines(text)
	if len(lines) == 0 {
		return styledTextLine{}
	}
	return cloneStyledTextLine(lines[0])
}

func splitStyledTextLine(line styledTextLine, splitColumn int) (styledTextLine, styledTextLine) {
	clampedSplitColumn := clampInt(splitColumn, 0, len(line.runes))
	prefix := styledTextLine{
		runes:            append([]rune(nil), line.runes[:clampedSplitColumn]...),
		stylePrefixes:    append([]string(nil), line.stylePrefixes[:minInt(clampedSplitColumn, len(line.stylePrefixes))]...),
		hyperlinkTargets: append([]string(nil), line.hyperlinkTargets[:minInt(clampedSplitColumn, len(line.hyperlinkTargets))]...),
		controls:         make([]styledTextControl, 0, len(line.controls)),
	}
	body := styledTextLine{
		runes:            append([]rune(nil), line.runes[clampedSplitColumn:]...),
		stylePrefixes:    append([]string(nil), line.stylePrefixes[minInt(clampedSplitColumn, len(line.stylePrefixes)):]...),
		hyperlinkTargets: append([]string(nil), line.hyperlinkTargets[minInt(clampedSplitColumn, len(line.hyperlinkTargets)):]...),
		controls:         make([]styledTextControl, 0, len(line.controls)),
	}
	for _, control := range line.controls {
		switch {
		case control.column < clampedSplitColumn:
			prefix.controls = append(prefix.controls, styledTextControl{column: control.column, image: control.image})
		default:
			body.controls = append(body.controls, styledTextControl{column: max(control.column-clampedSplitColumn, 0), image: control.image})
		}
	}
	return prefix, body
}

func reviewDiffStyledLineBodyStartColumn(line styledTextLine) int {
	for index, character := range line.runes {
		if character != '│' {
			continue
		}
		return minInt(index+1, len(line.runes))
	}
	return 0
}
