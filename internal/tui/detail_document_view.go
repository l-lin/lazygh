package tui

import (
	"slices"

	"github.com/jesseduffield/gocui"
	"github.com/l-lin/lazygh/internal/theme"
)

type detailViewportRenderer struct {
	view *gocui.View
	rows []string
}

func renderVisibleDetailDocumentView(view *gocui.View, document detailDocument, state detailViewState) {
	var renderer detailViewportRenderer
	renderer.render(view, document, state)
}

func (renderer *detailViewportRenderer) render(view *gocui.View, document detailDocument, state detailViewState) {
	if view == nil {
		return
	}

	viewportHeight := maxInt(1, viewPageSize(view))
	plan := planVisibleDetailViewport(document, state.originRow, viewportHeight)
	searchMatchRanges := detailSearchMatchRanges(state.searchMatches)
	rows := make([]string, 0, min(viewportHeight, document.rowCount()))
	appendRows := func(start, end int, options detailRowRenderOptions) {
		for _, row := range document.rows[start:end] {
			rows = append(rows, renderDetailRowWithOptions(document, row, searchMatchRanges, state, options))
		}
	}
	if plan.pinnedKnown {
		appendRows(plan.pinnedStartRow, plan.pinnedEndRow, detailRowRenderOptions{backgroundOverrideHex: theme.StickyFileHeaderBackgroundHex})
	}
	appendRows(plan.bodyStartRow, plan.bodyEndRow, detailRowRenderOptions{})

	// Compare ANSI output so style changes invalidate cells even when the text stays the same.
	if renderer.view != view || view.LinesHeight() == 0 || !slices.Equal(renderer.rows, rows) {
		view.Clear()
		for index, row := range rows {
			if index > 0 {
				view.WriteString("\n")
			}
			view.WriteString(row)
		}
		renderer.view = view
		renderer.rows = rows
	}

	cursorRow, cursorColumn := state.screenPosition(document)
	originX := 0
	innerWidth := view.InnerWidth()
	if innerWidth > 0 && cursorColumn >= innerWidth {
		originX = cursorColumn - innerWidth + 1
		cursorColumn = innerWidth - 1
	}
	cursorY := plan.bodyVerticalOrigin + (cursorRow - plan.bodyStartRow)
	if plan.pinnedKnown && cursorRow >= plan.pinnedStartRow && cursorRow < plan.pinnedEndRow {
		cursorY = cursorRow - plan.pinnedStartRow
	}
	view.SetOrigin(originX, 0)
	view.SetCursor(cursorColumn, maxInt(cursorY, 0))
}
