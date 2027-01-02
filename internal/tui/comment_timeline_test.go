package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	gh "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/githubcli"
	"github.com/l-lin/lazygh/internal/theme"
)

func TestCommitHeader_GivenTimelineDates_WhenRendered_ThenAgeFitsAtRight(t *testing.T) {
	// GIVEN
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	commit := gh.PullRequestCommit{OID: "abcdefg", MessageHeadline: "Fix login", CommittedDate: "2026-05-20T10:00:00Z", AuthoredDate: "2026-05-19T10:00:00Z"}
	for _, tc := range []struct {
		width    int
		expected string
	}{
		{32, "● abcdefg Fix login ───── 2h ago"},
		{27, "● abcdefg Fix login  2h ago"},
		{24, "● abcdefg Fix login"},
	} {
		// WHEN
		actual := ansi.Strip(renderCommitTimelineHeader(gh.PullRequest{}, commit, tc.width, now))
		// THEN
		if actual != tc.expected {
			t.Errorf("got %q, want %q", actual, tc.expected)
		}
	}
	commit.CommittedDate = ""
	actual := ansi.Strip(renderCommitTimelineHeader(gh.PullRequest{}, commit, 32, now))
	if expected := "● abcdefg Fix login ───── 1d ago"; actual != expected {
		t.Errorf("got %q, want %q", actual, expected)
	}
	commit.AuthoredDate = ""
	commit.MessageHeadline = "Fix login with a much longer title"
	actual = ansi.Strip(renderCommitTimelineHeader(gh.PullRequest{}, commit, 24, now))
	if expected := "● abcdefg Fix login… ───"; actual != expected {
		t.Errorf("got %q, want %q", actual, expected)
	}
}

func TestActivityTimeline_GivenLongDiff_WhenWrapped_ThenBothLinesContinue(t *testing.T) {
	// GIVEN
	document := newBrowserConversationDetailDocument("│ 1 : 2 │ abcdefghijklmnop", 14, true)
	// WHEN
	if document.rowCount() < 2 {
		t.Fatal("expected a wrapped diff")
	}
	actual := string(detailRowPrefixLine(document, document.rows[1]).runes)
	// THEN
	// The prefix ends at the separator '│': the body keeps every rune after
	// it, including the space that follows the separator.
	expected := "│       │"
	if actual != expected {
		t.Fatalf("got %q, want %q", actual, expected)
	}
}

func TestActivityTimeline_GivenMixedEntries_WhenRendered_ThenOnlyAdjacentHeadersNeedConnectors(t *testing.T) {
	// GIVEN
	sections := []browserDetailSection{
		{header: "Comment", body: "first\n\nsecond"},
		{header: "Review", collapsed: true, body: "hidden"},
		{header: "Commit"},
		{header: "Thread", body: "reply"},
	}
	// WHEN
	document := buildBrowserConversationDocument(sections)
	actual := ansi.Strip(document.text)
	// THEN
	expected := "Comment\n│ first\n│\n│ second\nReview\n│\nCommit\n│\nThread\n  reply"
	if actual != expected {
		t.Fatalf("got %q, want %q", actual, expected)
	}
	cursor, ok := document.sectionAtCursor(9)
	if !ok || cursor.headerLine != 8 || !cursor.inBody || cursor.bodyLine != 0 {
		t.Fatalf("wrong reply cursor: %+v", cursor)
	}
}

func TestCommentTimeline_GivenMixedActivity_WhenRendering_ThenLatestReplySetsThreadPosition(t *testing.T) {
	const opened = "2026-01-01T00:00:00Z"
	model := browserDetailReadModel{width: 80, markdownRenderer: &fakeMarkdownRenderer{}, detail: gh.PullRequestDetail{
		CreatedAt:            opened,
		Comments:             []gh.PullRequestComment{{Body: "general", CreatedAt: "2026-01-02T00:00:00Z"}},
		Reviews:              []gh.PullRequestReview{{Body: "review", SubmittedAt: "2026-01-04T00:00:00Z"}},
		InlineCommentThreads: []gh.PullRequestReviewThread{{Path: "a.go", Comments: []gh.PullRequestComment{{Body: "first", CreatedAt: opened}, {Body: "reply", CreatedAt: "2026-01-05T00:00:00Z"}}}},
		Commits:              []gh.PullRequestCommit{{OID: "1111111", CommittedDate: opened}, {OID: "2222222", CommittedDate: "2026-01-03T00:00:00Z"}},
	}}
	actual := model.conversationSections()
	for _, section := range actual {
		if !strings.Contains(section.header, "───") || strings.Contains(section.body, "━") || ansi.StringWidth(section.header) != model.width {
			t.Errorf("unexpected activity boundary: %q", section.header)
		}
	}
	if count := pullRequestDetailActivityCount(model.detail); count != len(actual) {
		t.Fatalf("activity count %d, sections %d", count, len(actual))
	}
	if len(actual) != 4 || actual[0].inlineThread == nil || !strings.HasPrefix(ansi.Strip(actual[0].header), detailInlineCommentLocationIcon+" ") || actual[1].review == nil || !strings.Contains(actual[2].header, "2222222") || actual[3].comment == nil {
		t.Fatalf("unexpected timeline: %s", model.renderConversationsTab())
	}
}

