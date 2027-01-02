package tui

import (
	"strings"

	"github.com/l-lin/lazygh/internal/theme"
	"github.com/rivo/uniseg"
)

// reviewDiffSplitContentWidth returns the body width of one split column.
// The pair is [left cell][│][right cell] and each cell is
// [number][space][sign][body].
func reviewDiffSplitContentWidth(numberWidth int, width int) int {
	return (width - 1 - 2*(numberWidth+3)) / 2
}

// reviewDiffSplitSingleContentWidth returns the body width for one-column
// layouts (added or deleted files).
func reviewDiffSplitSingleContentWidth(numberWidth int, width int) int {
	return maxInt(width-(numberWidth+3), 0)
}

// reviewDiffFilesLineNumberWidth returns one line-number width shared by every
// file in a document. A shared width keeps the split separator column aligned
// across files that have different maximum line numbers.
func reviewDiffFilesLineNumberWidth(files []reviewDiffFile) int {
	numberWidth := 0
	for _, file := range files {
		numberWidth = maxInt(numberWidth, reviewDiffLineNumberWidth(file.Hunks))
	}
	return numberWidth
}

func buildReviewDiffSplitFileRows(file reviewDiffFile, renderer MarkdownRenderer, width int, wordWrap bool, collapsedThreadIDs map[string]bool, connectedUserLogin string) []reviewDiffRenderedRow {
	filePath := strings.TrimSpace(file.Path)
	rows := reviewDiffFileHeaderRows(file, renderReviewDiffFileHeader(file))
	contentRows := reviewDiffRowsWithFilePath(buildReviewDiffSplitFileContentRows(file, renderer, width, wordWrap, reviewDiffLineNumberWidth(file.Hunks), collapsedThreadIDs, connectedUserLogin), filePath)
	if len(contentRows) == 0 {
		return rows
	}
	if reviewDiffHeaderRowsNeedContentSpacer(rows) {
		rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindSpacer, Text: "", FilePath: filePath})
	}
	rows = append(rows, contentRows...)
	return rows
}

func buildPullRequestChangesSplitRows(files []reviewDiffFile, renderer MarkdownRenderer, width int, wordWrap bool, collapsedThreadIDs map[string]bool, collapsedFileIDs map[string]bool, connectedUserLogin string) []reviewDiffRenderedRow {
	numberWidth := reviewDiffFilesLineNumberWidth(files)
	rows := make([]reviewDiffRenderedRow, 0, len(files)*8)
	for index, file := range files {
		filePath := strings.TrimSpace(file.Path)
		collapsed := filePath != "" && collapsedFileIDs != nil && collapsedFileIDs[filePath]
		if index > 0 {
			rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindSpacer, Text: ""})
		}
		owningHeaderLine := len(rows)
		headerRows := reviewDiffRowsWithOwningHeaderLine(reviewDiffFileHeaderRows(file, renderFoldableReviewDiffFileHeader(file, collapsed)), owningHeaderLine)
		rows = append(rows, headerRows...)
		if collapsed {
			continue
		}
		contentRows := buildReviewDiffSplitFileRowsContentWithOwnership(file, renderer, width, wordWrap, numberWidth, collapsedThreadIDs, connectedUserLogin, owningHeaderLine)
		if len(contentRows) == 0 {
			continue
		}
		if reviewDiffHeaderRowsNeedContentSpacer(headerRows) {
			rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindSpacer, Text: "", FilePath: filePath, OwningHeaderLine: owningHeaderLine})
		}
		rows = append(rows, contentRows...)
	}
	return rows
}

func buildReviewDiffSplitFileRowsContentWithOwnership(file reviewDiffFile, renderer MarkdownRenderer, width int, wordWrap bool, numberWidth int, collapsedThreadIDs map[string]bool, connectedUserLogin string, owningHeaderLine int) []reviewDiffRenderedRow {
	contentRows := buildReviewDiffSplitFileContentRows(file, renderer, width, wordWrap, numberWidth, collapsedThreadIDs, connectedUserLogin)
	contentRows = reviewDiffRowsWithFilePath(contentRows, strings.TrimSpace(file.Path))
	return reviewDiffRowsWithOwningHeaderLine(contentRows, owningHeaderLine)
}

