package tui

import (
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	githubdomain "github.com/l-lin/lazygh/internal/github"
)

func buildPullRequestConversationSections(summary githubdomain.PullRequest, detail githubdomain.PullRequestDetail, width int, markdownRenderer MarkdownRenderer, wordWrapEnabled bool, connectedUserLogin string, collapsedSectionStates map[string]bool) []browserDetailSection {
	sections := buildPullRequestDiscussionSections(summary, detail, width, markdownRenderer, wordWrapEnabled, connectedUserLogin, collapsedSectionStates)
	// GitHub supplies commit dates, not the time a commit joined the PR.
	if opened, ok := parsePullRequestCommitTimestamp(detail.CreatedAt); ok {
		for _, commit := range detail.Commits {
			posted, ok := pullRequestCommitSortTime(commit)
			if !ok || !posted.After(opened) || strings.TrimSpace(commit.OID) == "" {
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
