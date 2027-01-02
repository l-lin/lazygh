package tui

import (
	"strings"
	"sync/atomic"
)

var detailDocumentSequence atomic.Uint64

type detailDocumentLine struct {
	prefix            styledTextLine
	body              styledTextLine
	preserveSingleRow bool
	owningHeaderLine  int
	// commentDecorations opts the logical line in to comment box border
	// handling. It defaults to false: raw text and source code can contain
	// the same glyphs as a comment box without being one.
	commentDecorations     bool
	hasOwningHeaderContext bool
}

func newDetailDocument(text string, width int) detailDocument {
	return newDetailDocumentWithWrap(text, width, true)
}

func newDetailDocumentWithWrap(text string, width int, wrap bool) detailDocument {
	styledLines := splitStyledTextLines(text)
	lines := make([]detailDocumentLine, 0, len(styledLines))
	for _, styledLine := range styledLines {
		lines = append(lines, detailDocumentLine{body: cloneStyledTextLine(styledLine)})
	}
	return newDetailDocumentFromLines(lines, width, wrap)
}

func newDetailDocumentFromLines(lines []detailDocumentLine, width int, wrap bool) detailDocument {
	if width < 1 {
		width = 1
	}

	visibleLines := make([]string, 0, len(lines))
	for _, line := range lines {
		visibleLines = append(visibleLines, string(line.body.runes))
	}

	document := detailDocument{
		id:                   detailDocumentSequence.Add(1),
		text:                 []rune(strings.Join(visibleLines, "\n")),
		prefixLines:          make([]styledTextLine, 0, len(lines)),
		lines:                make([][]rune, 0, len(lines)),
		commentDecorations:   make([]bool, 0, len(lines)),
		lineStylePrefixes:    make([][]string, 0, len(lines)),
		lineHyperlinkTargets: make([][]string, 0, len(lines)),
		images:               make([]detailImagePlacement, 0),
		width:                width,
		wrap:                 wrap,
		lineWrapWidths:       make([]int, 0, len(lines)),
		lineStartOffsets:     make([]int, 0, len(lines)),
		lineStartRows:        make([]int, 0, len(lines)),
	}

	offset := 0
	rowIndex := 0
	for lineIndex, line := range lines {
		prefixLine := cloneStyledTextLine(line.prefix)
		bodyLine := cloneStyledTextLine(line.body)
		lineRunes := append([]rune(nil), bodyLine.runes...)
		lineStylePrefixes := append([]string(nil), bodyLine.stylePrefixes...)
		lineHyperlinkTargets := append([]string(nil), bodyLine.hyperlinkTargets...)
		lineWrapEnabled := wrap && !line.preserveSingleRow
		lineWrapWidth := detailDocumentLineWrapWidth(width, prefixLine, lineWrapEnabled)
		// A preserved row spans one screen row even when it is longer than the
		// pane. Row and column lookups divide by the wrap width, so give the
		// row a wrap width that covers the whole line; otherwise the lookups
		// would split a row the renderer already laid out.
		if line.preserveSingleRow {
			lineWrapWidth = maxInt(lineWrapWidth, len(lineRunes))
		}
		document.prefixLines = append(document.prefixLines, prefixLine)
		document.lines = append(document.lines, lineRunes)
		document.commentDecorations = append(document.commentDecorations, line.commentDecorations)
		document.lineStylePrefixes = append(document.lineStylePrefixes, lineStylePrefixes)
		document.lineHyperlinkTargets = append(document.lineHyperlinkTargets, lineHyperlinkTargets)
		document.lineWrapWidths = append(document.lineWrapWidths, lineWrapWidth)
		document.lineStartOffsets = append(document.lineStartOffsets, offset)
		document.lineStartRows = append(document.lineStartRows, rowIndex)
		for _, control := range bodyLine.controls {
			if control.image == nil {
				continue
			}
			document.images = append(document.images, detailImagePlacement{line: lineIndex, column: control.column, labels: control.image.labels, imageID: control.image.imageID, columns: control.image.columns, rows: control.image.rows})
		}

		owningHeaderLine := -1
		if line.hasOwningHeaderContext {
			owningHeaderLine = line.owningHeaderLine
		}
		if len(lineRunes) == 0 {
			document.rows = append(document.rows, detailWrappedRow{line: lineIndex, startColumn: 0, endColumn: 0, empty: true, owningHeaderLine: owningHeaderLine})
			rowIndex++
		} else if !lineWrapEnabled {
			document.rows = append(document.rows, detailWrappedRow{line: lineIndex, startColumn: 0, endColumn: len(lineRunes) - 1, text: string(lineRunes), owningHeaderLine: owningHeaderLine})
			rowIndex++
		} else {
			for startColumn := 0; startColumn < len(lineRunes); startColumn += lineWrapWidth {
				endColumnExclusive := minInt(startColumn+lineWrapWidth, len(lineRunes))
				document.rows = append(document.rows, detailWrappedRow{
					line:             lineIndex,
					startColumn:      startColumn,
					endColumn:        endColumnExclusive - 1,
					text:             string(lineRunes[startColumn:endColumnExclusive]),
					owningHeaderLine: owningHeaderLine,
				})
				rowIndex++
			}
		}

		offset += len(lineRunes)
		if lineIndex < len(lines)-1 {
			offset++
		}
	}

	if len(document.rows) == 0 {
		document.rows = append(document.rows, detailWrappedRow{line: 0, startColumn: 0, endColumn: 0, empty: true})
	}

	return document
}