func TestCommentTimeline_GivenReviewsWithoutText_WhenRendering_ThenOnlySubmittedDecisionsGetCompactRows(t *testing.T) {
	author := &gh.PullRequestCommentAuthor{Login: "alex"}
	groups := []gh.ReactionGroup{{Content: gh.ReactionContentHeart, TotalCount: 2}}
	model := browserDetailReadModel{width: 80, markdownRenderer: &fakeMarkdownRenderer{}, detail: gh.PullRequestDetail{Reviews: []gh.PullRequestReview{
		{Author: author, State: "CHANGES_REQUESTED", SubmittedAt: "2026-01-01T00:00:00Z"},
		{Author: author, State: "DISMISSED", SubmittedAt: "2026-01-02T00:00:00Z"},
		{Author: author, State: "APPROVED", SubmittedAt: "2026-01-03T00:00:00Z", ReactionGroups: groups},
		{State: "COMMENTED", SubmittedAt: "2026-01-04T00:00:00Z", Body: " "},
		{State: "PENDING", Body: "draft"},
	}}}
	actual := model.conversationSections()
	expected := []string{iconReviewApprove + " alex Approved", iconReviewDismissed + " alex Dismissed", iconRequestChanges + " alex Changes requested"}
	if len(actual) != len(expected) || pullRequestDetailActivityCount(model.detail) != len(expected) {
		t.Fatalf("unexpected reviews: %+v", actual)
	}
	if !strings.Contains(ansi.Strip(actual[0].header), "❤️ 2") {
		t.Errorf("missing approval reactions: %q", actual[0].header)
	}
	for i, row := range actual {
		if row.body != "" || row.review == nil || !strings.Contains(ansi.Strip(row.header), expected[i]) || strings.Contains(row.header, browserDetailExpandedChevron) {
			t.Errorf("expected compact %q, actual %+v", expected[i], row)
		}
	}
}

func TestCommentTimeline_GivenNarrowReview_WhenRendering_ThenTheDecisionStaysIntact(t *testing.T) {
	model := browserDetailReadModel{width: 28, detail: gh.PullRequestDetail{Reviews: []gh.PullRequestReview{{
		Author: &gh.PullRequestCommentAuthor{Login: "alex"}, State: "CHANGES_REQUESTED", SubmittedAt: "2026-01-01T00:00:00Z",
	}}}}
	actual := ansi.Strip(model.renderConversationsTab())
	expected := "Changes requested"
	if !strings.Contains(actual, expected) || ansi.StringWidth(actual) > model.width {
		t.Fatalf("expected %q in %q", expected, actual)
	}
}

func TestReviewActivityTitle_GivenReviewState_WhenRendering_ThenIconAndPillUseStateColors(t *testing.T) {
	for _, tc := range []struct{ state, icon, label, foreground, background string }{
		{"APPROVED", iconReviewApprove, "Approved", theme.SuccessHex, theme.SuccessBackgroundHex},
		{"CHANGES_REQUESTED", iconRequestChanges, "Changes requested", theme.FailureHex, theme.FailureBackgroundHex},
		{"DISMISSED", iconReviewDismissed, "Dismissed", theme.MutedHex, theme.PendingBackgroundHex},
		{"COMMENTED", iconReviewComment, "Commented", theme.CommentAuthorBadgeHex, theme.CommentAuthorBadgeBackgroundHex},
		{"OTHER", iconReview, "Reviewed", theme.ActiveTextHex, theme.PendingBackgroundHex},
	} {
		icon, title := reviewActivityTitle(gh.PullRequestReview{State: tc.state, Author: &gh.PullRequestCommentAuthor{Login: "alex"}})
		actual := icon + " " + title
		expected := styleText(tc.icon, foregroundColorEscape(tc.foreground)) + " alex " + renderRoundedPill(tc.label, tc.foreground, tc.background)
		if actual != expected {
			t.Errorf("%s: expected %q, actual %q", tc.state, expected, actual)
		}
	}
}

