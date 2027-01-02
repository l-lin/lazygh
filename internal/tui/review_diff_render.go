package tui

import (
	"fmt"
	"strconv"
	"strings"

	githubdomain "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/theme"
)

type reviewDiffRenderedRowKind int

const (
	reviewDiffRenderedRowKindSpacer reviewDiffRenderedRowKind = iota
	reviewDiffRenderedRowKindFileHeader
	reviewDiffRenderedRowKindTeamOwners
	reviewDiffRenderedRowKindHunkHeader
	reviewDiffRenderedRowKindDiffLine
	reviewDiffRenderedRowKindInlineCommentDecoration
	reviewDiffRenderedRowKindInlineCommentHeader
	reviewDiffRenderedRowKindNote
)

type reviewDiffRenderedRow struct {
	Kind             reviewDiffRenderedRowKind
	Text             string
	FilePath         string
	OwningHeaderLine int
	Anchor           *reviewDiffRenderedRowAnchor
	Thread           *reviewDiffThread
	Comment          *githubdomain.PullRequestComment
	// GutterRailColumns is the visible width of the gutter rail prefix
	// (indent spaces + '│'), or 0 when the row carries no rail.
	GutterRailColumns int
	// SplitBodyStartColumn is the visible width of the non-selectable prefix
	// of a split diff row: the left cell, the middle separator, and the right
	// cell gutter. Zero means the row is not a split pair.
	SplitBodyStartColumn int
	// Prewrapped marks rows the renderer already laid out at the final screen
	// width: split diff rows and their thread blocks. The document keeps them
	// on one row. Unified fallback rows leave it false so the document may
	// wrap them.
	Prewrapped bool
}

const (
	reviewDiffSyntaxHighlightLargeFileLineCount = 4000
	reviewDiffSyntaxHighlightLargeLineRuneCount = 2000
)

func renderReviewDiffFile(file reviewDiffFile, renderer MarkdownRenderer, width int) string {
	return renderReviewDiffFileForViewer(file, renderer, width, "")
}

func renderReviewDiffFileForViewer(file reviewDiffFile, renderer MarkdownRenderer, width int, connectedUserLogin string) string {
	return renderReviewDiffFileWithCollapsedThreadsForViewer(file, renderer, width, nil, connectedUserLogin)
}

func renderReviewDiffFileWithCollapsedThreadsForViewer(file reviewDiffFile, renderer MarkdownRenderer, width int, collapsedThreadIDs map[string]bool, connectedUserLogin string) string {
	return renderReviewDiffFileWithCollapsedThreadsForViewerAndWordWrap(file, renderer, width, true, collapsedThreadIDs, connectedUserLogin)
}

func renderReviewDiffFileWithCollapsedThreadsForViewerAndWordWrap(file reviewDiffFile, renderer MarkdownRenderer, width int, wordWrapEnabled bool, collapsedThreadIDs map[string]bool, connectedUserLogin string) string {
	return reviewDiffRenderedRowsText(buildReviewDiffRenderedRowsWithCollapsedThreadsForViewerAndWordWrap(file, renderer, width, wordWrapEnabled, collapsedThreadIDs, connectedUserLogin))
}

func buildReviewDiffRenderedRows(file reviewDiffFile, renderer MarkdownRenderer, width int) []reviewDiffRenderedRow {
	return buildReviewDiffRenderedRowsForViewer(file, renderer, width, "")
}

func buildReviewDiffRenderedRowsForViewer(file reviewDiffFile, renderer MarkdownRenderer, width int, connectedUserLogin string) []reviewDiffRenderedRow {
	return buildReviewDiffRenderedRowsWithCollapsedThreadsForViewer(file, renderer, width, nil, connectedUserLogin)
}

func buildReviewDiffRenderedRowsWithCollapsedThreadsForViewer(file reviewDiffFile, renderer MarkdownRenderer, width int, collapsedThreadIDs map[string]bool, connectedUserLogin string) []reviewDiffRenderedRow {
	return buildReviewDiffRenderedRowsWithCollapsedThreadsForViewerAndWordWrap(file, renderer, width, true, collapsedThreadIDs, connectedUserLogin)
}

