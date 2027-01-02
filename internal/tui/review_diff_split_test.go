package tui

import (
	"strings"
	"testing"

	"github.com/rivo/uniseg"
)

func TestReviewDiffSplitLayoutFor_GivenAddedFile_WhenResolving_ThenItReturnsRightOnly(t *testing.T) {
	given_file := given_splitViewFileWithChangeType(reviewDiffChangeTypeAdded)

	actual := reviewDiffSplitLayoutFor(given_file, 40, reviewDiffLineNumberWidth(given_file.Hunks))
	expected := reviewDiffSplitLayoutRightOnly

	then_reviewDiffSplitLayoutEquals(t, expected, actual)
}

func TestReviewDiffSplitLayoutFor_GivenAddedFile_WhenThePaneIsTooNarrow_ThenItFallsBackToUnified(t *testing.T) {
	given_file := given_splitViewFileWithChangeType(reviewDiffChangeTypeAdded)
	// numberWidth 1 needs 1+3+30 = 34 columns for one readable cell.

	actual := reviewDiffSplitLayoutFor(given_file, 33, reviewDiffLineNumberWidth(given_file.Hunks))
	expected := reviewDiffSplitLayoutUnified

	then_reviewDiffSplitLayoutEquals(t, expected, actual)
}

func TestReviewDiffSplitLayoutFor_GivenDeletedFile_WhenResolving_ThenItReturnsLeftOnly(t *testing.T) {
	given_file := given_splitViewFileWithChangeType(reviewDiffChangeTypeRemoved)

	actual := reviewDiffSplitLayoutFor(given_file, 40, reviewDiffLineNumberWidth(given_file.Hunks))
	expected := reviewDiffSplitLayoutLeftOnly

	then_reviewDiffSplitLayoutEquals(t, expected, actual)
}

func TestReviewDiffSplitLayoutFor_GivenNarrowWidth_WhenResolving_ThenItFallsBackToUnified(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	// numberWidth 1 needs 2*(1+3) + 2*30 + 1 = 69 columns.
	given_width := 68

	actual := reviewDiffSplitLayoutFor(given_file, given_width, reviewDiffLineNumberWidth(given_file.Hunks))
	expected := reviewDiffSplitLayoutUnified

	then_reviewDiffSplitLayoutEquals(t, expected, actual)
}

func TestReviewDiffSplitLayoutFor_GivenExactMinimumWidth_WhenResolving_ThenItReturnsSplit(t *testing.T) {
	given_file := given_splitViewModifiedFile()

	actual := reviewDiffSplitLayoutFor(given_file, 69, reviewDiffLineNumberWidth(given_file.Hunks))
	expected := reviewDiffSplitLayoutSplit

	then_reviewDiffSplitLayoutEquals(t, expected, actual)
}

func TestReviewDiffSplitLayoutFor_GivenALargeSharedNumberWidth_WhenResolving_ThenItFallsBackToUnified(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	// The file needs 69 columns on its own, but a shared width of 8 pushes the
	// pair to 2*(8+3) + 2*30 + 1 = 83 columns, so width 80 falls back.
	given_width := 80

	actual := reviewDiffSplitLayoutFor(given_file, given_width, 8)
	expected := reviewDiffSplitLayoutUnified

	then_reviewDiffSplitLayoutEquals(t, expected, actual)
}

func TestReviewDiffSplitRows_GivenMixedHunk_WhenPairing_ThenRunsPairByPositionAndContextStandsAlone(t *testing.T) {
	given_hunk := reviewDiffHunk{Lines: []reviewDiffLine{
		{Kind: reviewDiffContextLine, Text: "keep", LeftLine: 1, RightLine: 1, Side: reviewDiffLineSideBoth},
		{Kind: reviewDiffDeletionLine, Text: "old-a", LeftLine: 2, Side: reviewDiffLineSideLeft},
		{Kind: reviewDiffDeletionLine, Text: "old-b", LeftLine: 3, Side: reviewDiffLineSideLeft},
		{Kind: reviewDiffAdditionLine, Text: "new-a", RightLine: 2, Side: reviewDiffLineSideRight},
		{Kind: reviewDiffAdditionLine, Text: "new-b", RightLine: 3, Side: reviewDiffLineSideRight},
		{Kind: reviewDiffAdditionLine, Text: "new-c", RightLine: 4, Side: reviewDiffLineSideRight},
		{Kind: reviewDiffContextLine, Text: "tail", LeftLine: 4, RightLine: 5, Side: reviewDiffLineSideBoth},
	}}

	actual := reviewDiffSplitRows(given_hunk)
	expected := []reviewDiffSplitRow{
		{Left: given_hunk.Lines[0], HasLeft: true, LeftIndex: 0, Right: given_hunk.Lines[0], HasRight: true, RightIndex: 0},
		{Left: given_hunk.Lines[1], HasLeft: true, LeftIndex: 1, Right: given_hunk.Lines[3], HasRight: true, RightIndex: 3},
		{Left: given_hunk.Lines[2], HasLeft: true, LeftIndex: 2, Right: given_hunk.Lines[4], HasRight: true, RightIndex: 4},
		{Right: given_hunk.Lines[5], HasRight: true, RightIndex: 5},
		{Left: given_hunk.Lines[6], HasLeft: true, LeftIndex: 6, Right: given_hunk.Lines[6], HasRight: true, RightIndex: 6},
	}

	if len(actual) != len(expected) {
		t.Fatalf("expected %d rows, actual %d", len(expected), len(actual))
	}
	for index := range expected {
		if actual[index] != expected[index] {
			t.Fatalf("expected row %d %+v, actual %+v", index, expected[index], actual[index])
		}
	}
}