func cloneStyledTextLine(line styledTextLine) styledTextLine {
	clonedLine := styledTextLine{
		runes:            append([]rune(nil), line.runes...),
		stylePrefixes:    append([]string(nil), line.stylePrefixes...),
		hyperlinkTargets: append([]string(nil), line.hyperlinkTargets...),
		controls:         make([]styledTextControl, 0, len(line.controls)),
	}
	for _, control := range line.controls {
		clonedLine.controls = append(clonedLine.controls, styledTextControl{column: control.column, image: control.image})
	}
	return clonedLine
}

func (document detailDocument) lineCount() int {
	return len(document.lines)
}

func (document detailDocument) lineLength(line int) int {
	if line < 0 || line >= len(document.lines) {
		return 0
	}

	return len(document.lines[line])
}

func (document detailDocument) prefixWidthForLine(line int) int {
	if line < 0 || line >= len(document.prefixLines) {
		return 0
	}
	// The prefix occupies terminal columns: a wide rune in the prefix would
	// leave the visible cursor column too small if counted by rune.
	return styledTextLineDisplayWidth(document.prefixLines[line])
}

func detailDocumentLineWrapWidth(width int, prefixLine styledTextLine, wrap bool) int {
	if !wrap {
		return width
	}
	// prefixLine consumes terminal columns, not runes: wide runes would leave
	// the wrap width too small if counted by rune.
	return maxInt(width-styledTextLineDisplayWidth(prefixLine), 1)
}

func (document detailDocument) wrapWidthForLine(line int) int {
	if line < 0 || line >= len(document.lineWrapWidths) || document.lineWrapWidths[line] < 1 {
		return maxInt(document.width, 1)
	}
	return document.lineWrapWidths[line]
}

func (document detailDocument) rowCount() int {
	return len(document.rows)
}

func (document detailDocument) firstPosition() detailPosition {
	return detailPosition{}
}

func (document detailDocument) lastPosition() detailPosition {
	if len(document.lines) == 0 {
		return detailPosition{}
	}

	lastLine := len(document.lines) - 1
	lastLineLength := len(document.lines[lastLine])
	if lastLineLength == 0 {
		return detailPosition{line: lastLine, column: 0}
	}

	return detailPosition{line: lastLine, column: lastLineLength - 1}
}