func buildReviewDiffRenderedRowsWithCollapsedThreadsForViewerAndWordWrap(file reviewDiffFile, renderer MarkdownRenderer, width int, wordWrapEnabled bool, collapsedThreadIDs map[string]bool, connectedUserLogin string) []reviewDiffRenderedRow {
	filePath := strings.TrimSpace(file.Path)
	rows := reviewDiffFileHeaderRows(file, renderReviewDiffFileHeader(file))
	contentRows := reviewDiffRowsWithFilePath(buildReviewDiffFileContentRowsForViewerAndWordWrap(file, renderer, width, wordWrapEnabled, collapsedThreadIDs, connectedUserLogin), filePath)
	if len(contentRows) == 0 {
		return rows
	}
	if reviewDiffHeaderRowsNeedContentSpacer(rows) {
		rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindSpacer, Text: "", FilePath: filePath})
	}
	rows = append(rows, contentRows...)
	return rows
}

func buildReviewDiffFileContentRowsForViewer(file reviewDiffFile, renderer MarkdownRenderer, width int, collapsedThreadIDs map[string]bool, connectedUserLogin string) []reviewDiffRenderedRow {
	return buildReviewDiffFileContentRowsForViewerAndWordWrap(file, renderer, width, true, collapsedThreadIDs, connectedUserLogin)
}

func buildReviewDiffFileContentRowsForViewerAndWordWrap(file reviewDiffFile, renderer MarkdownRenderer, width int, wordWrapEnabled bool, collapsedThreadIDs map[string]bool, connectedUserLogin string) []reviewDiffRenderedRow {
	rows := make([]reviewDiffRenderedRow, 0)
	placeholder := reviewDiffPlaceholderText(file)
	if placeholder != "" {
		rows = append(rows, reviewDiffRowsFromText(placeholder, reviewDiffRenderedRowKindNote)...)
	}

	numberWidth := reviewDiffLineNumberWidth(file.Hunks)
	syntaxHighlightEnabled := reviewDiffSyntaxHighlightEnabled(file)
	matchedThreadIndexes := make([]bool, len(file.Threads))
	for hunkIndex, hunk := range file.Hunks {
		if hunkIndex > 0 || len(rows) > 0 {
			rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindSpacer, Text: ""})
		}
		rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindHunkHeader, Text: renderReviewDiffHunkHeader(hunk.Header)})
		changedRangesByLine := reviewDiffChangedStyleRanges(hunk.Lines)
		for lineIndex, line := range hunk.Lines {
			rows = append(rows, reviewDiffRenderedRow{
				Kind: reviewDiffRenderedRowKindDiffLine,
				Text: renderReviewDiffLine(file.Path, line, numberWidth, changedRangesByLine[lineIndex], syntaxHighlightEnabled),
				Anchor: &reviewDiffRenderedRowAnchor{
					Path: strings.TrimSpace(file.Path),
					Line: line,
				},
			})
			for threadIndex, thread := range file.Threads {
				if matchedThreadIndexes[threadIndex] || !reviewDiffThreadMatchesLine(thread, line) {
					continue
				}
				matchedThreadIndexes[threadIndex] = true
				rows = append(rows, renderReviewDiffThreadRowsForViewerWithWordWrap(thread, renderer, width, wordWrapEnabled, numberWidth, reviewDiffThreadCollapsed(thread, collapsedThreadIDs), connectedUserLogin)...)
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
	noteIndentWidth := reviewDiffThreadIndentWidth(numberWidth, width)
	notePrefix, notePrefixColumns := reviewDiffThreadRailPrefix(noteIndentWidth)
	rows = append(rows, reviewDiffThreadBlockRows([]reviewDiffRenderedRow{{
		Kind: reviewDiffRenderedRowKindNote,
		Text: styleText("Inline discussion without visible diff context.", foregroundColorEscape(theme.DiffHunkHeaderHex)),
	}}, notePrefix, notePrefixColumns)...)
	for _, thread := range unmatchedThreads {
		rows = append(rows, renderReviewDiffThreadRowsForViewerWithWordWrap(thread, renderer, width, wordWrapEnabled, numberWidth, reviewDiffThreadCollapsed(thread, collapsedThreadIDs), connectedUserLogin)...)
	}
	return rows
}

func reviewDiffPlaceholderText(file reviewDiffFile) string {
	if strings.TrimSpace(file.Placeholder) != "" {
		return file.Placeholder
	}
	if len(file.Hunks) == 0 {
		return reviewDiffPlaceholder(file)
	}
	return ""
}

func reviewDiffRowsFromText(text string, kind reviewDiffRenderedRowKind) []reviewDiffRenderedRow {
	lines := strings.Split(strings.ReplaceAll(strings.TrimRight(text, "\n"), "\r", ""), "\n")
	rows := make([]reviewDiffRenderedRow, 0, len(lines))
	for _, line := range lines {
		rows = append(rows, reviewDiffRenderedRow{Kind: kind, Text: line})
	}
	return rows
}

func reviewDiffRowsWithFilePath(rows []reviewDiffRenderedRow, filePath string) []reviewDiffRenderedRow {
	trimmedFilePath := strings.TrimSpace(filePath)
	if trimmedFilePath == "" || len(rows) == 0 {
		return rows
	}

	updatedRows := make([]reviewDiffRenderedRow, 0, len(rows))
	for _, row := range rows {
		updatedRow := row
		updatedRow.FilePath = trimmedFilePath
		updatedRows = append(updatedRows, updatedRow)
	}
	return updatedRows
}

func reviewDiffRenderedRowsText(rows []reviewDiffRenderedRow) string {
	if len(rows) == 0 {
		return ""
	}

	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, row.Text)
	}
	return strings.Join(lines, "\n")
}

