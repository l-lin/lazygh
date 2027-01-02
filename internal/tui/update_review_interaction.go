package tui

import githubdomain "github.com/l-lin/lazygh/internal/github"

func (program *Program) applyMoveReviewFile(message MsgMoveReviewFile) []Cmd {
	if !program.reviewModeActive() {
		if program.detailState.activeTab.isFixed(ChangesDetailTab) {
			return program.applyChangesFileNavigation(message)
		}
		return nil
	}

	// A raw tab owns no diff rows. Ignore the file motion from raw detail
	// focus; file tree movement from the tree pane stays independent.
	if program.model.Focus() == FocusDetailView {
		if _, ok := program.activeRawFileTab(); ok {
			return nil
		}
	}

	selectableRows, ok := program.reviewSessionFileRows()
	if !ok || len(selectableRows) == 0 {
		return nil
	}

	program.adjustReviewSessionFileSelection(message.Delta)
	return nil
}

// applyDetailNavigationOutsideReview moves the detail cursor on a tab outside
// review mode. resolveTarget computes the target line from the selected pull
// request summary. It returns a focus command or no commands.
func (program *Program) applyDetailNavigationOutsideReview(tab DetailTab, resolveTarget func(githubdomain.PullRequest) (int, bool)) []Cmd {
	if program.model == nil || program.model.Focus() != FocusDetailView {
		return nil
	}
	if !program.shouldShowPullRequestDetailTabs() || !program.detailState.activeTab.isFixed(tab) {
		return nil
	}
	summary, ok := program.selectedPullRequestSummaryForDetail()
	if !ok {
		return nil
	}
	target, ok := resolveTarget(summary)
	if !ok {
		return nil // silent no-op at the ends
	}

	program.clearDetailPendingPrefix()
	return []Cmd{focusReviewCommentCmd{RenderedLine: target}}
}

func (program *Program) applyMoveReviewComment(message MsgMoveReviewComment) []Cmd {
	if !program.reviewModeActive() {
		if program.detailState.activeTab.isFixed(ChangesDetailTab) {
			return program.applyChangesCommentNavigation(message)
		}
		return program.applyConversationCommentNavigation(message)
	}

	// Never dispatch a diff focus command against a raw document, even from
	// tree focus. The comment motion selects rows and focuses rendered lines,
	// so a displayed raw tab rejects it before any state change.
	if _, ok := program.activeRawFileTab(); ok {
		return nil
	}

	target, ok := program.currentReviewCommentNavigationReadModel().target(message.Direction, message.Filter)
	if !ok {
		return nil
	}

	program.clearDetailPendingPrefix()
	program.setReviewSessionSelectedFileTreeRow(target.fileTreeRow)
	return []Cmd{focusReviewCommentCmd{RenderedLine: target.renderedLine}}
}

func (program *Program) applyToggleReviewTreeRowVisibility() {
	if !program.reviewModeActive() || program.model.Focus() != FocusPullRequestsView || program.reviewTreeFoldBlocked() {
		return
	}

	visibleTree, _, ok := program.reviewSessionCurrentTree()
	if !ok || len(visibleTree.Rows) == 0 {
		return
	}
	selectedRowIndex := clampIndex(program.navigationState.reviewSession.selectedFileTreeRow, len(visibleTree.Rows))
	selectedRow := visibleTree.Rows[selectedRowIndex]

	rawTree, _, rawTreeOK := program.reviewSessionRawTree()
	if !rawTreeOK {
		return
	}
	targetRow, ok := reviewDiffTreeNearestFoldableRow(rawTree, selectedRow.ID)
	if !ok {
		return
	}
	program.setReviewSessionTreeRowCollapsed(targetRow.ID, !reviewDiffTreeRowCollapsed(targetRow, program.navigationState.reviewSession.collapsedTreeRowIDs))
	updatedVisibleTree := reviewDiffTreeVisibleRows(rawTree, program.navigationState.reviewSession.collapsedTreeRowIDs)
	program.setReviewSessionSelectedFileTreeRow(reviewDiffTreePreferredVisibleRowIndex(rawTree, updatedVisibleTree, targetRow.ID))
}

func (program *Program) applySetAllReviewTreeFolds(message MsgSetAllReviewTreeFolds) {
	if !program.reviewModeActive() || program.model.Focus() != FocusPullRequestsView || program.reviewTreeFoldBlocked() {
		program.clearPendingSelectionPrefix()
		return
	}

	rawTree, _, ok := program.reviewSessionRawTree()
	if !ok || len(rawTree.Rows) == 0 {
		return
	}
	currentVisibleTree, _, visibleTreeOK := program.reviewSessionCurrentTree()
	if !visibleTreeOK || len(currentVisibleTree.Rows) == 0 {
		return
	}
	selectedRowID := currentVisibleTree.Rows[clampIndex(program.navigationState.reviewSession.selectedFileTreeRow, len(currentVisibleTree.Rows))].ID
	if !program.setAllReviewSessionTreeRowsCollapsed(rawTree, message.Collapsed) {
		return
	}

	updatedVisibleTree := reviewDiffTreeVisibleRows(rawTree, program.navigationState.reviewSession.collapsedTreeRowIDs)
	program.setReviewSessionSelectedFileTreeRow(reviewDiffTreePreferredVisibleRowIndex(rawTree, updatedVisibleTree, selectedRowID))
}

func (program *Program) applyToggleInlineConversationVisibility(message MsgToggleInlineConversationVisibility) []Cmd {
	return []Cmd{toggleInlineConversationVisibilityCmd{}}
}

func (program *Program) applySetAllDetailFolds(message MsgSetAllDetailFolds) []Cmd {
	return []Cmd{setAllDetailFoldsCmd{Collapsed: message.Collapsed}}
}