func buildReviewDiffSplitFileContentRows(file reviewDiffFile, renderer MarkdownRenderer, width int, wordWrap bool, numberWidth int, collapsedThreadIDs map[string]bool, connectedUserLogin string) []reviewDiffRenderedRow {
	layout := reviewDiffSplitLayoutFor(file, width, numberWidth)
	if layout == reviewDiffSplitLayoutUnified {
		// The narrow fallback renders one combined row per line. The document
		// may wrap it like any other text, so honor the user wrap setting.
		return buildReviewDiffFileContentRowsForViewerAndWordWrap(file, renderer, width, wordWrap, collapsedThreadIDs, connectedUserLogin)
	}

	rows := buildReviewDiffSplitLayoutRows(file, renderer, width, wordWrap, layout, numberWidth, collapsedThreadIDs, connectedUserLogin)
	// Split rows already hold their final screen width, one row per screen
	// line. Mark the whole slice so the document does not wrap them again.
	for index := range rows {
		rows[index].Prewrapped = true
	}
	return rows
}

func buildReviewDiffSplitLayoutRows(file reviewDiffFile, renderer MarkdownRenderer, width int, wordWrap bool, layout reviewDiffSplitLayout, numberWidth int, collapsedThreadIDs map[string]bool, connectedUserLogin string) []reviewDiffRenderedRow {
	rows := make([]reviewDiffRenderedRow, 0)
	placeholder := reviewDiffPlaceholderText(file)
	if placeholder != "" {
		rows = append(rows, reviewDiffRowsFromText(placeholder, reviewDiffRenderedRowKindNote)...)
	}

	syntaxHighlightEnabled := reviewDiffSyntaxHighlightEnabled(file)
	threadPrefix, threadPrefixColumns := reviewDiffSplitThreadPrefix(layout, numberWidth, width)
	matchedThreadIndexes := make([]bool, len(file.Threads))
	for hunkIndex, hunk := range file.Hunks {
		if hunkIndex > 0 || len(rows) > 0 {
			rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindSpacer, Text: ""})
		}
		rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindHunkHeader, Text: renderReviewDiffHunkHeader(hunk.Header)})
		changedRangesByLine := reviewDiffChangedStyleRanges(hunk.Lines)
		for _, splitRow := range reviewDiffSplitRows(hunk) {
			rows = append(rows, reviewDiffSplitRenderedRows(file, splitRow, layout, numberWidth, width, wordWrap, changedRangesByLine, syntaxHighlightEnabled)...)
			for threadIndex, thread := range file.Threads {
				if matchedThreadIndexes[threadIndex] || !reviewDiffSplitRowMatchesAnyThread(splitRow, thread) {
					continue
				}
				matchedThreadIndexes[threadIndex] = true
				// Split threads align with the diff gutter: the right body
				// for a pair, the cell border for a one-column layout.
				rows = append(rows, renderReviewDiffThreadRowsWithPrefix(thread, renderer, width, wordWrap, reviewDiffThreadCollapsed(thread, collapsedThreadIDs), connectedUserLogin, threadPrefix, threadPrefixColumns)...)
			}
		}
	}

	unmatchedThreads := reviewDiffUnmatchedThreads(file.Threads, matchedThreadIndexes)
	if len(unmatchedThreads) == 0 {
		return rows
	}
	if len(rows) > 0 {
		rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindSpacer, Text: ""})
	}
	rows = append(rows, reviewDiffThreadBlockRows([]reviewDiffRenderedRow{{
		Kind: reviewDiffRenderedRowKindNote,
		Text: styleText("Inline discussion without visible diff context.", foregroundColorEscape(theme.DiffHunkHeaderHex)),
	}}, threadPrefix, threadPrefixColumns)...)
	for _, thread := range unmatchedThreads {
		rows = append(rows, renderReviewDiffThreadRowsWithPrefix(thread, renderer, width, wordWrap, reviewDiffThreadCollapsed(thread, collapsedThreadIDs), connectedUserLogin, threadPrefix, threadPrefixColumns)...)
	}
	return rows
}