func reviewDiffRowsWithOwningHeaderLine(rows []reviewDiffRenderedRow, owningHeaderLine int) []reviewDiffRenderedRow {
	if len(rows) == 0 || owningHeaderLine < 0 {
		return rows
	}

	updatedRows := make([]reviewDiffRenderedRow, 0, len(rows))
	for _, row := range rows {
		updatedRow := row
		updatedRow.OwningHeaderLine = owningHeaderLine
		updatedRows = append(updatedRows, updatedRow)
	}
	return updatedRows
}

func reviewDiffFileHeaderRows(file reviewDiffFile, headerText string) []reviewDiffRenderedRow {
	filePath := strings.TrimSpace(file.Path)
	rows := []reviewDiffRenderedRow{{Kind: reviewDiffRenderedRowKindFileHeader, Text: headerText, FilePath: filePath}}
	if teamOwnersRow, ok := reviewDiffTeamOwnersRenderedRow(file); ok {
		rows = append(rows, teamOwnersRow)
	}
	return rows
}

func reviewDiffHeaderRowsNeedContentSpacer(rows []reviewDiffRenderedRow) bool {
	if len(rows) == 0 {
		return false
	}
	return rows[len(rows)-1].Kind != reviewDiffRenderedRowKindTeamOwners
}

func reviewDiffTeamOwnersRenderedRow(file reviewDiffFile) (reviewDiffRenderedRow, bool) {
	normalizedTeamOwners := normalizeReviewDiffTeamOwners(file.TeamOwners)
	if len(normalizedTeamOwners) == 0 {
		return reviewDiffRenderedRow{}, false
	}

	return reviewDiffRenderedRow{
		Kind:     reviewDiffRenderedRowKindTeamOwners,
		Text:     renderReviewDiffTeamOwners(normalizedTeamOwners),
		FilePath: strings.TrimSpace(file.Path),
	}, true
}

