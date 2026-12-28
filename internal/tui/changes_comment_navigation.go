package tui

// changesCommentNavigationTarget returns the rendered row of the next
// (direction > 0) or previous (direction < 0) comment thread header relative
// to currentRenderedLine. It reports false when no such header exists.
func changesCommentNavigationTarget(renderedRows []reviewDiffRenderedRow, currentRenderedLine int, direction reviewNavigationDirection, filter reviewCommentNavigationFilter) (int, bool) {
	target, found := -1, false
	for renderedLine, row := range renderedRows {
		if !reviewDiffRenderedRowMatchesCommentNavigationFilter(row, filter) {
			continue
		}
		if direction > 0 {
			// Rows run top to bottom; the first match wins.
			if renderedLine > currentRenderedLine {
				return renderedLine, true
			}
			continue
		}
		// Backward: keep the last match so the scan ends on the nearest
		// thread header above the cursor.
		if renderedLine < currentRenderedLine {
			target, found = renderedLine, true
		}
	}
	return target, found
}

// commentNavigationTarget resolves the navigation target for the rendered
// rows of the current Changes tab document.
func (model browserChangesReadModel) commentNavigationTarget(direction reviewNavigationDirection, filter reviewCommentNavigationFilter) (int, bool) {
	return changesCommentNavigationTarget(model.renderedRows, model.currentRenderedLine(), direction, filter)
}

func (model browserChangesReadModel) currentRenderedLine() int {
	document := model.selection.document
	if len(document.rows) == 0 {
		return 0
	}
	rowIndex := document.rowIndexForPosition(model.selection.state.cursor)
	if rowIndex < 0 || rowIndex >= len(document.rows) {
		return 0
	}
	return document.rows[rowIndex].line
}

// applyChangesCommentNavigation jumps between comment threads in the Changes
// tab outside review mode. It returns a focus command or no commands.
func (program *Program) applyChangesCommentNavigation(message MsgMoveReviewComment) []Cmd {
	if program.model == nil || program.model.Focus() != FocusDetailView {
		return nil
	}
	if !program.shouldShowPullRequestDetailTabs() || program.detailState.activeTab != ChangesDetailTab {
		return nil
	}
	summary, ok := program.selectedPullRequestSummaryForDetail()
	if !ok {
		return nil
	}
	model, ok := program.currentBrowserChangesReadModel(summary, program.currentDetailDocument(nil))
	if !ok {
		return nil
	}

	target, ok := model.commentNavigationTarget(message.Direction, message.Filter)
	if !ok {
		return nil // silent no-op at the ends
	}

	program.clearDetailPendingPrefix()
	return []Cmd{focusReviewCommentCmd{RenderedLine: target}}
}