// reviewDiffSplitThreadPrefix returns the styled prefix and its display width
// for a thread block in the split layout. A two-column pair draws the left
// cell border, the middle separator, and the right cell border, so the comment
// rows continue the split grid and both gutters stay visible. A one-column
// layout draws a single rail aligned with the cell border '│'. Width 0 means
// the box cannot fit and the block falls back to full width.
func reviewDiffSplitThreadPrefix(layout reviewDiffSplitLayout, numberWidth int, width int) (string, int) {
	var prefix string
	var columns int
	switch layout {
	case reviewDiffSplitLayoutRightOnly, reviewDiffSplitLayoutLeftOnly:
		// The rail aligns with the cell border '│' at column numberWidth:
		// [number][│][sign][body].
		prefix = strings.Repeat(" ", numberWidth) + styleText("│", foregroundColorEscape(theme.DiffLineNumberHex))
		columns = numberWidth + 1
	default:
		// Left cell border, middle separator, and right cell border. Both
		// gutters stay visible left of the comment box, which starts at the
		// right body.
		cellBorder := styleText("│", foregroundColorEscape(theme.DiffLineNumberHex))
		contentWidth := reviewDiffSplitContentWidth(numberWidth, width)
		prefix = strings.Repeat(" ", numberWidth) + cellBorder +
			strings.Repeat(" ", contentWidth+1) +
			reviewDiffSplitSeparator() +
			strings.Repeat(" ", numberWidth) + cellBorder
		columns = reviewDiffSplitBodyStartColumn(numberWidth, contentWidth)
	}
	if width-columns < minimumInlineThreadBoxWidth {
		return "", 0
	}
	return prefix, columns
}

func reviewDiffSplitRowMatchesAnyThread(splitRow reviewDiffSplitRow, thread reviewDiffThread) bool {
	if splitRow.HasLeft && reviewDiffThreadMatchesLine(thread, splitRow.Left) {
		return true
	}
	return splitRow.HasRight && reviewDiffThreadMatchesLine(thread, splitRow.Right)
}

func reviewDiffSplitRenderedRows(file reviewDiffFile, splitRow reviewDiffSplitRow, layout reviewDiffSplitLayout, numberWidth int, width int, wordWrap bool, changedRangesByLine [][]styledRuneRange, syntaxHighlightEnabled bool) []reviewDiffRenderedRow {
	anchor := reviewDiffSplitAnchorLine(splitRow)
	filePath := strings.TrimSpace(file.Path)
	newRow := func() reviewDiffRenderedRow {
		return reviewDiffRenderedRow{
			Kind:     reviewDiffRenderedRowKindDiffLine,
			FilePath: filePath,
			Anchor: &reviewDiffRenderedRowAnchor{
				Path: filePath,
				Line: anchor,
			},
		}
	}

	changedRanges := func(index int) []styledRuneRange {
		if index < 0 || index >= len(changedRangesByLine) {
			return nil
		}
		return changedRangesByLine[index]
	}

	switch layout {
	case reviewDiffSplitLayoutRightOnly:
		return reviewDiffSplitColumnRows(splitRow.Right, splitRow.Right.RightLine, changedRanges(splitRow.RightIndex), numberWidth, reviewDiffSplitSingleContentWidth(numberWidth, width), wordWrap, syntaxHighlightEnabled, filePath, newRow)
	case reviewDiffSplitLayoutLeftOnly:
		return reviewDiffSplitColumnRows(splitRow.Left, splitRow.Left.LeftLine, changedRanges(splitRow.LeftIndex), numberWidth, reviewDiffSplitSingleContentWidth(numberWidth, width), wordWrap, syntaxHighlightEnabled, filePath, newRow)
	default:
		contentWidth := reviewDiffSplitContentWidth(numberWidth, width)
		leftChunks := []reviewDiffSplitChunk{{}}
		rightChunks := []reviewDiffSplitChunk{{}}
		if splitRow.HasLeft {
			leftChunks = reviewDiffSplitBodyChunks(splitRow.Left.Text, contentWidth, wordWrap)
		}
		if splitRow.HasRight {
			rightChunks = reviewDiffSplitBodyChunks(splitRow.Right.Text, contentWidth, wordWrap)
		}
		rowCount := maxInt(len(leftChunks), len(rightChunks))
		rows := make([]reviewDiffRenderedRow, 0, rowCount)
		for index := 0; index < rowCount; index++ {
			row := newRow()
			leftCell := reviewDiffSplitBlankCell(numberWidth, contentWidth)
			if splitRow.HasLeft {
				leftCell = reviewDiffSplitSideCell(splitRow.Left, splitRow.Left.LeftLine, leftChunks, index, changedRanges(splitRow.LeftIndex), numberWidth, contentWidth, syntaxHighlightEnabled, filePath)
			}
			rightCell := reviewDiffSplitBlankCell(numberWidth, contentWidth)
			if splitRow.HasRight {
				rightCell = reviewDiffSplitSideCell(splitRow.Right, splitRow.Right.RightLine, rightChunks, index, changedRanges(splitRow.RightIndex), numberWidth, contentWidth, syntaxHighlightEnabled, filePath)
			}
			row.Text = leftCell + reviewDiffSplitSeparator() + rightCell
			// The document keeps the cursor out of both gutters: the prefix
			// covers the left cell, the separator, and the right gutter.
			row.SplitBodyStartColumn = reviewDiffSplitBodyStartColumn(numberWidth, contentWidth)
			rows = append(rows, row)
		}
		return rows
	}
}