func renderReviewDiffTeamOwners(teamOwners []string) string {
	normalizedTeamOwners := normalizeReviewDiffTeamOwners(teamOwners)
	if len(normalizedTeamOwners) == 0 {
		return ""
	}
	return styleText("  "+reviewDiffTeamOwnershipIcon+" "+strings.Join(normalizedTeamOwners, ", "), foregroundColorEscape(theme.TeamOwnershipHex))
}

func reviewDiffUnmatchedThreads(threads []reviewDiffThread, matchedThreadIndexes []bool) []reviewDiffThread {
	unmatchedThreads := make([]reviewDiffThread, 0, len(threads))
	for threadIndex, thread := range threads {
		if threadIndex < len(matchedThreadIndexes) && matchedThreadIndexes[threadIndex] {
			continue
		}
		unmatchedThreads = append(unmatchedThreads, thread)
	}
	return unmatchedThreads
}

func reviewDiffThreadMatchesLine(thread reviewDiffThread, line reviewDiffLine) bool {
	displayLine, side, ok := reviewDiffThreadDisplayAnchor(thread)
	if !ok || !line.supportsSide(side) {
		return false
	}
	lineNumber := reviewDiffLineNumberForSide(line, side)
	return lineNumber == displayLine
}

func reviewDiffThreadDisplayAnchor(thread reviewDiffThread) (int, reviewDiffLineSide, bool) {
	side := thread.Side
	if side == reviewDiffLineSideNone {
		side = thread.StartSide
	}
	if side == reviewDiffLineSideNone {
		return 0, reviewDiffLineSideNone, false
	}

	displayLine := firstPositive(thread.Line, thread.StartLine, thread.OriginalLine, thread.OriginalStartLine)
	if side == reviewDiffLineSideLeft {
		displayLine = firstPositive(thread.OriginalLine, thread.OriginalStartLine, thread.Line, thread.StartLine)
	}
	if displayLine <= 0 {
		return 0, reviewDiffLineSideNone, false
	}
	return displayLine, side, true
}

func renderReviewDiffThreadRowsForViewer(thread reviewDiffThread, renderer MarkdownRenderer, width int, numberWidth int, collapsed bool, connectedUserLogin string) []reviewDiffRenderedRow {
	return renderReviewDiffThreadRowsForViewerWithWordWrap(thread, renderer, width, true, numberWidth, collapsed, connectedUserLogin)
}

func renderReviewDiffThreadRowsForViewerWithWordWrap(thread reviewDiffThread, renderer MarkdownRenderer, width int, wordWrapEnabled bool, numberWidth int, collapsed bool, connectedUserLogin string) []reviewDiffRenderedRow {
	// The indented layout spends the gutter columns plus 1 on the rail, which
	// aligns the block with the '│' separator of diff lines.
	prefix, prefixColumns := reviewDiffThreadRailPrefix(reviewDiffThreadIndentWidth(numberWidth, width))
	return renderReviewDiffThreadRowsWithPrefix(thread, renderer, width, wordWrapEnabled, collapsed, connectedUserLogin, prefix, prefixColumns)
}

