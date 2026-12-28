package tui

import (
	"testing"
)

func given_changesCommentNavigationRows() []reviewDiffRenderedRow {
	files := buildReviewDiffData(given_changesDiffWithTwoThreads()).Files
	return buildPullRequestChangesRenderedRowsForViewerWithWordWrap(files, &fakeMarkdownRenderer{}, 72, false, nil, nil, "")
}

func then_changesThreadHeaderLine(t *testing.T, renderedRows []reviewDiffRenderedRow, threadID string) int {
	t.Helper()

	headerLine := reviewDiffThreadHeaderLineIndex(renderedRows, threadID)
	if headerLine < 0 {
		t.Fatalf("expected a thread header for %q in %q", threadID, reviewDiffRenderedRowsText(renderedRows))
	}
	return headerLine
}

func TestChangesCommentNavigationTarget_GivenTwoThreadHeaders_WhenMovingForward_ThenItReturnsTheNextThreadHeader(t *testing.T) {
	renderedRows := given_changesCommentNavigationRows()
	firstThreadHeader := then_changesThreadHeaderLine(t, renderedRows, "thread-1")
	expected := then_changesThreadHeaderLine(t, renderedRows, "thread-2")

	actual, actualFound := changesCommentNavigationTarget(renderedRows, firstThreadHeader, reviewNavigationForward, reviewCommentNavigationFilterAll)

	if !actualFound {
		t.Fatal("expected a forward navigation target")
	}
	if actual != expected {
		t.Fatalf("expected forward target %d, actual %d", expected, actual)
	}
}

func TestChangesCommentNavigationTarget_GivenTwoThreadHeaders_WhenMovingBackward_ThenItReturnsThePreviousThreadHeader(t *testing.T) {
	renderedRows := given_changesCommentNavigationRows()
	secondThreadHeader := then_changesThreadHeaderLine(t, renderedRows, "thread-2")
	expected := then_changesThreadHeaderLine(t, renderedRows, "thread-1")

	actual, actualFound := changesCommentNavigationTarget(renderedRows, secondThreadHeader, reviewNavigationBackward, reviewCommentNavigationFilterAll)

	if !actualFound {
		t.Fatal("expected a backward navigation target")
	}
	if actual != expected {
		t.Fatalf("expected backward target %d, actual %d", expected, actual)
	}
}

func TestChangesCommentNavigationTarget_GivenOnlyResolvedThreads_WhenUsingTheUnresolvedFilter_ThenItReturnsNoTarget(t *testing.T) {
	files := buildReviewDiffData(given_changesDiffWithResolvedThread()).Files
	renderedRows := buildPullRequestChangesRenderedRowsForViewerWithWordWrap(files, &fakeMarkdownRenderer{}, 72, false, nil, nil, "")

	actual, actualFound := changesCommentNavigationTarget(renderedRows, 0, reviewNavigationForward, reviewCommentNavigationFilterUnresolvedOnly)

	if actualFound {
		t.Fatalf("expected no unresolved-only target, actual %d", actual)
	}
}

func TestChangesCommentNavigationTarget_GivenTheLastThreadHeader_WhenMovingForward_ThenItReturnsNoTarget(t *testing.T) {
	renderedRows := given_changesCommentNavigationRows()
	lastThreadHeader := then_changesThreadHeaderLine(t, renderedRows, "thread-2")

	actual, actualFound := changesCommentNavigationTarget(renderedRows, lastThreadHeader, reviewNavigationForward, reviewCommentNavigationFilterAll)

	if actualFound {
		t.Fatalf("expected no forward target on the last thread header, actual %d", actual)
	}
}
