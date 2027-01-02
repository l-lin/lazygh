package tui

import (
	"testing"

	"github.com/jesseduffield/gocui"

	"github.com/l-lin/lazygh/internal/githubcli"
)

func given_conversationNavigationProgram(t *testing.T, gui *gocui.Gui, detail githubcli.PullRequestDetail) (*Program, browserConversationDocument) {
	t.Helper()

	loader := &fakePullRequestDetailLoader{
		details: map[string]githubcli.PullRequestDetail{"acme/widgets#42": detail},
	}
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), loader)
	subject.markdownRenderer = &fakeMarkdownRenderer{outputs: map[string]string{
		"First comment":  "First comment",
		"Second comment": "Second comment",
	}}
	subject.configureGUI(gui)

	then_noError(t, subject.layout(gui))
	then_noError(t, subject.openDetail(gui, nil))
	subject.detailState.activeTab = fixedDetailTab(CommentsDetailTab)
	then_noError(t, subject.refreshDetailView(gui))

	summary, summaryOK := subject.selectedPullRequestSummaryForDetail()
	if !summaryOK {
		t.Fatal("expected a selected pull request summary for the detail view")
	}
	result, resultOK := subject.pullRequestDetailForSummary(summary)
	if !resultOK || result.err != nil {
		t.Fatalf("expected a loaded pull request detail, actual ok %v err %v", resultOK, result.err)
	}
	width := maxInt(subject.currentDetailDocument(nil).width, 1)
	return subject, subject.currentPullRequestConversationDocument(summary, result.detail, width)
}

func then_threadHeaderLineOf(t *testing.T, document browserConversationDocument, threadID string) int {
	t.Helper()

	for index, section := range document.sections {
		if section.inlineThread != nil && section.inlineThread.ID == threadID {
			return document.sectionHeaderLines[index].headerFocusLine
		}
	}
	t.Fatalf("expected a thread section with ID %q, actual %q", threadID, document.text)
	return -1
}

func given_conversationDetailWithResolvedAndUnresolvedThreads() githubcli.PullRequestDetail {
	return githubcli.PullRequestDetail{
		Title: "First PR", Number: 42, Body: "Body", State: "OPEN", CreatedAt: "2026-05-19T09:00:00Z",
		InlineCommentThreads: []githubcli.PullRequestReviewThread{
			{
				ID: "thread-unresolved", Path: "widget.go", Line: 3, DiffSide: "RIGHT",
				Comments: []githubcli.PullRequestComment{{ID: "PRRC_1", Body: "Unresolved thread body", CreatedAt: "2026-05-19T10:00:00Z"}},
			},
			{
				ID: "thread-resolved", Path: "widget.go", Line: 7, DiffSide: "RIGHT", IsResolved: true,
				Comments: []githubcli.PullRequestComment{{ID: "PRRC_2", Body: "Resolved thread body", CreatedAt: "2026-05-19T11:00:00Z"}},
			},
		},
	}
}

func then_commentHeaderLineOf(t *testing.T, document browserConversationDocument, body string) int {
	t.Helper()

	for index, section := range document.sections {
		if section.comment != nil && section.comment.Body == body {
			return document.sectionHeaderLines[index].headerFocusLine
		}
	}
	t.Fatalf("expected a comment section with body %q, actual %q", body, document.text)
	return -1
}