// renderReviewDiffThreadRowsWithPrefix builds one inline thread block and
// prefixes every row with the given styled prefix. prefixColumns is the
// display width of the prefix and marks it as the non-selectable gutter.
// prefixColumns 0 keeps the full-width fallback.
func renderReviewDiffThreadRowsWithPrefix(thread reviewDiffThread, renderer MarkdownRenderer, width int, wordWrapEnabled bool, collapsed bool, connectedUserLogin string, prefix string, prefixColumns int) []reviewDiffRenderedRow {
	rows := make([]reviewDiffRenderedRow, 0, len(thread.Comments)*8)
	threadWidth := effectiveMarkdownWidth(width)
	if prefixColumns > 0 {
		threadWidth = width - prefixColumns
	}
	threadCopy := thread
	suggestionContext := pullRequestInlineCommentFromReviewDiffThread(thread)

	rows = append(rows,
		reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindSpacer, Text: ""},
		reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindInlineCommentHeader, Text: renderReviewDiffThreadStatus(thread, collapsed), Thread: &threadCopy},
	)
	if collapsed {
		rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindSpacer, Text: ""})
		return reviewDiffThreadBlockRows(rows, prefix, prefixColumns)
	}

	for commentIndex, comment := range thread.Comments {
		commentCopy := comment
		renderedCommentBlock := renderInlineThreadCommentBlockForViewerWithWordWrap(comment, suggestionContext, renderer, threadWidth, wordWrapEnabled, commentIndex, len(thread.Comments), connectedUserLogin)
		for boxLine := range strings.SplitSeq(renderedCommentBlock, "\n") {
			rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindInlineCommentDecoration, Text: boxLine, Thread: &threadCopy, Comment: &commentCopy})
		}
	}
	if len(thread.Comments) == 0 {
		rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindInlineCommentDecoration, Text: "No comments in thread.", Thread: &threadCopy})
	}
	rows = append(rows, reviewDiffRenderedRow{Kind: reviewDiffRenderedRowKindSpacer, Text: ""})
	return reviewDiffThreadBlockRows(rows, prefix, prefixColumns)
}

// minimumInlineThreadBoxWidth is the smallest usable inline comment box width.
// The box metadata line (author pill + timestamp) does not wrap, so a narrower
// box would overflow the pane and hard-wrap at the view edge.
const minimumInlineThreadBoxWidth = 44

// reviewDiffThreadIndentWidth aligns the thread block with the '│' separator
// of diff lines: [numberWidth][":"][numberWidth]['│'] puts the '│' at
// column 2*numberWidth+1. Panes too narrow to give the box a usable width
// after the rail fall back to the full-width layout (indent 0).
func reviewDiffThreadIndentWidth(numberWidth int, paneWidth int) int {
	separatorColumn := 2*numberWidth + 1
	if paneWidth-separatorColumn-2 < minimumInlineThreadBoxWidth {
		return 0
	}
	return separatorColumn
}

// reviewDiffThreadRailPrefix builds the gutter rail prefix: indent spaces
// plus a dim '│' that aligns with the '│' separator of the diff lines, so the
// block hangs visually from the diff. indentWidth 0 returns an empty prefix
// for the full-width fallback.
func reviewDiffThreadRailPrefix(indentWidth int) (string, int) {
	if indentWidth <= 0 {
		return "", 0
	}
	return strings.Repeat(" ", indentWidth) + styleText("│", foregroundColorEscape(theme.DiffHunkHeaderHex)), indentWidth + 1
}

// reviewDiffThreadBlockRows prefixes every row with the given styled prefix
// and marks the prefix as the non-selectable gutter. prefixColumns 0 keeps the
// rows untouched (full-width fallback).
func reviewDiffThreadBlockRows(rows []reviewDiffRenderedRow, prefix string, prefixColumns int) []reviewDiffRenderedRow {
	if prefixColumns <= 0 {
		return rows
	}
	for rowIndex := range rows {
		rows[rowIndex].Text = prefix + rows[rowIndex].Text
		rows[rowIndex].GutterRailColumns = prefixColumns
	}
	return rows
}

func renderReviewDiffThreadStatus(thread reviewDiffThread, collapsed bool) string {
	comment := pullRequestInlineCommentFromReviewDiffThread(thread)
	return renderInlineThreadHeaderLine(
		pullRequestInlineCommentLocation(comment),
		collapsed,
		inlineThreadStatusBadges(thread.IsResolved, thread.IsOutdated),
	)
}

func renderReviewDiffFileHeader(file reviewDiffFile) string {
	return strings.Join(reviewDiffFileHeaderSegments(file), "  ")
}