func TestReviewDiffSplitRows_GivenDeletionHeavierRun_WhenPairing_ThenTheLeftTailKeepsBlankRightCells(t *testing.T) {
	given_hunk := reviewDiffHunk{Lines: []reviewDiffLine{
		{Kind: reviewDiffDeletionLine, Text: "old-a", LeftLine: 1, Side: reviewDiffLineSideLeft},
		{Kind: reviewDiffDeletionLine, Text: "old-b", LeftLine: 2, Side: reviewDiffLineSideLeft},
		{Kind: reviewDiffAdditionLine, Text: "new-a", RightLine: 1, Side: reviewDiffLineSideRight},
	}}

	actual := reviewDiffSplitRows(given_hunk)
	expected := []reviewDiffSplitRow{
		{Left: given_hunk.Lines[0], HasLeft: true, LeftIndex: 0, Right: given_hunk.Lines[2], HasRight: true, RightIndex: 2},
		{Left: given_hunk.Lines[1], HasLeft: true, LeftIndex: 1},
	}

	if len(actual) != len(expected) {
		t.Fatalf("expected %d rows, actual %d", len(expected), len(actual))
	}
	for index := range expected {
		if actual[index] != expected[index] {
			t.Fatalf("expected row %d %+v, actual %+v", index, expected[index], actual[index])
		}
	}
}

func TestReviewDiffSplitAnchorLine_GivenPairWithAddition_WhenPickingAnchor_ThenItTargetsTheRightSide(t *testing.T) {
	given_row := reviewDiffSplitRow{
		Left:       reviewDiffLine{Kind: reviewDiffDeletionLine, Text: "old", LeftLine: 1, Side: reviewDiffLineSideLeft},
		HasLeft:    true,
		LeftIndex:  0,
		Right:      reviewDiffLine{Kind: reviewDiffAdditionLine, Text: "new", RightLine: 1, Side: reviewDiffLineSideRight},
		HasRight:   true,
		RightIndex: 1,
	}

	actual := reviewDiffSplitAnchorLine(given_row)
	expected := given_row.Right

	if actual != expected {
		t.Fatalf("expected anchor %+v, actual %+v", expected, actual)
	}
}

func TestReviewDiffSplitAnchorLine_GivenPairWithoutAddition_WhenPickingAnchor_ThenItTargetsTheLeftSide(t *testing.T) {
	given_row := reviewDiffSplitRow{
		Left:       reviewDiffLine{Kind: reviewDiffDeletionLine, Text: "old", LeftLine: 1, Side: reviewDiffLineSideLeft},
		HasLeft:    true,
		LeftIndex:  0,
		Right:      reviewDiffLine{Kind: reviewDiffContextLine, Text: "same", LeftLine: 1, RightLine: 1, Side: reviewDiffLineSideBoth},
		HasRight:   true,
		RightIndex: 1,
	}

	actual := reviewDiffSplitAnchorLine(given_row)
	expected := given_row.Left

	if actual != expected {
		t.Fatalf("expected anchor %+v, actual %+v", expected, actual)
	}
}

func TestReviewDiffSplitAnchorLine_GivenContextOnlyRow_WhenPickingAnchor_ThenItKeepsTheContextLine(t *testing.T) {
	given_row := reviewDiffSplitRow{
		Left:       reviewDiffLine{Kind: reviewDiffContextLine, Text: "same", LeftLine: 1, RightLine: 1, Side: reviewDiffLineSideBoth},
		HasLeft:    true,
		LeftIndex:  0,
		Right:      reviewDiffLine{Kind: reviewDiffContextLine, Text: "same", LeftLine: 1, RightLine: 1, Side: reviewDiffLineSideBoth},
		HasRight:   true,
		RightIndex: 0,
	}

	actual := reviewDiffSplitAnchorLine(given_row)
	expected := given_row.Left

	if actual != expected {
		t.Fatalf("expected anchor %+v, actual %+v", expected, actual)
	}
}

func TestRenderReviewDiffSplitCell_GivenShortBody_WhenRendering_ThenItPadsToContentWidth(t *testing.T) {
	given_line := reviewDiffLine{Kind: reviewDiffContextLine, Text: "short", LeftLine: 2, RightLine: 2, Side: reviewDiffLineSideBoth}

	actual := then_stripAnsiSequences(renderReviewDiffSplitCell(given_line, 2, 4, 10, "short", true, nil, false, "internal/tui/render.go"))
	expected := "   2│ short     "

	if actual != expected {
		t.Fatalf("expected cell %q, actual %q", expected, actual)
	}
}

func TestRenderReviewDiffSplitCell_GivenContinuationChunk_WhenRendering_ThenItDropsTheGutterButKeepsTheWidth(t *testing.T) {
	given_line := reviewDiffLine{Kind: reviewDiffAdditionLine, Text: "new", RightLine: 3, Side: reviewDiffLineSideRight}

	actual := then_stripAnsiSequences(renderReviewDiffSplitCell(given_line, 3, 4, 6, "tail", false, nil, false, "internal/tui/render.go"))
	expected := "    │ tail  "

	if actual != expected {
		t.Fatalf("expected cell %q, actual %q", expected, actual)
	}
}

func TestRenderReviewDiffSplitCell_GivenDeletionLine_WhenRendering_ThenTheBorderSitsBetweenTheNumberAndTheSign(t *testing.T) {
	given_line := reviewDiffLine{Kind: reviewDiffDeletionLine, Text: "old", LeftLine: 7, Side: reviewDiffLineSideLeft}

	actual := then_stripAnsiSequences(renderReviewDiffSplitCell(given_line, 7, 3, 5, "old", true, nil, false, "internal/tui/render.go"))
	expected := "  7│-old  "

	if actual != expected {
		t.Fatalf("expected cell %q, actual %q", expected, actual)
	}
}

func TestReviewDiffSplitBodyChunks_GivenWrapOn_WhenBodyFitsOneColumn_ThenItReturnsOneChunk(t *testing.T) {
	actual := reviewDiffSplitBodyChunks("keep", 10, true)
	expected := []reviewDiffSplitChunk{{text: "keep"}}

	if len(actual) != len(expected) || actual[0] != expected[0] {
		t.Fatalf("expected chunks %v, actual %v", expected, actual)
	}
}

