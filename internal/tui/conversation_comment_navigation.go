package tui

import (
	"strings"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

// browserConversationSectionIsCommentTarget reports whether a conversation
// section counts as a comment for comment navigation.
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
// the next (reviewNavigationForward) or previous (reviewNavigationBackward)
// comment section relative to currentLine. It reports false when no such
// section exists.
func browserConversationCommentNavigationTarget(document browserConversationDocument, currentLine int, direction reviewNavigationDirection, filter reviewCommentNavigationFilter) (int, bool) {
	headers := make([]browserConversationSectionHeaderLines, 0, len(document.sections))
	for index, section := range document.sections {
		if !browserConversationSectionMatchesCommentNavigationFilter(section, filter) {
			continue
		}
		headers = append(headers, document.sectionHeaderLines[index])
	}

	// Compare on headerLine; the cursor may sit inside a multi-line header.
	target, found := nearestTarget(headers, browserConversationSectionHeaderLines{headerLine: currentLine}, direction,
		func(target, current browserConversationSectionHeaderLines) bool {
			return target.headerLine < current.headerLine
		})
	if !found {
		return 0, false
	}
	return target.headerFocusLine, true
}

// applyConversationCommentNavigation jumps between comment sections in the
// Activities tab outside review mode. It returns a focus command or no commands.
func (program *Program) applyConversationCommentNavigation(message MsgMoveReviewComment) []Cmd {
	return program.applyDetailNavigationOutsideReview(CommentsDetailTab, func(summary githubdomain.PullRequest) (int, bool) {
		result, ok := program.pullRequestDetailForSummary(summary)
		if !ok || result.err != nil {
			return 0, false
		}
		width := maxInt(program.currentDetailDocument(nil).width, 1)
		document := program.currentPullRequestConversationDocument(summary, result.detail, width)
		currentLine := program.detailState.viewState.cursor.line
		return browserConversationCommentNavigationTarget(document, currentLine, message.Direction, message.Filter)
	})
}