func (document detailDocument) clampPosition(position detailPosition) detailPosition {
	if len(document.lines) == 0 {
		return detailPosition{}
	}

	clampedLine := clampIndex(position.line, len(document.lines))
	lineLength := document.lineLength(clampedLine)
	if lineLength == 0 {
		return detailPosition{line: clampedLine, column: 0}
	}
	if position.column < 0 {
		return detailPosition{line: clampedLine, column: 0}
	}
	if position.column >= lineLength {
		return detailPosition{line: clampedLine, column: lineLength - 1}
	}

	return detailPosition{line: clampedLine, column: position.column}
}

func (document detailDocument) rowIndexForPosition(position detailPosition) int {
	position = document.clampPosition(position)
	if len(document.lineStartRows) == 0 {
		return 0
	}

	lineLength := document.lineLength(position.line)
	if lineLength == 0 || !document.wrap {
		return document.lineStartRows[position.line]
	}

	return document.lineStartRows[position.line] + (position.column / document.wrapWidthForLine(position.line))
}

func (document detailDocument) screenColumnForPosition(position detailPosition) int {
	position = document.clampPosition(position)
	if document.lineLength(position.line) == 0 {
		return 0
	}
	if !document.wrap {
		return position.column
	}

	return position.column % document.wrapWidthForLine(position.line)
}

func (document detailDocument) visualScreenColumnForPosition(position detailPosition) int {
	position = document.clampPosition(position)
	return document.prefixWidthForLine(position.line) + document.screenColumnForPosition(position)
}

func (document detailDocument) positionForRow(rowIndex int, desiredColumn int) detailPosition {
	if len(document.rows) == 0 {
		return detailPosition{}
	}

	clampedRowIndex := clampIndex(rowIndex, len(document.rows))
	row := document.rows[clampedRowIndex]
	if row.empty {
		return detailPosition{line: row.line, column: 0}
	}

	rowLength := row.endColumn - row.startColumn + 1
	clampedColumn := max(desiredColumn, 0)
	if clampedColumn >= rowLength {
		clampedColumn = rowLength - 1
	}

	return detailPosition{line: row.line, column: row.startColumn + clampedColumn}
}

func (document detailDocument) moveVertical(position detailPosition, delta int, desiredColumn int) detailPosition {
	rowIndex := document.rowIndexForPosition(position)
	if delta == 0 || len(document.rows) == 0 {
		return document.positionForRow(rowIndex+delta, desiredColumn)
	}

	targetIndex := clampInt(rowIndex+delta, 0, len(document.rows)-1)
	step := 1
	if delta < 0 {
		step = -1
	}
	targetIndex, _ = document.firstNonBorderRow(targetIndex, step)

	return document.positionForRow(targetIndex, desiredColumn)
}

// firstNonBorderRow returns a row index that is not a comment box border.
// It scans from rowIndex in the step direction. When the scan hits the edge
// on a border, it scans back the other way. ok=false means every row is a
// border; the function then returns the last scanned edge row.
func (document detailDocument) firstNonBorderRow(rowIndex int, step int) (int, bool) {
	if !document.rowIsCommentBorderRow(rowIndex) {
		return rowIndex, true
	}

	for nextIndex := rowIndex + step; nextIndex >= 0 && nextIndex < len(document.rows); nextIndex += step {
		rowIndex = nextIndex
		if !document.rowIsCommentBorderRow(nextIndex) {
			return nextIndex, true
		}
	}
	for nextIndex := rowIndex - step; nextIndex >= 0 && nextIndex < len(document.rows); nextIndex -= step {
		if !document.rowIsCommentBorderRow(nextIndex) {
			return nextIndex, true
		}
	}

	return rowIndex, false
}

// hasCommentDecorations reports whether the logical line opted in to comment
// box border handling. Out-of-range lines never opt in.
func (document detailDocument) hasCommentDecorations(line int) bool {
	if line < 0 || line >= len(document.commentDecorations) {
		return false
	}
	return document.commentDecorations[line]
}

// rowIsCommentBorderRow reports whether the row renders a comment box
// decoration row (see isCommentBorderRow). Only lines that opted in to
// comment decorations can be border rows.
func (document detailDocument) rowIsCommentBorderRow(rowIndex int) bool {
	if rowIndex < 0 || rowIndex >= len(document.rows) {
		return false
	}
	line := document.rows[rowIndex].line
	if !document.hasCommentDecorations(line) {
		return false
	}
	if line < 0 || line >= len(document.lines) {
		return false
	}
	return isCommentBorderRow(document.lines[line])
}