// reviewDiffSplitBodyStartColumn returns the first selectable column of a
// two-column split row.
//
//	[num][border][sign][body][│][num][border][sign][body]
//	\_______________left cell__/  \/_right gutter_/\__body/
//	\__________________non-selectable prefix_______/
func reviewDiffSplitBodyStartColumn(numberWidth int, contentWidth int) int {
	// Left cell: number, border, sign, body. Then the separator, then the
	// right gutter: number and border.
	return (numberWidth + 1 + 1 + contentWidth) + 1 + (numberWidth + 1)
}

// reviewDiffSplitColumnRows renders a one-column split layout (added or deleted
// file). A long body wraps into multiple rows when word wrap is on.
func reviewDiffSplitColumnRows(line reviewDiffLine, lineNumber int, changedRanges []styledRuneRange, numberWidth int, contentWidth int, wordWrap bool, syntaxHighlightEnabled bool, filePath string, newRow func() reviewDiffRenderedRow) []reviewDiffRenderedRow {
	chunks := reviewDiffSplitBodyChunks(line.Text, contentWidth, wordWrap)
	rows := make([]reviewDiffRenderedRow, 0, len(chunks))
	for index, chunk := range chunks {
		row := newRow()
		row.Text = renderReviewDiffSplitCell(line, lineNumber, numberWidth, contentWidth, chunk.text, index == 0, reviewDiffSplitChunkRanges(changedRanges, chunk), syntaxHighlightEnabled, filePath)
		rows = append(rows, row)
	}
	return rows
}

// reviewDiffSplitSideCell renders one side of a split pair for chunk index.
// When the side runs out of chunks, it renders a blank gutter with an empty
// padded body so the separator column stays aligned.
func reviewDiffSplitSideCell(line reviewDiffLine, lineNumber int, chunks []reviewDiffSplitChunk, index int, changedRanges []styledRuneRange, numberWidth int, contentWidth int, syntaxHighlightEnabled bool, filePath string) string {
	if index >= len(chunks) {
		return renderReviewDiffSplitCell(line, lineNumber, numberWidth, contentWidth, "", false, nil, syntaxHighlightEnabled, filePath)
	}
	chunk := chunks[index]
	return renderReviewDiffSplitCell(line, lineNumber, numberWidth, contentWidth, chunk.text, index == 0, reviewDiffSplitChunkRanges(changedRanges, chunk), syntaxHighlightEnabled, filePath)
}

