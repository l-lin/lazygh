package tui

import (
	"testing"

	"github.com/jesseduffield/gocui"
	"strings"

	"github.com/l-lin/lazygh/internal/githubcli"
)

func given_changesDiffWithTwoThreads() githubcli.PullRequestDiff {
	diff := given_changesDiffForCommentNavigationTests()
	diff.Threads = []githubcli.PullRequestReviewThread{
		given_changesThreadForCommentNavigationTests("thread-1", 1, "First thread"),
		given_changesThreadForCommentNavigationTests("thread-2", 3, "Second thread"),
	}
	return diff
}

func given_changesDiffWithResolvedThread() githubcli.PullRequestDiff {
	diff := given_changesDiffForCommentNavigationTests()
	thread := given_changesThreadForCommentNavigationTests("thread-1", 1, "Resolved thread")
	thread.IsResolved = true
	diff.Threads = []githubcli.PullRequestReviewThread{thread}
	return diff
}

func given_changesDiffForCommentNavigationTests() githubcli.PullRequestDiff {
	return githubcli.PullRequestDiff{
		UnifiedDiff: strings.Join([]string{
			"diff --git a/widget.go b/widget.go",
			"index 0000000..1111111 100644",
			"--- a/widget.go",
			"+++ b/widget.go",
			"@@ -1,3 +1,3 @@",
			" context",
			"-old",
			"+new",
			"+another",
		}, "\n"),
		Files: []githubcli.PullRequestDiffFile{{Path: "widget.go", ChangeType: "modified", Additions: 2, Deletions: 1}},
	}
}

func given_changesThreadForCommentNavigationTests(id string, line int, body string) githubcli.PullRequestReviewThread {
	return githubcli.PullRequestReviewThread{
		ID:       id,
		Path:     "widget.go",
		Line:     line,
		DiffSide: "RIGHT",
		Comments: []githubcli.PullRequestComment{{
			ID:        "PRRC_" + id,
			Author:    &githubcli.PullRequestCommentAuthor{Login: "reviewer-one"},
			Body:      body,
			CreatedAt: "2026-05-31T09:00:00Z",
			DiffHunk:  "@@ -1,3 +1,3 @@\n context\n-old\n+new\n+another",
		}},
	}
}

func given_changesNavigationProgram(t *testing.T, gui *gocui.Gui, diff githubcli.PullRequestDiff) *Program {
	t.Helper()

	loader := &fakePullRequestDetailLoader{
		details: map[string]githubcli.PullRequestDetail{"acme/widgets#42": {
			Title: "First PR", Number: 42, Body: "Body", State: "OPEN", CreatedAt: "2026-05-31T09:00:00Z",
		}},
		diffs: map[string]githubcli.PullRequestDiff{"acme/widgets#42": diff},
	}
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), loader)
	subject.markdownRenderer = &fakeMarkdownRenderer{outputs: map[string]string{
		"First thread":  "First thread",
		"Second thread": "Second thread",
	}}
	subject.configureGUI(gui)

	then_noError(t, subject.layout(gui))
	then_noError(t, subject.openDetail(gui, nil))
	subject.detailState.activeTab = fixedDetailTab(ChangesDetailTab)
	then_noError(t, subject.afterStateChange(gui))
	return subject
}

func then_changesThreadHeaderRenderedLine(t *testing.T, subject *Program, threadID string) int {
	t.Helper()

	summary, summaryOK := subject.selectedPullRequestSummaryForDetail()
	if !summaryOK {
		t.Fatal("expected a selected pull request summary for the detail view")
	}
	model, modelOK := subject.currentBrowserChangesReadModel(summary, subject.currentDetailDocument(nil))
	if !modelOK {
		t.Fatal("expected a browser changes read model")
	}
	headerLine := reviewDiffThreadHeaderLineIndex(model.renderedRows, threadID)
	if headerLine < 0 {
		t.Fatalf("expected a thread header for %q in %q", threadID, reviewDiffRenderedRowsText(model.renderedRows))
	}
	return headerLine
}

