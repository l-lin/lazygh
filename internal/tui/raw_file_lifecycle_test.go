package tui

import (
	"strconv"
	"testing"

	githubdomain "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/githubcli"
)

func TestRestorePullRequestBrowserFromReviewMode_GivenRawTabsOpen_WhenReviewEnds_ThenRawTabsAreCleared(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	subject.restorePullRequestBrowserFromReviewMode()

	actual := subject.detailState.rawFileTabs
	if len(actual.tabs) != 0 || actual.pullRequestKey != "" {
		t.Fatalf("expected no raw tabs, actual %+v", actual)
	}
	if subject.detailState.activeTab.isRawFile() {
		t.Fatalf("expected a fixed tab to be active, actual %v", subject.detailState.activeTab)
	}
}

func TestApplyExitReviewMode_GivenRawTabsOpen_WhenReviewExits_ThenRawTabsAreCleared(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	subject.applyExitReviewMode()

	if actual := len(subject.detailState.rawFileTabs.tabs); actual != 0 {
		t.Fatalf("expected 0 raw tabs, actual %d", actual)
	}
}

func TestApplyCloseDetailRequested_GivenRawTabsOpen_WhenDetailCloses_ThenRawTabsAreKept(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	subject.applyCloseDetailRequested()

	if actual := len(subject.detailState.rawFileTabs.tabs); actual != 1 {
		t.Fatalf("expected 1 raw tab to be kept, actual %d", actual)
	}
	expected := true
	found := false
	for _, tab := range subject.visibleDetailTabs() {
		if tab.isRawFile() {
			found = true
			break
		}
	}
	if actual := found; actual != expected {
		t.Fatalf("expected raw tab visible after detail close, actual %v", actual)
	}
}

func TestApplyOpenPullRequestInBrowserView_GivenRawTabsOpen_WhenPRReopened_ThenRawTabsAreKept(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	subject.applyOpenPullRequestInBrowserView(MsgOpenPullRequestInBrowserView{Summary: given_browserChangesRawFileSummary(t, 42)})

	if actual := len(subject.detailState.rawFileTabs.tabs); actual != 1 {
		t.Fatalf("expected 1 raw tab to be kept, actual %d", actual)
	}
}

func given_browserChangesRawFileSummary(t *testing.T, number int) githubdomain.PullRequest {
	t.Helper()

	return githubcli.ToDomainPullRequestSummary(githubcli.PullRequest{
		Title:      "PR",
		Number:     number,
		Repository: githubcli.Repository{NameWithOwner: "acme/widgets"},
		URL:        "https://github.com/acme/widgets/pull/" + strconv.Itoa(number),
	})
}

func TestBuildDetailReadModel_GivenRawTabOfOtherPRActive_WhenReadingDetail_ThenRawContentIsNotRendered(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	subject.model.SetPullRequestRows(MyPullRequestsTab, given_secondPullRequestRows(t))
	subject.model.SelectPullRequestIndex(MyPullRequestsTab, 1)

	model := subject.buildDetailReadModel(80, false)

	if actual := model.rawFileTabKnown; actual {
		t.Fatalf("expected the raw tab of the other PR to be unknown, actual known with %v", model.rawFileTab)
	}
}

func TestVisibleDetailTabs_GivenPullRequestSwitchedAway_WhenBuildingTabs_ThenRawTabsOfTheOtherPRAreHidden(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	subject.model.SetPullRequestRows(MyPullRequestsTab, given_secondPullRequestRows(t))
	subject.model.SelectPullRequestIndex(MyPullRequestsTab, 1)

	actual := subject.visibleDetailTabs()

	for _, tab := range actual {
		if tab.isRawFile() {
			t.Fatalf("expected no raw tabs after the PR switch, actual contains %v", tab)
		}
	}
}

func given_secondPullRequestRows(t *testing.T) []PullRequestRow {
	t.Helper()

	return []PullRequestRow{
		given_browserChangesRawFileTestRow(t, 42),
		given_browserChangesRawFileTestRow(t, 43),
	}
}

func given_browserChangesRawFileTestRow(t *testing.T, number int) PullRequestRow {
	t.Helper()

	return myPullRequestRow(githubcli.PullRequest{Title: "PR", Number: number, Repository: githubcli.Repository{NameWithOwner: "acme/widgets"}, URL: "https://github.com/acme/widgets/pull/" + strconv.Itoa(number)})
}

func TestApplyCloseRawFileTabRequested_GivenRawTabOfAnotherPullRequest_WhenClosing_ThenTheHiddenTabIsKept(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))
	subject.navigationState.reviewSession.summary.Number = 43
	before := len(subject.detailState.rawFileTabs.tabs)

	// WHEN
	subject.applyCloseRawFileTabRequested(MsgCloseRawFileTabRequested{})

	// THEN
	// A hidden raw tab belongs to another pull request. Closing the pane of the
	// pull request on screen must not remove it.
	actual := len(subject.detailState.rawFileTabs.tabs)
	if actual != before {
		t.Fatalf("expected %d raw tabs, actual %d", before, actual)
	}
}