func TestReviewDiffSplitBodyChunks_GivenWrapOn_WhenBodyIsTooLong_ThenItSplitsWithoutLosingRunes(t *testing.T) {
	given_text := "abcdefghij"

	actual := reviewDiffSplitBodyChunks(given_text, 4, true)
	expected := []reviewDiffSplitChunk{
		{text: "abcd", runeStart: 0},
		{text: "efgh", runeStart: 4},
		{text: "ij", runeStart: 8},
	}

	if len(actual) != len(expected) {
		t.Fatalf("expected %d chunks, actual %d (%v)", len(expected), len(actual), actual)
	}
	for index := range expected {
		if actual[index] != expected[index] {
			t.Fatalf("expected chunk %d %+v, actual %+v", index, expected[index], actual[index])
		}
	}
	joined := ""
	for _, chunk := range actual {
		joined += chunk.text
	}
	if joined != given_text {
		t.Fatalf("expected chunks to preserve %q, actual %q", given_text, joined)
	}
}

func TestReviewDiffSplitBodyChunks_GivenWideRunes_WhenBodyWraps_ThenChunksSplitOnDisplayWidth(t *testing.T) {
	// Four runes of two display columns each; a 5-column window fits two
	// runes per chunk, not the five a rune count would allow.
	given_text := "你好世界"

	actual := reviewDiffSplitBodyChunks(given_text, 5, true)
	expected := []reviewDiffSplitChunk{
		{text: "你好", runeStart: 0},
		{text: "世界", runeStart: 2},
	}

	if len(actual) != len(expected) {
		t.Fatalf("expected %d chunks, actual %d (%v)", len(expected), len(actual), actual)
	}
	for index := range expected {
		if actual[index] != expected[index] {
			t.Fatalf("expected chunk %d %+v, actual %+v", index, expected[index], actual[index])
		}
	}
}

func TestReviewDiffSplitBodyChunks_GivenWrapOff_WhenBodyIsTooLong_ThenItClipsToOneChunk(t *testing.T) {
	actual := reviewDiffSplitBodyChunks("abcdefghij", 4, false)
	expected := []reviewDiffSplitChunk{{text: "abcd"}}

	if len(actual) != len(expected) || actual[0] != expected[0] {
		t.Fatalf("expected chunks %v, actual %v", expected, actual)
	}
}

func TestReviewDiffSplitRenderedRows_GivenBothBodiesLong_WhenWrapOn_ThenEveryRowKeepsTheSeparatorColumnAligned(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_left := reviewDiffLine{Kind: reviewDiffDeletionLine, Text: strings.Repeat("L", 25), LeftLine: 2, Side: reviewDiffLineSideLeft}
	given_right := reviewDiffLine{Kind: reviewDiffAdditionLine, Text: strings.Repeat("R", 25), RightLine: 2, Side: reviewDiffLineSideRight}
	given_splitRow := reviewDiffSplitRow{Left: given_left, HasLeft: true, LeftIndex: 0, Right: given_right, HasRight: true, RightIndex: 1}
	// Width 60 gives a 22-column body; both 25-rune bodies wrap into two rows.
	given_separatorColumn := reviewDiffSplitContentWidth(4, 60) + 4 + 1 + 1

	actual := reviewDiffSplitRenderedRows(given_file, given_splitRow, reviewDiffSplitLayoutSplit, 4, 60, true, nil, false)

	if len(actual) < 2 {
		t.Fatalf("expected wrapped rows, actual %d", len(actual))
	}
	for _, row := range actual {
		then_reviewDiffSplitRowHasBarAt(t, row, 4, "gutter border")
		then_reviewDiffSplitRowHasSeparatorAtDisplayColumn(t, row, given_separatorColumn)
	}
}

// then_reviewDiffSplitRowHasSeparatorAtDisplayColumn checks the middle
// separator at a display column, because wide runes make rune indexes lag
// behind terminal columns.
func then_reviewDiffSplitRowHasSeparatorAtDisplayColumn(t *testing.T, row reviewDiffRenderedRow, expectedColumn int) {
	t.Helper()

	stripped := then_stripAnsiSequences(row.Text)
	column := 0
	for _, r := range stripped {
		if column == expectedColumn {
			if r != '│' {
				t.Fatalf("expected separator at display column %d, actual %q", expectedColumn, stripped)
			}
			return
		}
		column += uniseg.StringWidth(string(r))
	}
	t.Fatalf("expected separator at display column %d, row ends at column %d: %q", expectedColumn, column, stripped)
}

func then_reviewDiffSplitRowHasBarAt(t *testing.T, row reviewDiffRenderedRow, expectedColumn int, label string) {
	t.Helper()

	// '│' is multi-byte, so compare decoded runes, not raw bytes.
	columns := []rune(then_stripAnsiSequences(row.Text))
	if expectedColumn >= len(columns) || columns[expectedColumn] != '│' {
		t.Fatalf("expected %s at column %d, actual %q", label, expectedColumn, string(columns))
	}
}

func TestReviewDiffSplitRenderedRows_GivenOneSideShorter_WhenWrapOn_ThenRowsStayAlignedWithBlankGutter(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_left := reviewDiffLine{Kind: reviewDiffDeletionLine, Text: strings.Repeat("L", 25), LeftLine: 2, Side: reviewDiffLineSideLeft}
	given_right := reviewDiffLine{Kind: reviewDiffAdditionLine, Text: "short", RightLine: 2, Side: reviewDiffLineSideRight}
	given_splitRow := reviewDiffSplitRow{Left: given_left, HasLeft: true, LeftIndex: 0, Right: given_right, HasRight: true, RightIndex: 1}
	given_separatorColumn := reviewDiffSplitContentWidth(4, 60) + 4 + 1 + 1

	actual := reviewDiffSplitRenderedRows(given_file, given_splitRow, reviewDiffSplitLayoutSplit, 4, 60, true, nil, false)

	if len(actual) < 2 {
		t.Fatalf("expected wrapped rows, actual %d", len(actual))
	}
	for _, row := range actual {
		then_reviewDiffSplitRowHasBarAt(t, row, 4, "gutter border")
		then_reviewDiffSplitRowHasBarAt(t, row, given_separatorColumn, "separator")
	}
}