func TestUpdate_GivenMsgMoveReviewCommentOnActivitiesTab_WhenMovingForward_ThenItReturnsAFocusCommandForTheNextCommentHeader(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject, document := given_conversationNavigationProgram(t, gui, githubcli.PullRequestDetail{
		Title: "First PR", Number: 42, Body: "Body", State: "OPEN", CreatedAt: "2026-05-19T09:00:00Z",
		Comments: []githubcli.PullRequestComment{
			{ID: "C1", Body: "First comment", CreatedAt: "2026-05-19T10:00:00Z"},
			{ID: "C2", Body: "Second comment", CreatedAt: "2026-05-19T11:00:00Z"},
		},
		Commits: []githubcli.PullRequestCommit{{OID: "abcdef1234567890", MessageHeadline: "Commit headline", CommittedDate: "2026-05-19T12:00:00Z"}},
	})

	// The commit is the newest section, so the cursor starts on it. Forward
	// must skip nothing here but land on the newest comment header.
	expected := then_commentHeaderLineOf(t, document, "Second comment")

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 1 {
		t.Fatalf("expected one focus-review-comment command, actual %d", len(actual))
	}
	command, ok := actual[0].(focusReviewCommentCmd)
	if !ok {
		t.Fatalf("expected a focusReviewCommentCmd, actual %T", actual[0])
	}
	if command.RenderedLine != expected {
		t.Fatalf("expected rendered line %d, actual %d", expected, command.RenderedLine)
	}

	subject.executeCmds(gui, actual)

	then_detailCursorIs(t, subject.detailState.viewState, detailPosition{line: expected, column: 0})

	// From the oldest comment header, backward must skip nothing and land on
	// the newest comment header above it.
	firstCommentHeader := then_commentHeaderLineOf(t, document, "First comment")
	subject.detailState.viewState.cursor = detailPosition{line: firstCommentHeader, column: 0}

	actual = Update(subject, MsgMoveReviewComment{Direction: reviewNavigationBackward})

	if len(actual) != 1 {
		t.Fatalf("expected one focus-review-comment command, actual %d", len(actual))
	}
	command, ok = actual[0].(focusReviewCommentCmd)
	if !ok {
		t.Fatalf("expected a focusReviewCommentCmd, actual %T", actual[0])
	}
	if command.RenderedLine != expected {
		t.Fatalf("expected rendered line %d, actual %d", expected, command.RenderedLine)
	}
}

func TestUpdate_GivenMsgMoveReviewCommentOnActivitiesTab_WhenAtTheLastComment_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject, document := given_conversationNavigationProgram(t, gui, githubcli.PullRequestDetail{
		Title: "First PR", Number: 42, Body: "Body", State: "OPEN", CreatedAt: "2026-05-19T09:00:00Z",
		Comments: []githubcli.PullRequestComment{
			{ID: "C1", Body: "First comment", CreatedAt: "2026-05-19T10:00:00Z"},
			{ID: "C2", Body: "Second comment", CreatedAt: "2026-05-19T11:00:00Z"},
		},
	})
	lastCommentHeader := then_commentHeaderLineOf(t, document, "First comment")
	subject.detailState.viewState.cursor = detailPosition{line: lastCommentHeader, column: 0}

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 0 {
		t.Fatalf("expected no commands at the last comment, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentOnAnotherTab_WhenMovingForward_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject, _ := given_conversationNavigationProgram(t, gui, githubcli.PullRequestDetail{
		Title: "First PR", Number: 42, Body: "Body", State: "OPEN",
		Comments: []githubcli.PullRequestComment{{ID: "C1", Body: "First comment", CreatedAt: "2026-05-19T10:00:00Z"}},
	})
	subject.detailState.activeTab = fixedDetailTab(DescriptionDetailTab)

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 0 {
		t.Fatalf("expected no commands outside the Activities tab, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentWithUnresolvedFilter_WhenOnlyIssueCommentsExist_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject, _ := given_conversationNavigationProgram(t, gui, githubcli.PullRequestDetail{
		Title: "First PR", Number: 42, Body: "Body", State: "OPEN",
		Comments: []githubcli.PullRequestComment{{ID: "C1", Body: "First comment", CreatedAt: "2026-05-19T10:00:00Z"}},
	})

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward, Filter: reviewCommentNavigationFilterUnresolvedOnly})

	if len(actual) != 0 {
		t.Fatalf("expected no commands for the unresolved-only filter, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentWithUnresolvedFilterOnActivitiesTab_WhenMovingForward_ThenItJumpsToTheUnresolvedThreadAndSkipsTheResolvedOne(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject, document := given_conversationNavigationProgram(t, gui, given_conversationDetailWithResolvedAndUnresolvedThreads())

	// Sections sort newest first, so the resolved thread header comes first.
	// Forward from the top must skip it and land on the unresolved thread.
	subject.detailState.viewState.cursor = detailPosition{line: 0, column: 0}
	expected := then_threadHeaderLineOf(t, document, "thread-unresolved")

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward, Filter: reviewCommentNavigationFilterUnresolvedOnly})

	if len(actual) != 1 {
		t.Fatalf("expected one focus-review-comment command, actual %d", len(actual))
	}
	command, ok := actual[0].(focusReviewCommentCmd)
	if !ok {
		t.Fatalf("expected a focusReviewCommentCmd, actual %T", actual[0])
	}
	if command.RenderedLine != expected {
		t.Fatalf("expected rendered line %d, actual %d", expected, command.RenderedLine)
	}

	subject.executeCmds(gui, actual)
	then_detailCursorIs(t, subject.detailState.viewState, detailPosition{line: expected, column: 0})

	// Backward from the newest line must also skip the resolved thread and
	// land on the unresolved thread header above it.
	subject.detailState.viewState.cursor = detailPosition{line: len(document.text), column: 0}

	actual = Update(subject, MsgMoveReviewComment{Direction: reviewNavigationBackward, Filter: reviewCommentNavigationFilterUnresolvedOnly})

	if len(actual) != 1 {
		t.Fatalf("expected one focus-review-comment command, actual %d", len(actual))
	}
	command, ok = actual[0].(focusReviewCommentCmd)
	if !ok {
		t.Fatalf("expected a focusReviewCommentCmd, actual %T", actual[0])
	}
	if command.RenderedLine != expected {
		t.Fatalf("expected rendered line %d, actual %d", expected, command.RenderedLine)
	}
}

