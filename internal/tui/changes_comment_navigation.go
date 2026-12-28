package tui

// changesCommentNavigationTarget returns the rendered row of the next
// (reviewNavigationForward) or previous (reviewNavigationBackward) comment
// thread header relative to currentRenderedLine. It reports false when no such
// header exists.
func changesCommentNavigationTarget(renderedRows []reviewDiffRenderedRow, currentRenderedLine int, direction reviewNavigationDirection, filter reviewCommentNavigationFilter) (int, bool) {
	headerLines := make([]int, 0, len(renderedRows))
	for renderedLine, row := range renderedRows {
		if reviewDiffRenderedRowMatchesCommentNavigationFilter(row, filter) {
			headerLines = append(headerLines, renderedLine)
		}
	}
	return nearestTarget(headerLines, currentRenderedLine, direction, intBefore)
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
	return program.applyCommentNavigationOutsideReview(ChangesDetailTab, message, func(summary any) (int, bool) {
		model, ok := program.currentBrowserChangesReadModel(summary, program.currentDetailDocument(nil))
		if !ok {
			return 0, false
		}
		return model.commentNavigationTarget(message.Direction, message.Filter)
	})
}