func TestReviewDiffSplitRenderedRows_GivenBlankLeftSide_WhenRendering_ThenTheLeftGutterBorderStaysContinuous(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_right := reviewDiffLine{Kind: reviewDiffAdditionLine, Text: "new", RightLine: 2, Side: reviewDiffLineSideRight}
	// A pair where the left side ran out of lines keeps the right body, while
	// the left cell falls back to a blank cell.
	given_splitRow := reviewDiffSplitRow{Right: given_right, HasRight: true, RightIndex: 1}

	actual := reviewDiffSplitRenderedRows(given_file, given_splitRow, reviewDiffSplitLayoutSplit, 4, 60, true, nil, false)

	if len(actual) != 1 {
		t.Fatalf("expected one row, actual %d", len(actual))
	}
	then_reviewDiffSplitRowHasBarAt(t, actual[0], 4, "gutter border")
}

func TestReviewDiffSplitRenderedRows_GivenWrapOff_WhenBodyIsTooLong_ThenItEmitsOneClippedRow(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_left := reviewDiffLine{Kind: reviewDiffDeletionLine, Text: strings.Repeat("L", 25), LeftLine: 2, Side: reviewDiffLineSideLeft}
	given_right := reviewDiffLine{Kind: reviewDiffAdditionLine, Text: strings.Repeat("R", 25), RightLine: 2, Side: reviewDiffLineSideRight}
	given_splitRow := reviewDiffSplitRow{Left: given_left, HasLeft: true, LeftIndex: 0, Right: given_right, HasRight: true, RightIndex: 1}

	actual := reviewDiffSplitRenderedRows(given_file, given_splitRow, reviewDiffSplitLayoutSplit, 4, 60, false, nil, false)

	if len(actual) != 1 {
		t.Fatalf("expected one clipped row, actual %d", len(actual))
	}
}

func TestReviewDiffSplitRenderedRows_GivenWideBodies_WhenWrapOn_ThenTheSeparatorColumnStaysAligned(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_left := reviewDiffLine{Kind: reviewDiffDeletionLine, Text: strings.Repeat("消", 12), LeftLine: 2, Side: reviewDiffLineSideLeft}
	given_right := reviewDiffLine{Kind: reviewDiffAdditionLine, Text: strings.Repeat("加", 12), RightLine: 2, Side: reviewDiffLineSideRight}
	given_splitRow := reviewDiffSplitRow{Left: given_left, HasLeft: true, LeftIndex: 0, Right: given_right, HasRight: true, RightIndex: 1}
	// Width 60 gives a 22-column body; twelve wide runes span 24 columns, so
	// both sides wrap into two rows and the separator must stay at column 28.
	given_separatorColumn := reviewDiffSplitContentWidth(4, 60) + 4 + 1 + 1

	actual := reviewDiffSplitRenderedRows(given_file, given_splitRow, reviewDiffSplitLayoutSplit, 4, 60, true, nil, false)

	if len(actual) != 2 {
		t.Fatalf("expected two wrapped rows, actual %d", len(actual))
	}
	for _, row := range actual {
		then_reviewDiffSplitRowHasBarAt(t, row, 4, "gutter border")
		then_reviewDiffSplitRowHasSeparatorAtDisplayColumn(t, row, given_separatorColumn)
	}
}

func TestReviewDiffSplitBodyStartColumn_GivenTwoColumnLayout_WhenComputing_ThenItCoversBothGuttersAndTheSeparator(t *testing.T) {
	given_numberWidth := 4
	given_contentWidth := reviewDiffSplitContentWidth(given_numberWidth, 60)

	// Left cell (number, border, sign, body) + separator + right gutter
	// (number, border).
	actual := reviewDiffSplitBodyStartColumn(given_numberWidth, given_contentWidth)
	expected := (given_numberWidth + 1 + 1 + given_contentWidth) + 1 + (given_numberWidth + 1)

	if actual != expected {
		t.Fatalf("expected body start %d, actual %d", expected, actual)
	}
}

func TestReviewDiffDetailDocument_GivenSplitRows_WhenBuildingTheDocument_ThenThePrefixHoldsBothGutters(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_rows := buildReviewDiffSplitFileRows(given_file, nil, 80, false, nil, "")

	given_document := newReviewDiffDetailDocumentWithWordWrap(given_rows, 80, false)
	lineIndex, actualLine := given_detailDocumentLineContaining(t, given_document, "+new")

	actualPrefix := string(given_document.prefixLines[lineIndex].runes)
	if strings.ContainsRune(actualLine, '│') {
		t.Fatalf("expected the body to stay out of the gutters, actual %q", actualLine)
	}
	if !strings.HasPrefix(actualPrefix, "2│-old") {
		t.Fatalf("expected the left cell in the prefix, actual %q", actualPrefix)
	}
	if !strings.HasSuffix(actualPrefix, "│2│") {
		t.Fatalf("expected the separator and the right gutter in the prefix, actual %q", actualPrefix)
	}
}

func TestReviewDiffDetailDocument_GivenSplitRows_WhenMovingRightAcrossTheRow_ThenTheCursorNeverRestsOnAGutter(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_rows := buildReviewDiffSplitFileRows(given_file, nil, 80, false, nil, "")

	given_document := newReviewDiffDetailDocumentWithWordWrap(given_rows, 80, false)
	lineIndex, _ := given_detailDocumentLineContaining(t, given_document, "+new")

	given_cursor := detailPosition{line: lineIndex, column: 0}
	for column := 0; column < given_document.lineLength(lineIndex); column++ {
		given_cursor = given_document.moveRight(given_cursor)
		actualRune := given_document.lines[lineIndex][given_cursor.column]
		if actualRune == '│' || (actualRune == ' ' && given_cursor.column == 0) {
			t.Fatalf("expected the cursor to rest on body text at column %d, actual %q", given_cursor.column, string(actualRune))
		}
	}
}

