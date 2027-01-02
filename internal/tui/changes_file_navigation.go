package tui

import githubdomain "github.com/l-lin/lazygh/internal/github"

// changesFileNavigationTarget returns the rendered row of the next
// (reviewNavigationForward) or previous (reviewNavigationBackward) file header
// relative to currentRenderedLine. It reports false when no such header exists.
func changesFileNavigationTarget(renderedRows []reviewDiffRenderedRow, currentRenderedLine int, direction reviewNavigationDirection) (int, bool) {
	headerLines := make([]int, 0, len(renderedRows))
	for renderedLine, row := range renderedRows {
		if row.Kind == reviewDiffRenderedRowKindFileHeader {
			headerLines = append(headerLines, renderedLine)
		}
	}
	return nearestTarget(headerLines, currentRenderedLine, direction, intBefore)
}

// fileNavigationTarget resolves the navigation target for the rendered rows of
// the current Changes tab document.
func (model browserChangesReadModel) fileNavigationTarget(direction reviewNavigationDirection) (int, bool) {
	return changesFileNavigationTarget(model.renderedRows, model.currentRenderedLine(), direction)
}

// applyChangesFileNavigation jumps between changed files in the Changes tab
// outside review mode. It returns a focus command or no commands.
func (program *Program) applyChangesFileNavigation(message MsgMoveReviewFile) []Cmd {
	return program.applyDetailNavigationOutsideReview(ChangesDetailTab, func(summary githubdomain.PullRequest) (int, bool) {
		model, ok := program.currentBrowserChangesReadModel(summary, program.currentDetailDocument(nil))
		if !ok {
			return 0, false
		}
		return model.fileNavigationTarget(reviewNavigationDirection(message.Delta))
	})
}
