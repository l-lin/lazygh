package tui

import (
	"testing"
)

func then_changesFileHeaderRenderedLine(t *testing.T, subject *Program, filePath string) int {
	t.Helper()

	summary, summaryOK := subject.selectedPullRequestSummaryForDetail()
	if !summaryOK {
		t.Fatal("expected a selected pull request summary for the detail view")
	}
	model, modelOK := subject.currentBrowserChangesReadModel(summary, subject.currentDetailDocument(nil))
	if !modelOK {
		t.Fatal("expected a browser changes read model")
	}
	return then_changesFileHeaderLine(t, model.renderedRows, filePath)
}

func TestUpdate_GivenMsgMoveReviewFileOnChangesTab_WhenMovingForward_ThenItReturnsAFocusCommandForTheNextFileHeader(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoFiles())

	widgetHeader := then_changesFileHeaderRenderedLine(t, subject, "widget.go")
	expected := then_changesFileHeaderRenderedLine(t, subject, "gadget.go")
	subject.detailState.viewState.cursor = detailPosition{line: widgetHeader, column: 0}

	actual := Update(subject, MsgMoveReviewFile{Delta: int(reviewNavigationForward)})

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

func TestUpdate_GivenMsgMoveReviewFileOnChangesTab_WhenMovingBackward_ThenItReturnsAFocusCommandForThePreviousFileHeader(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoFiles())

	gadgetHeader := then_changesFileHeaderRenderedLine(t, subject, "gadget.go")
	expected := then_changesFileHeaderRenderedLine(t, subject, "widget.go")
	subject.detailState.viewState.cursor = detailPosition{line: gadgetHeader, column: 0}

	actual := Update(subject, MsgMoveReviewFile{Delta: int(reviewNavigationBackward)})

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
}

func TestUpdate_GivenMsgMoveReviewFileOnChangesTab_WhenAtTheLastFile_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoFiles())

	gadgetHeader := then_changesFileHeaderRenderedLine(t, subject, "gadget.go")
	subject.detailState.viewState.cursor = detailPosition{line: gadgetHeader, column: 0}

	actual := Update(subject, MsgMoveReviewFile{Delta: int(reviewNavigationForward)})

	if len(actual) != 0 {
		t.Fatalf("expected no commands on the last file header, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewFileOnNonChangesTab_WhenOutsideReviewMode_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoFiles())
	subject.detailState.activeTab = fixedDetailTab(CommitsDetailTab)

	subject.detailState.viewState.cursor = detailPosition{line: 0, column: 0}

	actual := Update(subject, MsgMoveReviewFile{Delta: int(reviewNavigationForward)})

	if len(actual) != 0 {
		t.Fatalf("expected no commands outside the Changes tab, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewFileOnChangesTab_WhenTheTargetFileIsCollapsed_ThenItReturnsAFocusCommandForTheCollapsedHeader(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoFiles())
	summary, summaryOK := subject.selectedPullRequestSummaryForDetail()
	if !summaryOK {
		t.Fatal("expected a selected pull request summary for the detail view")
	}
	subject.browserCollapsedSectionStates[browserChangesFileSectionID(summary, "gadget.go")] = true
	then_noError(t, subject.afterStateChange(gui))

	widgetHeader := then_changesFileHeaderRenderedLine(t, subject, "widget.go")
	expected := then_changesFileHeaderRenderedLine(t, subject, "gadget.go")
	subject.detailState.viewState.cursor = detailPosition{line: widgetHeader, column: 0}

	actual := Update(subject, MsgMoveReviewFile{Delta: int(reviewNavigationForward)})

	if len(actual) != 1 {
		t.Fatalf("expected one focus-review-comment command, actual %d", len(actual))
	}
	subject.executeCmds(gui, actual)
	then_detailCursorIs(t, subject.detailState.viewState, detailPosition{line: expected, column: 0})
}

func TestUpdate_GivenMsgMoveReviewFileOnChangesTab_WhenTheDocumentWraps_ThenItReturnsAFocusCommandForTheNextFileHeader(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoFiles())
	subject.detailState.wrapWidth = 20
	then_noError(t, subject.afterStateChange(gui))

	widgetHeader := then_changesFileHeaderRenderedLine(t, subject, "widget.go")
	expected := then_changesFileHeaderRenderedLine(t, subject, "gadget.go")
	subject.detailState.viewState.cursor = detailPosition{line: widgetHeader, column: 0}

	actual := Update(subject, MsgMoveReviewFile{Delta: int(reviewNavigationForward)})

	if len(actual) != 1 {
		t.Fatalf("expected one focus-review-comment command, actual %d", len(actual))
	}
	subject.executeCmds(gui, actual)
	then_detailCursorIs(t, subject.detailState.viewState, detailPosition{line: expected, column: 0})
}

func TestUpdate_GivenMsgMoveReviewFileOutsideDetailViewFocus_WhenOutsideReviewMode_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoFiles())
	subject.model.FocusPullRequestsView()

	subject.detailState.viewState.cursor = detailPosition{line: 0, column: 0}

	actual := Update(subject, MsgMoveReviewFile{Delta: int(reviewNavigationForward)})

	if len(actual) != 0 {
		t.Fatalf("expected no commands outside the detail view focus, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewFileWithRawFileTabOpen_WhenOutsideReviewMode_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoFiles())

	// The cursor sits on the widget.go header, so the raw action has a target.
	widgetHeader := then_changesFileHeaderRenderedLine(t, subject, "widget.go")
	subject.detailState.viewState.cursor = detailPosition{line: widgetHeader, column: 0}
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	if _, rawActive := subject.activeRawFileTab(); !rawActive {
		t.Fatal("expected a displayed raw file tab")
	}

	actual := Update(subject, MsgMoveReviewFile{Delta: int(reviewNavigationForward)})

	if len(actual) != 0 {
		t.Fatalf("expected no commands over a raw document, actual %d", len(actual))
	}
}

func TestUpdate_GivenMsgMoveReviewFileOnCommitChangesTab_WhenOutsideReviewMode_ThenItReturnsNoCommands(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_changesNavigationProgram(t, gui, given_changesDiffWithTwoFiles())
	subject.detailState.activeTab = fixedDetailTab(CommitChangesDetailTab)

	subject.detailState.viewState.cursor = detailPosition{line: 0, column: 0}

	actual := Update(subject, MsgMoveReviewFile{Delta: int(reviewNavigationForward)})

	if len(actual) != 0 {
		t.Fatalf("expected no commands on the commit diff tab, actual %d", len(actual))
	}
}
