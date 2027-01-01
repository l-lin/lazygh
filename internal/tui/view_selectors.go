package tui

import githubdomain "github.com/l-lin/lazygh/internal/github"

func (program *Program) detailDiffSplitViewEnabled() bool {
	if program == nil {
		return false
	}
	return program.detailState.diffSplitViewEnabled
}

func (program *Program) currentPullRequestChangesRenderedRows(summary githubdomain.PullRequest, files []reviewDiffFile, width int) []reviewDiffRenderedRow {
	splitView := program.detailDiffSplitViewEnabled()
	if cacheKey, ok := pullRequestChangesRenderedRowsCacheKey(summary, width, splitView); ok {
		if rows, ok := program.pullRequestChangesRenderedRowsForKey(cacheKey); ok {
			return rows
		}

		rows := program.buildChangesRowsForRenderCache(files, width, splitView,
			program.browserCollapsedChangesThreadIDs(summary, files), program.browserCollapsedChangesFileIDs(summary, files))
		program.cachePullRequestChangesRenderedRows(cacheKey, rows)
		return rows
	}

	return program.buildChangesRowsForRenderCache(files, width, splitView,
		program.browserCollapsedChangesThreadIDs(summary, files), program.browserCollapsedChangesFileIDs(summary, files))
}

func (program *Program) currentCommitDiffRenderedRows(pullRequestKey string, commitOID string, files []reviewDiffFile, width int) []reviewDiffRenderedRow {
	splitView := program.detailDiffSplitViewEnabled()
	collapsedThreadIDs := program.browserCollapsedCommitDiffThreadIDs(pullRequestKey, commitOID, files)
	collapsedFileIDs := program.browserCollapsedCommitDiffFileIDs(pullRequestKey, commitOID, files)
	if cacheKey, ok := commitDiffRenderedRowsCacheKey(pullRequestKey, commitOID, width, splitView); ok {
		if rows, ok := program.pullRequestChangesRenderedRowsForKey(cacheKey); ok {
			return rows
		}

		rows := program.buildChangesRowsForRenderCache(files, width, splitView, collapsedThreadIDs, collapsedFileIDs)
		program.cachePullRequestChangesRenderedRows(cacheKey, rows)
		return rows
	}

	return program.buildChangesRowsForRenderCache(files, width, splitView, collapsedThreadIDs, collapsedFileIDs)
}

func (program *Program) buildChangesRowsForRenderCache(files []reviewDiffFile, width int, splitView bool, collapsedThreadIDs map[string]bool, collapsedFileIDs map[string]bool) []reviewDiffRenderedRow {
	if splitView {
		return buildPullRequestChangesSplitRows(files, program.markdownRenderer, width, program.detailWordWrapEnabled(), collapsedThreadIDs, collapsedFileIDs, program.currentConnectedUserLogin())
	}
	return buildPullRequestChangesRenderedRowsForViewerWithWordWrap(files, program.markdownRenderer, width, program.detailWordWrapEnabled(), collapsedThreadIDs, collapsedFileIDs, program.currentConnectedUserLogin())
}

func (program *Program) currentReviewDiffRenderedRows(file reviewDiffFile, width int) []reviewDiffRenderedRow {
	cacheKey := program.reviewDiffRenderKey(file, width)
	if entry, ok := program.cachedReviewDiffRenderEntry(cacheKey); ok && len(entry.rows) > 0 {
		return entry.rows
	}

	rows := program.buildReviewDiffRowsForRenderCache(file, width)
	entry, _ := program.cachedReviewDiffRenderEntry(cacheKey)
	entry.rows = rows
	program.storeReviewDiffRenderEntry(cacheKey, entry)
	return rows
}

func (program *Program) buildReviewDiffRowsForRenderCache(file reviewDiffFile, width int) []reviewDiffRenderedRow {
	if program.detailDiffSplitViewEnabled() {
		return buildReviewDiffSplitFileRows(file, program.markdownRenderer, width, program.detailWordWrapEnabled(), program.navigationState.reviewSession.collapsedThreadIDs, program.currentConnectedUserLogin())
	}
	return buildReviewDiffRenderedRowsWithCollapsedThreadsForViewerAndWordWrap(file, program.markdownRenderer, width, program.detailWordWrapEnabled(), program.navigationState.reviewSession.collapsedThreadIDs, program.currentConnectedUserLogin())
}

func (program *Program) currentReviewDiffDocument(file reviewDiffFile, width int) detailDocument {
	cacheKey := program.reviewDiffRenderKey(file, width)
	if entry, ok := program.cachedReviewDiffRenderEntry(cacheKey); ok && len(entry.document.rows) > 0 {
		return entry.document
	}

	rows := program.currentReviewDiffRenderedRows(file, width)
	document := newReviewDiffDetailDocumentWithWordWrap(rows, width, program.reviewDiffDocumentWordWrapEnabled())
	entry, _ := program.cachedReviewDiffRenderEntry(cacheKey)
	entry.document = document
	program.storeReviewDiffRenderEntry(cacheKey, entry)
	return document
}

// reviewDiffDocumentWordWrapEnabled keeps split rows on one screen row.
func (program *Program) reviewDiffDocumentWordWrapEnabled() bool {
	return reviewDiffDocumentWordWrap(program.detailDiffSplitViewEnabled(), program.detailWordWrapEnabled())
}