// clampToNonBorderRow nudges a position off a border row: prefer the next
// non-border row downward, then scan upward. Returns the position unchanged
// when no non-border row exists.
func (document detailDocument) clampToNonBorderRow(position detailPosition) detailPosition {
	position = document.clampPosition(position)
	rowIndex := document.rowIndexForPosition(position)
	if !document.rowIsCommentBorderRow(rowIndex) {
		return position
	}

	column := position.column - document.rows[rowIndex].startColumn
	if nextIndex, ok := document.firstNonBorderRow(rowIndex, 1); ok {
		return document.positionForRow(nextIndex, column)
	}

	return position
}

func (document detailDocument) moveLeft(position detailPosition) detailPosition {
	position = document.clampPosition(position)
	if position.line == 0 && position.column == 0 {
		return position
	}

	if document.lineLength(position.line) > 0 && position.column > 0 {
		return document.clampColumnToBoxContent(detailPosition{line: position.line, column: position.column - 1})
	}
	if position.line == 0 {
		return detailPosition{}
	}

	previousLine := position.line - 1
	previousLineLength := document.lineLength(previousLine)
	if previousLineLength == 0 {
		return detailPosition{line: previousLine, column: 0}
	}

	return document.clampColumnToBoxContent(detailPosition{line: previousLine, column: previousLineLength - 1})
}

func (document detailDocument) moveRight(position detailPosition) detailPosition {
	position = document.clampPosition(position)
	currentLineLength := document.lineLength(position.line)
	if currentLineLength == 0 {
		if position.line >= document.lineCount()-1 {
			return position
		}
		return document.clampColumnToBoxContent(detailPosition{line: position.line + 1, column: 0})
	}

	if position.column < currentLineLength-1 {
		return document.clampColumnToBoxContent(detailPosition{line: position.line, column: position.column + 1})
	}
	if position.line >= document.lineCount()-1 {
		return position
	}

	return document.clampColumnToBoxContent(detailPosition{line: position.line + 1, column: 0})
}

// clampColumnToBoxContent keeps horizontal motion inside the box content of a
// │ content │ row. The right at the last content character stays, the left at
// the first content character stays, and motion never crosses to a border.
func (document detailDocument) clampColumnToBoxContent(position detailPosition) detailPosition {
	if !document.hasCommentDecorations(position.line) {
		return position
	}
	if position.line < 0 || position.line >= len(document.lines) {
		return position
	}
	start, end, ok := commentBoxContentBounds(document.lines[position.line])
	if !ok {
		return position
	}

	return detailPosition{line: position.line, column: clampInt(position.column, start, end-1)}
}

func (document detailDocument) moveToRowStart(position detailPosition) detailPosition {
	row := document.rows[document.rowIndexForPosition(position)]
	if row.empty {
		return detailPosition{line: row.line, column: 0}
	}

	return detailPosition{line: row.line, column: row.startColumn}
}

func (document detailDocument) moveToRowEnd(position detailPosition) detailPosition {
	row := document.rows[document.rowIndexForPosition(position)]
	if row.empty {
		return detailPosition{line: row.line, column: 0}
	}

	return detailPosition{line: row.line, column: row.endColumn}
}

func (document detailDocument) moveToTop() detailPosition {
	return document.positionForRow(0, 0)
}

func (document detailDocument) moveToBottom() detailPosition {
	return document.positionForRow(document.rowCount()-1, 0)
}

func (document detailDocument) rowRangeForLine(line int) (int, int, bool) {
	if line < 0 || line >= len(document.lineStartRows) {
		return 0, 0, false
	}

	startRow := document.lineStartRows[line]
	if line+1 < len(document.lineStartRows) {
		return startRow, document.lineStartRows[line+1], true
	}
	return startRow, len(document.rows), true
}