func TestApplyAdvanceDetailTab_GivenRawTabDisplayed_WhenSwitchingToChanges_ThenTheRawTabStaysOpen(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))
	subject.model.FocusDetailView()

	// WHEN
	subject.applyAdvanceDetailTab(MsgAdvanceDetailTab{Delta: -1})

	// THEN
	if subject.detailState.activeTab.isRawFile() {
		t.Fatalf("expected the Changes tab to be active, actual %v", subject.detailState.activeTab)
	}
	if actual := len(subject.detailState.rawFileTabs.tabs); actual != 1 {
		t.Fatalf("expected 1 raw tab to stay open, actual %d", actual)
	}
}

func TestApplyMoveReviewComment_GivenRawTabSwitchedToChanges_WhenMoving_ThenTheMotionWorksAgain(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))
	subject.model.FocusDetailView()
	subject.applyAdvanceDetailTab(MsgAdvanceDetailTab{Delta: -1})

	// WHEN
	commands := subject.applyMoveReviewComment(MsgMoveReviewComment{Direction: reviewNavigationForward})

	// THEN
	if len(commands) == 0 {
		t.Fatal("expected a focus command after switching to Changes, actual none")
	}
	if _, ok := commands[0].(focusReviewCommentCmd); !ok {
		t.Fatalf("expected focusReviewCommentCmd, actual %T", commands[0])
	}
}

func TestApplyMoveReviewFile_GivenRawTabDisplayedFromDetailFocus_WhenMoving_ThenTheSelectionStaysUnchanged(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))
	subject.model.FocusDetailView()
	before := subject.navigationState.reviewSession.selectedFileTreeRow
	activeTab := subject.detailState.activeTab
	cursor := subject.detailState.viewState.cursor

	// WHEN
	commands := subject.applyMoveReviewFile(MsgMoveReviewFile{Delta: 1})

	// THEN
	if len(commands) != 0 {
		t.Fatalf("expected no commands, actual %d", len(commands))
	}
	if actual := subject.navigationState.reviewSession.selectedFileTreeRow; actual != before {
		t.Fatalf("expected the selection to stay at %d, actual %d", before, actual)
	}
	if subject.detailState.activeTab != activeTab {
		t.Fatalf("expected the active tab to stay %v, actual %v", activeTab, subject.detailState.activeTab)
	}
	if subject.detailState.viewState.cursor != cursor {
		t.Fatalf("expected the cursor to stay %v, actual %v", cursor, subject.detailState.viewState.cursor)
	}
}

func TestApplyMoveReviewComment_GivenRawTabDisplayed_WhenMoving_ThenNoFocusCommandIsIssued(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))
	subject.detailState.viewState.cursor.line = reviewThreadRenderedRow(t, subject)
	before := subject.navigationState.reviewSession.selectedFileTreeRow

	// WHEN
	commands := subject.applyMoveReviewComment(MsgMoveReviewComment{Direction: reviewNavigationForward})

	// THEN
	if len(commands) != 0 {
		t.Fatalf("expected no commands, actual %d", len(commands))
	}
	if actual := subject.navigationState.reviewSession.selectedFileTreeRow; actual != before {
		t.Fatalf("expected the tree row to stay at %d, actual %d", before, actual)
	}
}

func TestApplyMoveReviewComment_GivenRawTabDisplayed_WhenMovingToUnresolved_ThenNoFocusCommandIsIssued(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))

	// WHEN
	commands := subject.applyMoveReviewComment(MsgMoveReviewComment{
		Direction: reviewNavigationBackward,
		Filter:    reviewCommentNavigationFilterUnresolvedOnly,
	})

	// THEN
	expected := 0
	if len(commands) != expected {
		t.Fatalf("expected %d commands, actual %d", expected, len(commands))
	}
}

func TestDetailTabNavigationAllowed_GivenReviewDescription_WhenCheckingNavigation_ThenItIsRejected(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))
	// The description replaces the tab area, so the tab keys have no bar to move on.
	subject.model.FocusUserView()

	// WHEN
	actual := subject.detailTabNavigationAllowed()

	// THEN
	expected := false
	if actual != expected {
		t.Fatalf("expected navigation rejected, actual %v", expected)
	}
}

func TestActionContext_GivenRawTabOfAnotherPullRequest_WhenBuildingContext_ThenTheRawTabIsNotActive(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))
	subject.navigationState.reviewSession.summary.Number = 43

	// WHEN
	context := subject.actionContext()

	// THEN
	expected := false
	if context.ActiveRawFileTab != expected {
		t.Fatalf("expected the hidden raw tab to be inactive, actual %v", expected)
	}
}
