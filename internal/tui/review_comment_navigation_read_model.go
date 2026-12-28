package tui

type reviewCommentNavigationFile struct {
	fileTreeRow  int
	renderedRows []reviewDiffRenderedRow
}

type reviewCommentNavigationReadModel struct {
	active              bool
	selectedFileTreeRow int
	selection           detailCursorSelection
	files               []reviewCommentNavigationFile
}

func (model reviewCommentNavigationReadModel) currentPosition() (int, int) {
	currentFileTreeRow := model.selectedFileTreeRow
	if !model.active {
		return currentFileTreeRow, 0
	}

	rowIndex := model.selection.document.rowIndexForPosition(model.selection.state.cursor)
	if rowIndex < 0 || rowIndex >= len(model.selection.document.rows) {
		return currentFileTreeRow, 0
	}
	return currentFileTreeRow, model.selection.document.rows[rowIndex].line
}

func (model reviewCommentNavigationReadModel) commentLocations(filter reviewCommentNavigationFilter) []reviewCommentLocation {
	locations := make([]reviewCommentLocation, 0)
	for _, file := range model.files {
		for renderedLine, row := range file.renderedRows {
			if !reviewDiffRenderedRowMatchesCommentNavigationFilter(row, filter) {
				continue
			}
			locations = append(locations, reviewCommentLocation{fileTreeRow: file.fileTreeRow, renderedLine: renderedLine})
		}
	}
	return locations
}

func (model reviewCommentNavigationReadModel) target(direction reviewNavigationDirection, filter reviewCommentNavigationFilter) (reviewCommentLocation, bool) {
	locations := model.commentLocations(filter)
	if len(locations) == 0 {
		return reviewCommentLocation{}, false
	}

	currentFileTreeRow, currentRenderedLine := model.currentPosition()
	current := reviewCommentLocation{fileTreeRow: currentFileTreeRow, renderedLine: currentRenderedLine}
	return nearestTarget(locations, current, direction, reviewCommentLocation.before)
}