func TestReviewDiffFilesLineNumberWidth_GivenFilesWithDifferentMaxLineNumbers_WhenComputing_ThenItReturnsTheDocumentWideMaximum(t *testing.T) {
	given_small := given_splitViewModifiedFile()
	given_large := given_splitViewModifiedFile()
	given_large.Hunks = []reviewDiffHunk{{Lines: []reviewDiffLine{
		{Kind: reviewDiffContextLine, Text: "keep", LeftLine: 1, RightLine: 1, Side: reviewDiffLineSideBoth},
		{Kind: reviewDiffAdditionLine, Text: "new", RightLine: 1200, Side: reviewDiffLineSideRight},
	}}}

	actual := reviewDiffFilesLineNumberWidth([]reviewDiffFile{given_small, given_large})
	expected := reviewDiffLineNumberWidth(given_large.Hunks)

	if actual != expected {
		t.Fatalf("expected shared number width %d, actual %d", expected, actual)
	}
}

func given_splitViewModifiedFile() reviewDiffFile {
	return reviewDiffFile{
		Path:       "internal/tui/render.go",
		ChangeType: reviewDiffChangeTypeModified,
		Hunks: []reviewDiffHunk{{Lines: []reviewDiffLine{
			{Kind: reviewDiffContextLine, Text: "keep", LeftLine: 1, RightLine: 1, Side: reviewDiffLineSideBoth},
			{Kind: reviewDiffDeletionLine, Text: "old", LeftLine: 2, Side: reviewDiffLineSideLeft},
			{Kind: reviewDiffAdditionLine, Text: "new", RightLine: 2, Side: reviewDiffLineSideRight},
		}}},
	}
}

func given_splitViewFileWithChangeType(changeType reviewDiffChangeType) reviewDiffFile {
	file := given_splitViewModifiedFile()
	file.ChangeType = changeType
	return file
}

func then_reviewDiffSplitLayoutEquals(t *testing.T, expected reviewDiffSplitLayout, actual reviewDiffSplitLayout) {
	t.Helper()
	if expected != actual {
		t.Fatalf("expected layout %d, actual %d", expected, actual)
	}
}

func TestReviewDiffSplitSingleContentWidth_GivenNumberWidthAndPaneWidth_WhenComputing_ThenItSubtractsTheGutter(t *testing.T) {
	actual := reviewDiffSplitSingleContentWidth(3, 40)
	expected := 40 - (3 + 3)

	if actual != expected {
		t.Fatalf("expected single content width %d, actual %d", expected, actual)
	}
}

func TestReviewDiffSplitSingleContentWidth_GivenANarrowPane_WhenComputing_ThenItNeverGoesBelowZero(t *testing.T) {
	actual := reviewDiffSplitSingleContentWidth(5, 4)
	expected := 0

	if actual != expected {
		t.Fatalf("expected single content width %d, actual %d", expected, actual)
	}
}

func TestReviewDiffSplitRenderedRows_GivenRightOnlyLayout_WhenRenderingAnAddition_ThenItRendersTheRightColumnWithThePlusSign(t *testing.T) {
	given_file := given_splitViewFileWithChangeType(reviewDiffChangeTypeAdded)
	given_line := reviewDiffLine{Kind: reviewDiffAdditionLine, Text: "new", RightLine: 2, Side: reviewDiffLineSideRight}
	given_splitRow := reviewDiffSplitRow{Right: given_line, HasRight: true, RightIndex: 0}

	actual := reviewDiffSplitRenderedRows(given_file, given_splitRow, reviewDiffSplitLayoutRightOnly, 1, 40, false, nil, false)

	if len(actual) != 1 {
		t.Fatalf("expected one row, actual %d", len(actual))
	}
	stripped := then_stripAnsiSequences(actual[0].Text)
	if !strings.HasPrefix(stripped, "2│+new") {
		t.Fatalf("expected the right cell to start with %q, actual %q", "2│+new", stripped)
	}
	// One-column layout has a single cell border and no middle separator.
	if count := strings.Count(stripped, "│"); count != 1 {
		t.Fatalf("expected a single column border, actual %d separators in %q", count, stripped)
	}
}

func TestReviewDiffSplitRenderedRows_GivenLeftOnlyLayout_WhenRenderingADeletion_ThenItRendersTheLeftColumnWithTheMinusSign(t *testing.T) {
	given_file := given_splitViewFileWithChangeType(reviewDiffChangeTypeRemoved)
	given_line := reviewDiffLine{Kind: reviewDiffDeletionLine, Text: "old", LeftLine: 3, Side: reviewDiffLineSideLeft}
	given_splitRow := reviewDiffSplitRow{Left: given_line, HasLeft: true, LeftIndex: 0}

	actual := reviewDiffSplitRenderedRows(given_file, given_splitRow, reviewDiffSplitLayoutLeftOnly, 1, 40, false, nil, false)

	if len(actual) != 1 {
		t.Fatalf("expected one row, actual %d", len(actual))
	}
	stripped := then_stripAnsiSequences(actual[0].Text)
	if !strings.HasPrefix(stripped, "3│-old") {
		t.Fatalf("expected the left cell to start with %q, actual %q", "3│-old", stripped)
	}
	if count := strings.Count(stripped, "│"); count != 1 {
		t.Fatalf("expected a single column border, actual %d separators in %q", count, stripped)
	}
}

func TestReviewDiffSplitRowMatchesAnyThread_GivenTheThreadOnEitherSide_WhenMatching_ThenItMatchesTheRow(t *testing.T) {
	given_left := reviewDiffLine{Kind: reviewDiffDeletionLine, Text: "old", LeftLine: 5, Side: reviewDiffLineSideLeft}
	given_right := reviewDiffLine{Kind: reviewDiffAdditionLine, Text: "new", RightLine: 7, Side: reviewDiffLineSideRight}
	given_splitRow := reviewDiffSplitRow{Left: given_left, HasLeft: true, LeftIndex: 0, Right: given_right, HasRight: true, RightIndex: 1}
	given_leftThread := reviewDiffThread{ID: "left", Line: 5, Side: reviewDiffLineSideLeft}
	given_rightThread := reviewDiffThread{ID: "right", Line: 7, Side: reviewDiffLineSideRight}
	given_otherThread := reviewDiffThread{ID: "other", Line: 99, Side: reviewDiffLineSideRight}

	if !reviewDiffSplitRowMatchesAnyThread(given_splitRow, given_leftThread) {
		t.Fatal("expected the row to match a thread anchored on the left line")
	}
	if !reviewDiffSplitRowMatchesAnyThread(given_splitRow, given_rightThread) {
		t.Fatal("expected the row to match a thread anchored on the right line")
	}
	if reviewDiffSplitRowMatchesAnyThread(given_splitRow, given_otherThread) {
		t.Fatal("expected the row to ignore a thread anchored on another line")
	}
}