func TestUpdate_GivenMsgMoveReviewCommentOnChangesTab_WhenMovingForward_ThenItReturnsAFocusCommandForTheNextThreadHeader(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoThreads())

	firstThreadHeader := then_changesThreadHeaderRenderedLine(t, subject, "thread-1")
	expected := then_changesThreadHeaderRenderedLine(t, subject, "thread-2")
	subject.detailState.viewState.cursor = detailPosition{line: firstThreadHeader, column: 0}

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
}

func TestUpdate_GivenMsgMoveReviewCommentOnChangesTab_WhenAtTheLastThread_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoThreads())

	lastThreadHeader := then_changesThreadHeaderRenderedLine(t, subject, "thread-2")
	subject.detailState.viewState.cursor = detailPosition{line: lastThreadHeader, column: 0}

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 0 {
		t.Fatalf("expected no commands on the last thread header, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentOnChangesTabWithUnresolvedFilter_WhenTheThreadIsResolved_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithResolvedThread())

	subject.detailState.viewState.cursor = detailPosition{line: 0, column: 0}

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward, Filter: reviewCommentNavigationFilterUnresolvedOnly})

	if len(actual) != 0 {
		t.Fatalf("expected no commands for a resolved thread, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentOnChangesTab_WhenMovingBackwardFromTheFirstThread_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoThreads())

	firstThreadHeader := then_changesThreadHeaderRenderedLine(t, subject, "thread-1")
	subject.detailState.viewState.cursor = detailPosition{line: firstThreadHeader, column: 0}

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationBackward})

	if len(actual) != 0 {
		t.Fatalf("expected no commands at the first thread header, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentOnChangesTab_WhenTheDocumentWraps_ThenItReturnsAFocusCommandForTheNextThreadHeader(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoThreads())
	subject.detailState.wrapWidth = 20
	then_noError(t, subject.afterStateChange(gui))

	firstThreadHeader := then_changesThreadHeaderRenderedLine(t, subject, "thread-1")
	expected := then_changesThreadHeaderRenderedLine(t, subject, "thread-2")
	subject.detailState.viewState.cursor = detailPosition{line: firstThreadHeader, column: 0}

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 1 {
		t.Fatalf("expected one focus-review-comment command, actual %d", len(actual))
	}
	subject.executeCmds(gui, actual)
	then_detailCursorIs(t, subject.detailState.viewState, detailPosition{line: expected, column: 0})
}

func TestUpdate_GivenMsgMoveReviewCommentOutsideDetailViewFocus_WhenOutsideReviewMode_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoThreads())
	subject.model.FocusPullRequestsView()

	subject.detailState.viewState.cursor = detailPosition{line: 0, column: 0}

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 0 {
		t.Fatalf("expected no commands outside the detail view focus, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentWithRawFileTabOpen_WhenOutsideReviewMode_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoThreads())

	// The cursor sits on the widget.go header, so the raw action has a target.
	widgetHeader := then_changesFileHeaderRenderedLine(t, subject, "widget.go")
	subject.detailState.viewState.cursor = detailPosition{line: widgetHeader, column: 0}
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	if _, rawActive := subject.activeRawFileTab(); !rawActive {
		t.Fatal("expected a displayed raw file tab")
	}

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 0 {
		t.Fatalf("expected no commands over a raw document, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewCommentOnCommitChangesTab_WhenOutsideReviewMode_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoThreads())
	subject.detailState.activeTab = fixedDetailTab(CommitChangesDetailTab)

	subject.detailState.viewState.cursor = detailPosition{line: 0, column: 0}

	actual := Update(subject, MsgMoveReviewComment{Direction: reviewNavigationForward})

	if len(actual) != 0 {
		t.Fatalf("expected no commands on the commit diff tab, actual %d", len(actual))
	}
}