func TestReviewActivityTitle_GivenMatchingSuccessColors_WhenRendering_ThenPillUsesNeutralBackground(t *testing.T) {
	original := theme.SuccessBackgroundHex
	t.Cleanup(func() { theme.SuccessBackgroundHex = original })
	theme.SuccessBackgroundHex = theme.SuccessHex

	_, actual := reviewActivityTitle(gh.PullRequestReview{State: "APPROVED"})
	expected := renderRoundedPill("Approved", theme.SuccessHex, theme.PendingBackgroundHex)
	if !strings.HasSuffix(actual, expected) {
		t.Fatalf("expected pill %q, actual %q", expected, actual)
	}
}

func TestActivityHeader_GivenDiscussionTime_WhenRendering_ThenItAlignsTheAgeWithoutWrapping(t *testing.T) {
	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)
	header := renderBrowserDetailSectionHeader("Comment", false, "#ffffff")
	for _, tc := range []struct {
		age      time.Duration
		width    int
		expected string
	}{
		{30 * time.Second, 20, " Comment ────── now"},
		{2 * time.Hour, 20, " Comment ─── 2h ago"},
		{2 * time.Hour, 17, " Comment  2h ago"},
		{2 * time.Hour, 12, " Comment"},
	} {
		actual := ansi.Strip(renderActivityHeader(browserDetailSection{header: header, activityTime: now.Add(-tc.age)}, now, tc.width))
		if actual != tc.expected {
			t.Errorf("expected %q, actual %q", tc.expected, actual)
		}
	}
}

func TestCommentTimeline_GivenCollapsedThreadWithLongPath_WhenRendering_ThenHeaderKeepsLocationAndStatus(t *testing.T) {
	model := browserDetailReadModel{width: 54, markdownRenderer: &fakeMarkdownRenderer{}, detail: gh.PullRequestDetail{
		InlineCommentThreads: []gh.PullRequestReviewThread{{Path: strings.Repeat("目录/", 15) + "main.go", Line: 42, IsResolved: true, IsOutdated: true}},
	}}
	actual := ansi.Strip(model.renderConversationsTab())
	for _, expected := range []string{browserDetailCollapsedChevron, "main.go:42", "Resolved", "Outdated", "───"} {
		if !strings.Contains(actual, expected) || ansi.StringWidth(actual) != model.width {
			t.Fatalf("expected %q in one header, actual %q", expected, actual)
		}
	}
}

func TestCommentTimeline_GivenOnlyCommits_WhenResizing_ThenEachCommitFitsOneRow(t *testing.T) {
	model := browserDetailReadModel{detail: gh.PullRequestDetail{CreatedAt: "2000-01-01T00:00:00Z", Commits: []gh.PullRequestCommit{{OID: "ab279f312", MessageHeadline: strings.Repeat("界", 60), AuthoredDate: time.Now().Add(-150 * time.Minute).UTC().Format(time.RFC3339)}}}}
	for width, expected := range map[int]string{80: "2h ago", 36: "2h ago", 24: "…"} {
		model.width = width
		actual := ansi.Strip(model.renderConversationsTab())
		if !strings.HasPrefix(actual, iconCommit+" ab279f3 ") || !strings.HasSuffix(actual, expected) || ansi.StringWidth(actual) > width || strings.Contains(actual, "\n") {
			t.Errorf("width %d: %q", width, actual)
		}
	}
}

func TestCommentTimeline_GivenCommitSubject_WhenSelectingCommitActions_ThenBothTargetTheFullSHA(t *testing.T) {
	detail := given_pullRequestDetailWithCommitsForCommitChangesTests()
	detail.CreatedAt = "2026-05-01T00:00:00Z"
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), &fakePullRequestDetailLoader{details: map[string]githubcli.PullRequestDetail{"acme/widgets#42": detail}})
	opener := &fakeLinkOpener{}
	subject.linkOpener = opener
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)
	then_noError(t, subject.layout(gui))
	then_noError(t, subject.openDetail(gui, nil))
	then_noError(t, subject.nextDetailTab(gui, nil))
	view, err := gui.View(viewDetailName)
	then_noError(t, err)
	given_cursorOnDetailText(t, subject, view, "newer commit")
	expected := detail.Commits[0].OID
	then_noError(t, subject.afterStateChange(gui))
	for _, key := range "gxgf" {
		handler := given_handlerForBinding(t, subject.keybindingSpecs(), viewDetailName, key)
		then_noError(t, handler(gui, view))
	}
	if actual := opener.urls; len(actual) != 1 || !strings.HasSuffix(actual[0], expected) {
		t.Fatalf("gx targets: %v", actual)
	}
	if actual := subject.detailState.commitDiffTab.commitOID; actual != expected {
		t.Fatalf("gf target: %q", actual)
	}
}