func TestBuildReviewDiffSplitFileContentRows_GivenAThreadOnADiffLine_WhenRendering_ThenItRendersTheThreadBlockAndNoOrphanNote(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_file.Threads = []reviewDiffThread{{ID: "thread-1", Line: 2, Side: reviewDiffLineSideRight}}

	actual := buildReviewDiffSplitFileContentRows(given_file, nil, 100, false, reviewDiffLineNumberWidth(given_file.Hunks), nil, "")

	if then_splitRowsContainText(actual, "Inline discussion without visible diff context.") {
		t.Fatal("expected no orphan-thread note when the thread matches a diff line")
	}
	if reviewDiffThreadHeaderLineIndex(actual, "thread-1") < 0 {
		t.Fatal("expected the matched thread block to render")
	}
}

func TestBuildReviewDiffSplitFileContentRows_GivenAThreadOffEveryDiffLine_WhenRendering_ThenItAddsTheOrphanNoteAndTheThreadBlock(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_file.Threads = []reviewDiffThread{{ID: "thread-orphan", Line: 99, Side: reviewDiffLineSideRight}}

	actual := buildReviewDiffSplitFileContentRows(given_file, nil, 100, false, reviewDiffLineNumberWidth(given_file.Hunks), nil, "")

	if !then_splitRowsContainText(actual, "Inline discussion without visible diff context.") {
		t.Fatal("expected the orphan-thread note")
	}
	if reviewDiffThreadHeaderLineIndex(actual, "thread-orphan") < 0 {
		t.Fatal("expected the orphan thread block to render")
	}
}

func TestBuildReviewDiffSplitFileContentRows_GivenNarrowWidth_WhenRendering_ThenItFallsBackToUnifiedRows(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	// Below the 69-column minimum for a split pair, the file renders unified.
	given_width := 50

	actual := buildReviewDiffSplitFileContentRows(given_file, nil, given_width, false, reviewDiffLineNumberWidth(given_file.Hunks), nil, "")

	if len(actual) == 0 {
		t.Fatal("expected unified fallback rows")
	}
	for _, row := range actual {
		if row.Kind == reviewDiffRenderedRowKindDiffLine && row.SplitBodyStartColumn != 0 {
			t.Fatalf("expected unified fallback rows to carry no split prefix, actual %+v", row)
		}
	}
}

func TestReviewDiffSplitAnchorLine_GivenOnlyARightContextLine_WhenPickingAnchor_ThenItFallsBackToTheRightLine(t *testing.T) {
	given_row := reviewDiffSplitRow{
		Right:      reviewDiffLine{Kind: reviewDiffContextLine, Text: "same", LeftLine: 1, RightLine: 1, Side: reviewDiffLineSideBoth},
		HasRight:   true,
		RightIndex: 0,
	}

	actual := reviewDiffSplitAnchorLine(given_row)
	expected := given_row.Right

	if actual != expected {
		t.Fatalf("expected anchor %+v, actual %+v", expected, actual)
	}
}

func TestReviewDiffSplitChunkRanges_GivenARangeSpanningTwoChunks_WhenClipping_ThenItSplitsAndShiftsToChunkLocalOffsets(t *testing.T) {
	given_ranges := []styledRuneRange{{start: 2, end: 6, prefix: "x"}}

	// The chunk window [4, 8) keeps runes 4 and 5, shifted to local offsets 0 and 1.
	actual := reviewDiffSplitChunkRanges(given_ranges, reviewDiffSplitChunk{text: "efgh", runeStart: 4})
	expected := []styledRuneRange{{start: 0, end: 2, prefix: "x"}}

	if len(actual) != len(expected) || actual[0] != expected[0] {
		t.Fatalf("expected %+v, actual %+v", expected, actual)
	}
}

func TestReviewDiffSplitChunkRanges_GivenARangeOutsideTheChunk_WhenClipping_ThenItDropsTheRange(t *testing.T) {
	given_ranges := []styledRuneRange{{start: 0, end: 2, prefix: "x"}}

	actual := reviewDiffSplitChunkRanges(given_ranges, reviewDiffSplitChunk{text: "efgh", runeStart: 4})

	if len(actual) != 0 {
		t.Fatalf("expected no ranges, actual %+v", actual)
	}
}

func then_splitRowsContainText(rows []reviewDiffRenderedRow, substring string) bool {
	for _, row := range rows {
		if strings.Contains(then_stripAnsiSequences(row.Text), substring) {
			return true
		}
	}
	return false
}

func TestBuildReviewDiffSplitFileContentRows_GivenAThreadInTwoColumnSplit_WhenRendering_ThenTheBlockAlignsWithTheRightBodyAndDrawsGutterBorders(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_file.Threads = []reviewDiffThread{{ID: "thread-1", Line: 2, Side: reviewDiffLineSideRight}}
	// numberWidth 1, width 100: contentWidth 45, right body starts at column 51.
	given_width := 100
	given_numberWidth := reviewDiffLineNumberWidth(given_file.Hunks)
	given_contentWidth := reviewDiffSplitContentWidth(given_numberWidth, given_width)
	expectedPrefix := reviewDiffSplitBodyStartColumn(given_numberWidth, given_contentWidth)
	leftBorderColumn := given_numberWidth
	separatorColumn := given_numberWidth + given_contentWidth + 2
	rightBorderColumn := expectedPrefix - 1

	actual := buildReviewDiffSplitFileContentRows(given_file, nil, given_width, false, reviewDiffLineNumberWidth(given_file.Hunks), nil, "")

	headerFound := false
	for _, row := range actual {
		if row.Thread == nil || row.Thread.ID != "thread-1" {
			continue
		}
		headerFound = true
		stripped := []rune(then_stripAnsiSequences(row.Text))
		if row.GutterRailColumns != expectedPrefix {
			t.Fatalf("expected prefix width %d, actual %d", expectedPrefix, row.GutterRailColumns)
		}
		for _, column := range []int{leftBorderColumn, separatorColumn, rightBorderColumn} {
			if column >= len(stripped) || stripped[column] != '│' {
				t.Fatalf("expected a gutter border at column %d, actual %q", column, string(stripped))
			}
		}
	}
	if !headerFound {
		t.Fatal("expected the thread block to render")
	}
}