func renderFoldableReviewDiffFileHeader(file reviewDiffFile, collapsed bool) string {
	chevron := browserDetailExpandedChevron
	if collapsed {
		chevron = browserDetailCollapsedChevron
	}

	headerSegments := reviewDiffFileHeaderSegments(file)
	if len(headerSegments) == 0 {
		return styleText(chevron, foregroundColorEscape(theme.DiffLineNumberHex))
	}
	header := styleText(chevron, foregroundColorEscape(theme.DiffLineNumberHex)) + " " + headerSegments[0]
	if len(headerSegments) == 1 {
		return header
	}
	return strings.Join(append([]string{header}, headerSegments[1:]...), "  ")
}

func reviewDiffFileHeaderSegments(file reviewDiffFile) []string {
	segments := []string{
		styleText(reviewDiffHeaderPathIcon, foregroundColorEscape(theme.DiffLineNumberHex)) + " " + valueOrDash(strings.TrimSpace(file.Path)),
	}
	if file.ChangeType == reviewDiffChangeTypeRenamed && strings.TrimSpace(file.PreviousPath) != "" {
		segments = append(segments, fmt.Sprintf("renamed from %s", strings.TrimSpace(file.PreviousPath)))
	}
	segments = append(segments,
		styleText(fmt.Sprintf("+%d", file.Additions), foregroundColorEscape(theme.DiffAdditionHex)),
		styleText(fmt.Sprintf("-%d", file.Deletions), foregroundColorEscape(theme.DiffDeletionHex)),
	)
	return segments
}

func renderReviewDiffHunkHeader(header string) string {
	return styleText(header, foregroundColorEscape(theme.DiffHunkHeaderHex))
}

func renderReviewDiffLine(path string, line reviewDiffLine, numberWidth int, changedRanges []styledRuneRange, syntaxHighlightEnabled bool) string {
	numberPrefix := foregroundColorEscape(theme.DiffLineNumberHex)
	prefix := styleText(
		fmt.Sprintf("%s:%s│", diffPreviewLineNumberText(line.LeftLine, numberWidth), diffPreviewLineNumberText(line.RightLine, numberWidth)),
		numberPrefix,
	)
	contentPrefix := ""
	signPrefix := ""
	sign := " "
	switch line.Kind {
	case reviewDiffDeletionLine:
		contentPrefix = backgroundColorEscape(theme.DiffDeletionBackgroundHex)
		signPrefix = foregroundColorEscape(theme.DiffDeletionHex) + contentPrefix
		sign = "-"
	case reviewDiffAdditionLine:
		contentPrefix = backgroundColorEscape(theme.DiffAdditionBackgroundHex)
		signPrefix = foregroundColorEscape(theme.DiffAdditionHex) + contentPrefix
		sign = "+"
	}

	if !syntaxHighlightEnabled || shouldSkipSyntaxHighlight(path, line.Text) {
		return prefix + styleText(sign, signPrefix) + renderTextWithStyleRanges(line.Text, contentPrefix, changedRanges)
	}
	return prefix + styleText(sign, signPrefix) + renderSyntaxHighlightedCode(path, line.Text, contentPrefix, changedRanges)
}

func reviewDiffSyntaxHighlightEnabled(file reviewDiffFile) bool {
	return reviewDiffHunkLineCount(file.Hunks) < reviewDiffSyntaxHighlightLargeFileLineCount
}

func shouldSkipSyntaxHighlight(_ string, text string) bool {
	return runeCountInt(text) >= reviewDiffSyntaxHighlightLargeLineRuneCount
}

func reviewDiffHunkLineCount(hunks []reviewDiffHunk) int {
	lineCount := 0
	for _, hunk := range hunks {
		lineCount += len(hunk.Lines)
	}
	return lineCount
}

func reviewDiffLineNumberWidth(hunks []reviewDiffHunk) int {
	width := 1
	for _, hunk := range hunks {
		for _, line := range hunk.Lines {
			width = maxInt(width, runeCountInt(strconv.Itoa(maxInt(line.LeftLine, line.RightLine))))
		}
	}
	return width
}
