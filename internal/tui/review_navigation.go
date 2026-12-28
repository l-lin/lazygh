package tui

import "github.com/jesseduffield/gocui"

type reviewNavigationDirection int

type reviewCommentNavigationFilter int

const (
	reviewNavigationBackward reviewNavigationDirection = -1
	reviewNavigationForward  reviewNavigationDirection = 1
)

const (
	reviewCommentNavigationFilterAll reviewCommentNavigationFilter = iota
	reviewCommentNavigationFilterUnresolvedOnly
)

// nearestTarget returns the navigation target from targets ordered in document
// order. Forward direction returns the first target after current. Backward
// direction returns the closest target before it. It reports false when no
// target exists in that direction.
func nearestTarget[T any](targets []T, current T, direction reviewNavigationDirection, before func(target, current T) bool) (T, bool) {
	var zero T
	if direction == reviewNavigationForward {
		for _, target := range targets {
			if before(current, target) {
				return target, true
			}
		}
		return zero, false
	}
	// Backward: scan from the end so the first match is the closest target above.
	for index := len(targets) - 1; index >= 0; index-- {
		if before(targets[index], current) {
			return targets[index], true
		}
	}
	return zero, false
}

func intBefore(target, current int) bool {
	return target < current
}

func (program *Program) previousReviewFile(gui *gocui.Gui, _ *gocui.View) error {
	return program.dispatch(gui, MsgMoveReviewFile{Delta: int(reviewNavigationBackward)})
}

func (program *Program) nextReviewFile(gui *gocui.Gui, _ *gocui.View) error {
	return program.dispatch(gui, MsgMoveReviewFile{Delta: int(reviewNavigationForward)})
}

func (program *Program) previousReviewComment(gui *gocui.Gui, _ *gocui.View) error {
	return program.dispatch(gui, MsgMoveReviewComment{Direction: reviewNavigationBackward})
}

func (program *Program) nextReviewComment(gui *gocui.Gui, _ *gocui.View) error {
	return program.dispatch(gui, MsgMoveReviewComment{Direction: reviewNavigationForward})
}

func (program *Program) previousReviewUnresolvedComment(gui *gocui.Gui, _ *gocui.View) error {
	return program.dispatch(gui, MsgMoveReviewComment{Direction: reviewNavigationBackward, Filter: reviewCommentNavigationFilterUnresolvedOnly})
}

func (program *Program) nextReviewUnresolvedComment(gui *gocui.Gui, _ *gocui.View) error {
	return program.dispatch(gui, MsgMoveReviewComment{Direction: reviewNavigationForward, Filter: reviewCommentNavigationFilterUnresolvedOnly})
}

type reviewCommentLocation struct {
	fileTreeRow  int
	renderedLine int
}

// before reports whether the location sorts above other in document order.
func (location reviewCommentLocation) before(other reviewCommentLocation) bool {
	if location.fileTreeRow != other.fileTreeRow {
		return location.fileTreeRow < other.fileTreeRow
	}
	return location.renderedLine < other.renderedLine
}

func reviewDiffRenderedRowIsThreadStatus(row reviewDiffRenderedRow) bool {
	return row.Thread != nil && row.Kind == reviewDiffRenderedRowKindInlineCommentHeader
}

func reviewDiffRenderedRowMatchesCommentNavigationFilter(row reviewDiffRenderedRow, filter reviewCommentNavigationFilter) bool {
	if !reviewDiffRenderedRowIsThreadStatus(row) {
		return false
	}
	if filter != reviewCommentNavigationFilterUnresolvedOnly {
		return true
	}
	return row.Thread != nil && !row.Thread.IsResolved
}