func TestBuildReviewDiffSplitFileContentRows_GivenANarrowRightCell_WhenRendering_ThenTheThreadFallsBackToFullWidth(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_file.Threads = []reviewDiffThread{{ID: "thread-1", Line: 2, Side: reviewDiffLineSideRight}}
	// Width 69 is the split minimum; the right cell cannot hold a 44-column box.
	given_width := 69

	actual := buildReviewDiffSplitFileContentRows(given_file, nil, given_width, false, reviewDiffLineNumberWidth(given_file.Hunks), nil, "")

	headerFound := false
	for _, row := range actual {
		if row.Thread == nil || row.Thread.ID != "thread-1" {
			continue
		}
		headerFound = true
		if row.GutterRailColumns != 0 {
			t.Fatalf("expected the fallback block to carry no prefix, actual %d", row.GutterRailColumns)
		}
		if stripped := then_stripAnsiSequences(row.Text); strings.HasPrefix(stripped, " ") {
			t.Fatalf("expected the fallback block to start flush left, actual %q", stripped)
		}
	}
	if !headerFound {
		t.Fatal("expected the thread block to render")
	}
}

func TestBuildReviewDiffSplitFileContentRows_GivenAThreadInASingleColumnLayout_WhenRendering_ThenTheRailAlignsWithTheCellBorder(t *testing.T) {
	given_file := given_splitViewFileWithChangeType(reviewDiffChangeTypeAdded)
	given_file.Threads = []reviewDiffThread{{ID: "thread-1", Line: 2, Side: reviewDiffLineSideRight}}
	given_numberWidth := reviewDiffLineNumberWidth(given_file.Hunks)

	actual := buildReviewDiffSplitFileContentRows(given_file, nil, 100, false, reviewDiffLineNumberWidth(given_file.Hunks), nil, "")

	headerFound := false
	for _, row := range actual {
		if row.Thread == nil || row.Thread.ID != "thread-1" {
			continue
		}
		headerFound = true
		stripped := then_stripAnsiSequences(row.Text)
		if !strings.HasPrefix(stripped, strings.Repeat(" ", given_numberWidth)+"│") {
			t.Fatalf("expected the rail at column %d, actual %q", given_numberWidth, stripped)
		}
		if row.GutterRailColumns != given_numberWidth+1 {
			t.Fatalf("expected prefix width %d, actual %d", given_numberWidth+1, row.GutterRailColumns)
		}
	}
	if !headerFound {
		t.Fatal("expected the thread block to render")
	}
}

func TestBuildReviewDiffSplitFileContentRows_GivenAnOrphanThread_WhenRendering_ThenTheNoteAndBlockAlignWithTheRightBody(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_file.Threads = []reviewDiffThread{{ID: "thread-orphan", Line: 99, Side: reviewDiffLineSideRight}}
	given_width := 100
	given_numberWidth := reviewDiffLineNumberWidth(given_file.Hunks)
	given_contentWidth := reviewDiffSplitContentWidth(given_numberWidth, given_width)
	expectedPrefix := reviewDiffSplitBodyStartColumn(given_numberWidth, given_contentWidth)

	actual := buildReviewDiffSplitFileContentRows(given_file, nil, given_width, false, reviewDiffLineNumberWidth(given_file.Hunks), nil, "")

	noteFound := false
	headerFound := false
	for _, row := range actual {
		stripped := then_stripAnsiSequences(row.Text)
		if strings.Contains(stripped, "Inline discussion without visible diff context.") {
			noteFound = true
			if row.GutterRailColumns != expectedPrefix {
				t.Fatalf("expected the note prefix width %d, actual %d", expectedPrefix, row.GutterRailColumns)
			}
		}
		if row.Thread != nil && row.Thread.ID == "thread-orphan" && row.Kind == reviewDiffRenderedRowKindInlineCommentHeader {
			headerFound = true
			if row.GutterRailColumns != expectedPrefix {
				t.Fatalf("expected prefix width %d, actual %d", expectedPrefix, row.GutterRailColumns)
			}
		}
	}
	if !noteFound {
		t.Fatal("expected the orphan-thread note")
	}
	if !headerFound {
		t.Fatal("expected the orphan thread block to render")
	}
}

func TestReviewDiffSplitBodyChunks_GivenEmojiWithJoiner_WhenClipping_ThenTheClusterStaysWhole(t *testing.T) {
	// GIVEN a body that starts with a multi-rune grapheme cluster
	given_text := "👩‍💻abc"
	given_width := 2

	// WHEN the wrap-off path clips the body
	actual := reviewDiffSplitBodyChunks(given_text, given_width, false)

	// THEN the clip keeps the complete cluster and drops the overflow
	expected := []reviewDiffSplitChunk{{text: "👩‍💻"}}
	if len(actual) != len(expected) || actual[0] != expected[0] {
		t.Fatalf("expected chunks %v, actual %v", expected, actual)
	}
}

