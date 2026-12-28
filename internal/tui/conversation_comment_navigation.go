package tui

import (
	"strings"
)

// browserConversationSectionIsCommentTarget reports whether a conversation
// section counts as a comment for ]c / [c navigation.
// Commits and reviews without a body are not comments.
func browserConversationSectionIsCommentTarget(section browserDetailSection) bool {
	if section.commit != nil {
		return false
	}
	if section.review != nil {
		return strings.TrimSpace(section.body) != ""
	}
	return section.comment != nil || section.inlineThread != nil || section.inlineComment != nil
}

// browserConversationSectionMatchesCommentNavigationFilter reports whether a
// section counts as a navigation target for the given filter. The unresolved
// filter only matches unresolved inline threads; issue comments and reviews
// have no resolution state.
func browserConversationSectionMatchesCommentNavigationFilter(section browserDetailSection, filter reviewCommentNavigationFilter) bool {
	if filter == reviewCommentNavigationFilterUnresolvedOnly {
		return section.inlineThread != nil && !section.inlineThread.IsResolved
	}
	return browserConversationSectionIsCommentTarget(section)
}

// browserConversationCommentNavigationTarget returns the header focus line of
// the next (direction > 0) or previous (direction < 0) comment section
// relative to currentLine. It reports false when no such section exists.
func browserConversationCommentNavigationTarget(document browserConversationDocument, currentLine int, direction reviewNavigationDirection, filter reviewCommentNavigationFilter) (int, bool) {
	target, found := -1, false
	for index := range document.sections {
		if !browserConversationSectionMatchesCommentNavigationFilter(document.sections[index], filter) {
			continue
		}
		header := document.sectionHeaderLines[index]
		if direction > 0 {
			// Sections are ordered top to bottom; the first match wins.
			if header.headerLine > currentLine {
				return header.headerFocusLine, true
			}
			continue
		}
		// Backward: keep the last match so the scan ends on the nearest
		// comment section above the cursor.
		if header.headerLine < currentLine {
			target, found = header.headerFocusLine, true
		}
	}
	return target, found
}

// applyConversationCommentNavigation jumps between comment sections in the
// Activities tab outside review mode. It returns a focus command or no commands.
func (program *Program) applyConversationCommentNavigation(message MsgMoveReviewComment) []Cmd {
	if program.model == nil || program.model.Focus() != FocusDetailView {
		return nil
	}
	if !program.shouldShowPullRequestDetailTabs() || program.detailState.activeTab != CommentsDetailTab {
		return nil
	}
	summary, ok := program.selectedPullRequestSummaryForDetail()
	if !ok {
		return nil
	}
	result, ok := program.pullRequestDetailForSummary(summary)
	if !ok || result.err != nil {
		return nil
	}

	width := maxInt(program.currentDetailDocument(nil).width, 1)
	document := program.currentPullRequestConversationDocument(summary, result.detail, width)
	currentLine := program.detailState.viewState.cursor.line
	target, ok := browserConversationCommentNavigationTarget(document, currentLine, message.Direction, message.Filter)
	if !ok {
		return nil // silent no-op at the ends
	}

	program.clearDetailPendingPrefix()
	return []Cmd{focusReviewCommentCmd{RenderedLine: target}}
}
