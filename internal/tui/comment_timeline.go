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
	sections := buildPullRequestDiscussionSections(summary, detail, width, markdownRenderer, wordWrapEnabled, connectedUserLogin, collapsedSectionStates)
	now := time.Now()
	for i := range sections {
		section := &sections[i]
		section.header = renderActivityHeader(section.header, section.activityTime, now, width)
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
				header:       renderConversationCommit(summary, commit, posted, width),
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

func renderActivityHeader(header string, posted, now time.Time, width int) string {
	if posted.IsZero() {
		return header
	}
	age := now.Sub(posted)
	label := "now"
	const day = 24 * time.Hour
	for _, unit := range []struct {
		duration time.Duration
		suffix   string
	}{
		{365 * day, "y"}, {30 * day, "mo"}, {7 * day, "w"}, {day, "d"}, {time.Hour, "h"}, {time.Minute, "m"},
	} {
		if age >= unit.duration {
			label = fmt.Sprintf("%d%s ago", age/unit.duration, unit.suffix)
			break
		}
	}
	gap := width - ansi.StringWidth(header) - len(label)
	if gap < 2 {
		return header
	}
	return header + strings.Repeat(" ", gap) + styleText(label, foregroundColorEscape(theme.InactiveTitleHex))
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

func renderConversationCommit(summary githubdomain.PullRequest, commit githubdomain.PullRequestCommit, posted time.Time, width int) string {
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
	const minSubjectWidth = 10
	stamp := formatTimestamp(posted.Format(time.RFC3339))
	if available < len(stamp)+2+minSubjectWidth {
		stamp = posted.UTC().Format(time.DateOnly)
	}
	subject := strings.Join(strings.Fields(commit.MessageHeadline), " ")
	if available < len(stamp)+2+minSubjectWidth {
		return row + " " + ansi.Truncate(subject, available, "…")
	}
	subject = ansi.Truncate(subject, available-len(stamp)-2, "…")
	return row + " " + subject + strings.Repeat(" ", available-len(stamp)-ansi.StringWidth(subject)) + stamp
}
