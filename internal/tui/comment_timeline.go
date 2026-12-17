package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	githubdomain "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/theme"
)

func buildPullRequestConversationSections(summary githubdomain.PullRequest, detail githubdomain.PullRequestDetail, width int, markdownRenderer MarkdownRenderer, wordWrapEnabled bool, connectedUserLogin string, collapsedSectionStates map[string]bool) []browserDetailSection {
	sections := buildPullRequestDiscussionSections(summary, detail, max(1, width-2), markdownRenderer, wordWrapEnabled, connectedUserLogin, collapsedSectionStates)
	now := time.Now()
	for i := range sections {
		section := &sections[i]
		section.header = renderActivityHeader(*section, now, width)
	}
	// GitHub supplies commit dates, not the time a commit joined the PR.
	if opened, ok := parsePullRequestCommitTimestamp(detail.CreatedAt); ok {
		for _, commit := range detail.Commits {
			posted, ok := activityCommitTime(commit, opened)
			if !ok {
				continue
			}
			sections = append(sections, browserDetailSection{
				id:           browserDetailSectionID(pullRequestDetailKey(summary.Repository, summary.Number), "commit", 0, commit.OID),
				commit:       &commit,
				activityTime: posted,
				header:       renderConversationCommit(summary, commit, activityAge(now.Sub(posted)), width),
			})
		}
	}
	slices.SortStableFunc(sections, func(a, b browserDetailSection) int { return b.activityTime.Compare(a.activityTime) })
	return sections
}

func activityCommitTime(commit githubdomain.PullRequestCommit, opened time.Time) (time.Time, bool) {
	posted, ok := pullRequestCommitSortTime(commit)
	return posted, ok && posted.After(opened) && strings.TrimSpace(commit.OID) != ""
}

func renderActivityHeader(section browserDetailSection, now time.Time, width int) string {
	label := ""
	if !section.activityTime.IsZero() {
		label = activityAge(now.Sub(section.activityTime))
	}
	header := section.header
	if thread := section.inlineThread; thread != nil {
		comment := pullRequestInlineCommentFromThread(*thread)
		fixed := ansi.StringWidth(header) - ansi.StringWidth(comment.Path)
		available := activityTitleWidth(width, label, fixed+min(6, ansi.StringWidth(comment.Path))) - fixed
		if excess := ansi.StringWidth(comment.Path) - available; excess > 0 && available > 0 {
			comment.Path = ansi.TruncateLeft(comment.Path, excess+1, "…")
			header = detailInlineCommentLocationIcon + " " + renderInlineThreadHeaderLine(
				pullRequestInlineCommentLocation(comment), section.collapsed, inlineThreadStatusBadges(thread.IsResolved, thread.IsOutdated))
		}
	} else if review := section.review; review != nil {
		author := firstNonEmpty(pullRequestReviewAuthorLogin(review.Author), "Unknown reviewer")
		fixed := ansi.StringWidth(header) - ansi.StringWidth(author)
		budget := activityTitleWidth(width, label, fixed+min(4, ansi.StringWidth(author)))
		if budget > fixed && ansi.StringWidth(header) > budget {
			header = strings.Replace(header, " "+author+" ", " "+ansi.Truncate(author, budget-fixed, "…")+" ", 1)
		}
		if section.body == "" {
			reactions := renderReactionGroups(review.ReactionGroups)
			if reactions != "" && ansi.StringWidth(header+" "+reactions) <= budget {
				header += " " + reactions
			}
		}
	}
	return alignActivityAge(header, label, width)
}

const minActivityRuleWidth = 3

func activityTitleWidth(width int, label string, minimum int) int {
	if label == "" {
		return max(min(width, minimum), width-1-minActivityRuleWidth)
	}
	available := width - len(label) - 2
	if available < minimum {
		return width
	}
	if available < minimum+minActivityRuleWidth {
		return available
	}
	return available - minActivityRuleWidth
}

func activityAge(age time.Duration) string {
	const day = 24 * time.Hour
	for _, unit := range []struct {
		duration time.Duration
		suffix   string
	}{
		{365 * day, "y"}, {30 * day, "mo"}, {7 * day, "w"}, {day, "d"}, {time.Hour, "h"}, {time.Minute, "m"},
	} {
		if age >= unit.duration {
			return fmt.Sprintf("%d%s ago", age/unit.duration, unit.suffix)
		}
	}
	return "now"
}

func alignActivityAge(header, label string, width int) string {
	header = ansi.Truncate(header, width, "…")
	gap := width - ansi.StringWidth(header) - len(label)
	if label != "" && gap < 2 {
		return header
	}
	if label != "" {
		label = " " + styleText(label, foregroundColorEscape(theme.InactiveTitleHex))
		gap--
	}
	if gap > minActivityRuleWidth {
		return header + " " + styleText(strings.Repeat(iconActivityRule, gap-1), foregroundColorEscape(theme.MutedHex)) + label
	}
	if label == "" {
		return header
	}
	return header + strings.Repeat(" ", gap) + label
}

func discussionTime(value string) time.Time {
	posted, _ := parsePullRequestCommitTimestamp(value)
	return posted
}

func latestThreadActivity(thread githubdomain.PullRequestReviewThread) time.Time {
	var latest time.Time
	for _, comment := range thread.Comments {
		if posted := discussionTime(comment.CreatedAt); posted.After(latest) {
			latest = posted
		}
	}
	return latest
}

func renderConversationCommit(summary githubdomain.PullRequest, commit githubdomain.PullRequestCommit, stamp string, width int) string {
	sha := shortPullRequestCommitOID(commit.OID)
	prefix := iconCommit + " " + sha
	if width < ansi.StringWidth(prefix) {
		return ansi.Truncate(prefix, width, "…")
	}
	available := width - ansi.StringWidth(prefix) - 1
	link := styleText(sha, underlineEscape)
	if url, ok := githubdomain.PullRequestCommitChangesURL(summary.Repository, summary.Number, commit.OID); ok {
		link = hyperlinkText(url, stylePullRequestReferenceText(sha), underlineEscape)
	}
	row := iconCommit + " " + link
	if available <= 0 {
		return row
	}
	subject := strings.Join(strings.Fields(commit.MessageHeadline), " ")
	if subject != "" {
		row += " " + truncateCommitSubject(subject, stamp, available)
	}
	return alignActivityAge(row, stamp, width)
}

func truncateCommitSubject(subject, stamp string, available int) string {
	const minSubjectWidth = 10
	budget := activityTitleWidth(available, stamp, min(minSubjectWidth, ansi.StringWidth(subject)))
	return ansi.Truncate(subject, budget, "…")
}