func TestReviewDiffSplitBodyChunks_GivenCombiningAccent_WhenWrapping_ThenTheAccentStaysWithItsBase(t *testing.T) {
	// GIVEN a base rune followed by a zero-width combining accent
	given_text := "e\u0301abc"

	// WHEN the wrap path splits at width 2
	actual := reviewDiffSplitBodyChunks(given_text, 2, true)

	// THEN the first chunk keeps the base rune and its accent, width 1
	expected := []reviewDiffSplitChunk{
		{text: "e\u0301a", runeStart: 0},
		{text: "bc", runeStart: 3},
	}
	if len(actual) != len(expected) {
		t.Fatalf("expected %d chunks, actual %d (%v)", len(expected), len(actual), actual)
	}
	for index := range expected {
		if actual[index] != expected[index] {
			t.Fatalf("expected chunk %d %+v, actual %+v", index, expected[index], actual[index])
		}
	}
}

func TestReviewDiffSplitBodyChunks_GivenWideText_WhenRejoiningWrappedChunks_ThenTheOriginalTextIsRecovered(t *testing.T) {
	given_text := "👩‍💻消e\u0301XYZ"

	actual := reviewDiffSplitBodyChunks(given_text, 3, true)

	joined := strings.Builder{}
	for _, chunk := range actual {
		joined.WriteString(chunk.text)
	}
	expected := given_text
	if joined.String() != expected {
		t.Fatalf("expected rejoin %q, actual %q", expected, joined.String())
	}
}

func TestSplitPrefixRuneOffset_GivenWideRunesInPrefix_WhenConvertingColumns_ThenItReturnsTheRuneOffset(t *testing.T) {
	given_line := firstStyledTextLineFromText(styleText("消消", "") + "abc")

	// The prefix covers 4 display columns: both wide runes.
	actual := splitPrefixRuneOffset(given_line, 4)
	expected := 2

	if actual != expected {
		t.Fatalf("expected rune offset %d, actual %d", expected, actual)
	}
}

func TestSplitPrefixRuneOffset_GivenANarrowPrefix_WhenConvertingColumns_ThenItMatchesTheRuneCount(t *testing.T) {
	given_line := firstStyledTextLineFromText("1│-")

	actual := splitPrefixRuneOffset(given_line, 3)
	expected := 3

	if actual != expected {
		t.Fatalf("expected rune offset %d, actual %d", expected, actual)
	}
}

func TestReviewDiffDetailDocument_GivenWideLeftCell_WhenBuildingTheDocument_ThenTheRightBodyStaysSelectable(t *testing.T) {
	// GIVEN a split pair whose left cell holds wide runes
	given_file := given_splitViewModifiedFile()
	given_pair := reviewDiffSplitRow{
		Left:       reviewDiffLine{Kind: reviewDiffDeletionLine, Text: "消消", LeftLine: 1, Side: reviewDiffLineSideLeft},
		HasLeft:    true,
		LeftIndex:  0,
		Right:      reviewDiffLine{Kind: reviewDiffAdditionLine, Text: "abc", RightLine: 1, Side: reviewDiffLineSideRight},
		HasRight:   true,
		RightIndex: 1,
	}
	given_rows := reviewDiffSplitRenderedRows(given_file, given_pair, reviewDiffSplitLayoutSplit, 2, 100, true, nil, false)

	// WHEN the document builds from the split rows
	given_document := newReviewDiffDetailDocumentWithWordWrap(given_rows, 100, true)
	lineIndex, _ := given_detailDocumentLineContaining(t, given_document, "abc")
	actual := string(given_document.lines[lineIndex])

	// THEN the prefix stops at the separator and the body keeps +abc whole
	expected := "+abc"
	if !strings.HasPrefix(actual, expected) {
		t.Fatalf("expected the body to start with %q, actual %q", expected, actual)
	}
}

func TestBuildReviewDiffSplitFileContentRows_GivenASplitLayout_WhenRendering_ThenEveryRowIsPrewrapped(t *testing.T) {
	given_file := given_splitViewModifiedFile()

	actual := buildReviewDiffSplitFileContentRows(given_file, nil, 100, true, reviewDiffLineNumberWidth(given_file.Hunks), nil, "")

	expected := true
	if len(actual) == 0 {
		t.Fatal("expected rendered rows")
	}
	for index, row := range actual {
		if row.Prewrapped != expected {
			t.Fatalf("expected row %d to be prewrapped, actual %+v", index, row)
		}
	}
}

func TestBuildReviewDiffSplitFileContentRows_GivenTheUnifiedFallback_WhenRendering_ThenRowsAreNotPrewrapped(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	// Below the 69-column minimum for a split pair, the file renders unified.
	given_width := 50

	actual := buildReviewDiffSplitFileContentRows(given_file, nil, given_width, true, reviewDiffLineNumberWidth(given_file.Hunks), nil, "")

	expected := false
	for index, row := range actual {
		if row.Prewrapped != expected {
			t.Fatalf("expected fallback row %d to stay wrappable, actual %+v", index, row)
		}
	}
}

func TestReviewDiffDetailDocument_GivenPrewrappedSplitRows_WhenWordWrapIsOn_ThenTheRendererLayoutWins(t *testing.T) {
	// GIVEN a split row whose body wraps into two chunks at render time
	given_file := given_splitViewModifiedFile()
	given_pair := reviewDiffSplitRow{
		Left:       reviewDiffLine{Kind: reviewDiffDeletionLine, Text: strings.Repeat("L", 25), LeftLine: 2, Side: reviewDiffLineSideLeft},
		HasLeft:    true,
		LeftIndex:  0,
		Right:      reviewDiffLine{Kind: reviewDiffAdditionLine, Text: strings.Repeat("R", 25), RightLine: 2, Side: reviewDiffLineSideRight},
		HasRight:   true,
		RightIndex: 1,
	}
	given_rows := reviewDiffSplitRenderedRows(given_file, given_pair, reviewDiffSplitLayoutSplit, 2, 60, true, nil, false)
	if len(given_rows) != 2 {
		t.Fatalf("expected two wrapped render rows, actual %d", len(given_rows))
	}

	// WHEN the document builds with the user word wrap on
	given_document := newReviewDiffDetailDocumentWithWordWrap(given_rows, 60, true)

	// THEN each render row stays on one document row: no double wrapping
	expected := 2
	if actual := given_document.rowCount(); actual != expected {
		t.Fatalf("expected %d document rows, actual %d", expected, actual)
	}
}