func TestUpdate_GivenMsgMoveReviewCommentWithUnresolvedFilterOnActivitiesTab_WhenAllThreadsAreResolved_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	detail := given_conversationDetailWithResolvedAndUnresolvedThreads()
	detail.InlineCommentThreads[0].IsResolved = true
	subject, _ := given_conversationNavigationProgram(t, gui, detail)
	subject.detailState.viewState.cursor = detailPosition{line: 0, column: 0}

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward, Filter: reviewCommentNavigationFilterUnresolvedOnly})

	if len(actual) != 0 {
		t.Fatalf("expected no commands when all threads are resolved, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentWithoutComments_WhenMovingForward_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject, _ := given_conversationNavigationProgram(t, gui, githubcli.PullRequestDetail{
		Title: "First PR", Number: 42, Body: "Body", State: "OPEN", CreatedAt: "2026-05-19T09:00:00Z",
		Commits: []githubcli.PullRequestCommit{{OID: "abcdef1234567890", MessageHeadline: "Commit headline", CommittedDate: "2026-05-19T12:00:00Z"}},
	})

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 0 {
		t.Fatalf("expected no commands when the tab has no comments, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentOnActivitiesTab_WhenDetailViewIsNotFocused_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject, _ := given_conversationNavigationProgram(t, gui, githubcli.PullRequestDetail{
		Title: "First PR", Number: 42, Body: "Body", State: "OPEN",
		Comments: []githubcli.PullRequestComment{{ID: "C1", Body: "First comment", CreatedAt: "2026-05-19T10:00:00Z"}},
	})
	subject.model.FocusPullRequestsView()

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 0 {
		t.Fatalf("expected no commands outside the detail view focus, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentOnActivitiesTab_WhenARawFileTabIsDisplayed_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject, _ := given_conversationNavigationProgram(t, gui, githubcli.PullRequestDetail{
		Title: "First PR", Number: 42, Body: "Body", State: "OPEN",
		Comments: []githubcli.PullRequestComment{{ID: "C1", Body: "First comment", CreatedAt: "2026-05-19T10:00:00Z"}},
	})

	// A displayed raw tab replaces the fixed tab, so the Activities motion is
	// a no-op and the cursor stays put.
	subject.detailState.activeTab = rawFileDetailTab("widget.go")

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 0 {
		t.Fatalf("expected no commands over a raw document, actual %d", len(actual))
	}
}
