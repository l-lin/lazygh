package tui

import (
	"strings"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

func renderPullRequestChangesRows(rows []reviewDiffRenderedRow) string {
	if len(rows) == 0 {
		return "No changes yet."
	}
	return reviewDiffRenderedRowsText(rows)
}

func buildPullRequestChangesRenderedRows(files []reviewDiffFile, renderer MarkdownRenderer, width int) []reviewDiffRenderedRow {
	return buildPullRequestChangesRenderedRowsForViewer(files, renderer, width, nil, nil, "")
}

func buildPullRequestChangesRenderedRowsForViewer(files []reviewDiffFile, renderer MarkdownRenderer, width int, collapsedThreadIDs map[string]bool, collapsedFileIDs map[string]bool, connectedUserLogin string) []reviewDiffRenderedRow {
	return buildPullRequestChangesRenderedRowsForViewerWithWordWrap(files, renderer, width, true, collapsedThreadIDs, collapsedFileIDs, connectedUserLogin)
}

func buildPullRequestChangesRenderedRowsForViewerWithWordWrap(files []reviewDiffFile, renderer MarkdownRenderer, width int, wordWrapEnabled bool, collapsedThreadIDs map[string]bool, collapsedFileIDs map[string]bool, connectedUserLogin string) []reviewDiffRenderedRow {
	return buildChangesRows(files, renderer, width, wordWrapEnabled, false, collapsedThreadIDs, collapsedFileIDs, connectedUserLogin)
}

// buildChangesRows renders one row list for several files. Both the unified
// and split layouts share the same file header, collapse, spacer, path, and
// ownership rules; only the per-file content builder differs.
func buildChangesRows(files []reviewDiffFile, renderer MarkdownRenderer, width int,
	wordWrap, split bool, collapsedThreadIDs, collapsedFileIDs map[string]bool,
	connectedUserLogin string) []reviewDiffRenderedRow {
	// The split layout aligns the separator across every file, so it needs
	// one shared number width. The unified layout measures each file alone.
	numberWidth := 0
	if split {
		numberWidth = reviewDiffFilesLineNumberWidth(files)
	}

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
		contentRows := buildChangesFileContentRows(file, renderer, width, wordWrap, split, numberWidth, collapsedThreadIDs, connectedUserLogin)
		contentRows = reviewDiffRowsWithOwningHeaderLine(reviewDiffRowsWithFilePath(contentRows, filePath), owningHeaderLine)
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

func buildChangesFileContentRows(file reviewDiffFile, renderer MarkdownRenderer, width int,
	wordWrap, split bool, numberWidth int, collapsedThreadIDs map[string]bool,
	connectedUserLogin string) []reviewDiffRenderedRow {
	if split {
		return buildReviewDiffSplitFileContentRows(file, renderer, width, wordWrap, numberWidth, collapsedThreadIDs, connectedUserLogin)
	}
	return buildReviewDiffFileContentRowsForViewerAndWordWrap(file, renderer, width, wordWrap, collapsedThreadIDs, connectedUserLogin)
}

func browserChangesFileSectionID(summary githubdomain.PullRequest, filePath string) string {
	return browserChangesFileSectionIDForScope(pullRequestDetailKey(summary.Repository, summary.Number), filePath)
}

func browserChangesFileSectionIDForScope(sectionScopeKey string, filePath string) string {
	return browserDetailSectionID(sectionScopeKey, "changes-file", 0, filePath)
}

func commitDiffFileSectionID(pullRequestKey string, commitOID string, filePath string) string {
	return browserChangesFileSectionIDForScope(commitDiffCacheKey(pullRequestKey, commitOID), filePath)
}

func browserChangesThreadSectionID(summary githubdomain.PullRequest, thread reviewDiffThread) string {
	return browserChangesThreadSectionIDForScope(pullRequestDetailKey(summary.Repository, summary.Number), thread)
}

func browserChangesThreadSectionIDForScope(sectionScopeKey string, thread reviewDiffThread) string {
	return browserDetailSectionID(sectionScopeKey, "changes-thread", 0, thread.ID)
}

func commitDiffThreadSectionID(pullRequestKey string, commitOID string, thread reviewDiffThread) string {
	return browserChangesThreadSectionIDForScope(commitDiffCacheKey(pullRequestKey, commitOID), thread)
}

func browserCollapsedChangesFileIDs(collapsedSectionStates map[string]bool, summary githubdomain.PullRequest, files []reviewDiffFile) map[string]bool {
	return browserCollapsedChangesFileIDsForScope(collapsedSectionStates, pullRequestDetailKey(summary.Repository, summary.Number), files)
}

func browserCollapsedChangesFileIDsForScope(collapsedSectionStates map[string]bool, sectionScopeKey string, files []reviewDiffFile) map[string]bool {
	collapsedFileIDs := map[string]bool{}
	for _, file := range files {
		filePath := strings.TrimSpace(file.Path)
		if filePath == "" {
			continue
		}
		collapsedFileIDs[filePath] = browserDetailSectionCollapsed(collapsedSectionStates, browserChangesFileSectionIDForScope(sectionScopeKey, filePath), false)
	}
	if len(collapsedFileIDs) == 0 {
		return nil
	}
	return collapsedFileIDs
}

func browserCollapsedChangesThreadIDs(collapsedSectionStates map[string]bool, summary githubdomain.PullRequest, files []reviewDiffFile) map[string]bool {
	return browserCollapsedChangesThreadIDsForScope(collapsedSectionStates, pullRequestDetailKey(summary.Repository, summary.Number), files)
}

func browserCollapsedChangesThreadIDsForScope(collapsedSectionStates map[string]bool, sectionScopeKey string, files []reviewDiffFile) map[string]bool {
	collapsedThreadIDs := map[string]bool{}
	for _, file := range files {
		for _, thread := range file.Threads {
			threadID := strings.TrimSpace(thread.ID)
			if threadID == "" {
				continue
			}
			collapsedThreadIDs[threadID] = browserDetailSectionCollapsed(collapsedSectionStates, browserChangesThreadSectionIDForScope(sectionScopeKey, thread), thread.IsResolved)
		}
	}
	if len(collapsedThreadIDs) == 0 {
		return nil
	}
	return collapsedThreadIDs
}

func reviewDiffFilePathAtCursor(renderedRows []reviewDiffRenderedRow, document detailDocument, state detailViewState) (string, bool) {
	row, ok := reviewDiffRenderedRowAtCursor(renderedRows, document, state)
	if !ok || strings.TrimSpace(row.FilePath) == "" {
		return "", false
	}
	return strings.TrimSpace(row.FilePath), true
}

func reviewDiffRenderedRowAtCursor(renderedRows []reviewDiffRenderedRow, document detailDocument, state detailViewState) (reviewDiffRenderedRow, bool) {
	if len(renderedRows) == 0 || len(document.rows) == 0 {
		return reviewDiffRenderedRow{}, false
	}

	rowIndex := document.rowIndexForPosition(state.cursor)
	if rowIndex < 0 || rowIndex >= len(document.rows) {
		return reviewDiffRenderedRow{}, false
	}
	renderedRowIndex := document.rows[rowIndex].line
	if renderedRowIndex < 0 || renderedRowIndex >= len(renderedRows) {
		return reviewDiffRenderedRow{}, false
	}
	return renderedRows[renderedRowIndex], true
}

func reviewDiffFileHeaderLineIndex(renderedRows []reviewDiffRenderedRow, filePath string) int {
	trimmedFilePath := strings.TrimSpace(filePath)
	for index, row := range renderedRows {
		if row.Kind != reviewDiffRenderedRowKindFileHeader || strings.TrimSpace(row.FilePath) != trimmedFilePath {
			continue
		}
		return index
	}
	return -1
}