// renderReviewDiffSplitCell renders one split column cell for a body chunk.
// The body is right-padded to contentWidth so the separator column is fixed.
// Continuation chunks (showGutter false) drop the line number and sign glyph
// but keep the diff background so the colored band stays continuous.
//
// Cell shape: [number][border][sign][body]. The border takes the place of the
// old separator space, so the cell width and the pair width do not change.
// It renders on every row, so the vertical line stays unbroken.
func renderReviewDiffSplitCell(line reviewDiffLine, lineNumber int, numberWidth int, contentWidth int, body string, showGutter bool, changedRanges []styledRuneRange, syntaxHighlightEnabled bool, filePath string) string {
	if contentWidth < 1 {
		contentWidth = 1
	}

	numberPrefix := foregroundColorEscape(theme.DiffLineNumberHex)
	number := strings.Repeat(" ", numberWidth)
	sign := " "
	signPrefix := ""
	contentPrefix := ""
	if showGutter {
		number = styleText(diffPreviewLineNumberText(lineNumber, numberWidth), numberPrefix)
	}
	switch line.Kind {
	case reviewDiffDeletionLine:
		contentPrefix = backgroundColorEscape(theme.DiffDeletionBackgroundHex)
		signPrefix = foregroundColorEscape(theme.DiffDeletionHex) + contentPrefix
		if showGutter {
			sign = "-"
		}
	case reviewDiffAdditionLine:
		contentPrefix = backgroundColorEscape(theme.DiffAdditionBackgroundHex)
		signPrefix = foregroundColorEscape(theme.DiffAdditionHex) + contentPrefix
		if showGutter {
			sign = "+"
		}
	}

	styledBody := body
	if syntaxHighlightEnabled && !shouldSkipSyntaxHighlight(filePath, body) {
		styledBody = renderSyntaxHighlightedCode(filePath, body, contentPrefix, changedRanges)
	} else {
		styledBody = renderTextWithStyleRanges(body, contentPrefix, changedRanges)
	}

	paddingWidth := contentWidth - uniseg.StringWidth(body)
	return number + styleText("│", numberPrefix) + styleText(sign, signPrefix) + styledBody + renderStyledPadding(contentPrefix, maxInt(paddingWidth, 0))
}

// reviewDiffSplitChunk is one display-width window of a line body. runeStart
// is the first rune offset of the chunk, so intraline ranges can be clipped
// to the chunk window.
type reviewDiffSplitChunk struct {
	text      string
	runeStart int
}

// reviewDiffSplitBodyChunks splits a line body into column chunks by display
// width, so wide runes never push a chunk past contentWidth. A chunk break
// happens only before a positive-width grapheme cluster that overflows the
// remaining width, so a multi-rune cluster such as an emoji with a joiner
// stays whole. With wrap on it returns one chunk per display-width window;
// with wrap off it stops at the first overflow and returns a single chunk.
func reviewDiffSplitBodyChunks(text string, contentWidth int, wrap bool) []reviewDiffSplitChunk {
	if contentWidth < 1 {
		contentWidth = 1
	}
	chunks := make([]reviewDiffSplitChunk, 0)
	runes := []rune(text)
	runeWidths := graphemeClusterRuneWidths(runes)
	chunkStart := 0
	used := 0
	for index, runeWidth := range runeWidths {
		// index > chunkStart keeps a cluster wider than the column from
		// producing an empty chunk; the padding then clamps to zero.
		if runeWidth > 0 && used+runeWidth > contentWidth && index > chunkStart {
			chunks = append(chunks, reviewDiffSplitChunk{text: string(runes[chunkStart:index]), runeStart: chunkStart})
			if !wrap {
				return chunks
			}
			chunkStart = index
			used = 0
		}
		used += runeWidth
	}
	if chunkStart < len(runes) {
		chunks = append(chunks, reviewDiffSplitChunk{text: string(runes[chunkStart:]), runeStart: chunkStart})
	}
	if len(chunks) == 0 {
		chunks = append(chunks, reviewDiffSplitChunk{})
	}
	return chunks
}

// reviewDiffSplitChunkRanges clips intraline ranges to a chunk window and
// shifts them to chunk-local rune offsets.
func reviewDiffSplitChunkRanges(ranges []styledRuneRange, chunk reviewDiffSplitChunk) []styledRuneRange {
	if len(ranges) == 0 {
		return nil
	}
	start := chunk.runeStart
	end := start + len([]rune(chunk.text))
	out := make([]styledRuneRange, 0, len(ranges))
	for _, r := range ranges {
		clipStart := max(r.start, start)
		clipEnd := min(r.end, end)
		if clipStart >= clipEnd {
			continue
		}
		out = append(out, styledRuneRange{start: clipStart - start, end: clipEnd - start, prefix: r.prefix})
	}
	return out
}

// reviewDiffSplitBlankCell renders an empty side cell. It keeps the gutter
// border so the vertical line stays continuous while the other side of the
// pair still has rows, matching a side cell that ran out of chunks.
func reviewDiffSplitBlankCell(numberWidth int, contentWidth int) string {
	return strings.Repeat(" ", numberWidth) +
		styleText("│", foregroundColorEscape(theme.DiffLineNumberHex)) +
		strings.Repeat(" ", 1+maxInt(contentWidth, 0))
}

func reviewDiffSplitSeparator() string {
	return styleText("│", foregroundColorEscape(theme.DiffHunkHeaderHex))
}
