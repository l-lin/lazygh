package tui

import (
	"errors"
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

func TestUpdate_GivenTabClosedAndReopened_WhenCompletionsArrive_ThenTheNewRequestWins(t *testing.T) {
	// A closed and reopened tab is a new request. A late completion of the
	// old request must not replace the content of the new one, in both
	// arrival orders.
	for _, deliverOldFirst := range []bool{true, false} {
		// GIVEN
		subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
		subject.navigationState.reviewSession.selectedFileTreeRow = 1
		subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
		oldLoadID := rawFileLoadID(1)
		subject.detailState = subject.detailState.withRawFileTabClosed("acme/widgets#42", "internal/tui/new name.go")
		subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
		newLoadID := given_issuedRawFileLoadID(t, subject, "internal/tui/new name.go")
		if newLoadID == oldLoadID {
			t.Fatalf("expected a new load ID after reopen, actual %d", newLoadID)
		}
		oldCompletion := MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/new name.go", LoadID: oldLoadID, Content: "old"}
		newCompletion := MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/new name.go", LoadID: newLoadID, Content: "new"}

		// WHEN
		if deliverOldFirst {
			Update(subject, oldCompletion)
			Update(subject, newCompletion)
		} else {
			Update(subject, newCompletion)
			Update(subject, oldCompletion)
		}

		// THEN
		tab, ok := subject.detailState.rawFileTabs.tabFor("internal/tui/new name.go")
		if !ok {
			t.Fatalf("expected raw tab present, actual missing")
		}
		expected := "new"
		if tab.content != expected {
			t.Fatalf("deliverOldFirst=%v: expected content %q, actual %q", deliverOldFirst, expected, tab.content)
		}
	}
}

func TestUpdate_GivenTabReopened_WhenTheOldRequestFailsLate_ThenTheNewTabStaysLoading(t *testing.T) {
	// GIVEN
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	oldLoadID := rawFileLoadID(1)
	subject.detailState = subject.detailState.withRawFileTabClosed("acme/widgets#42", "internal/tui/new name.go")
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	// WHEN the old request reports a late failure
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/new name.go", LoadID: oldLoadID, Err: errors.New("boom")})

	// THEN
	tab, _ := subject.detailState.rawFileTabs.tabFor("internal/tui/new name.go")
	if tab.status != rawFileTabLoading {
		t.Fatalf("expected the reopened tab to stay loading, actual %+v", tab)
	}
	if tab.errorMessage != "" {
		t.Fatalf("expected no stale error, actual %q", tab.errorMessage)
	}
}

func TestUpdate_GivenDuplicateCompletion_WhenAppliedAgain_ThenTheCacheStaysIntact(t *testing.T) {
	// GIVEN a delivered tab and a cached document for its pull request
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))
	cacheKey := pullRequestDetailDocumentCacheKey{pullRequestKey: "acme/widgets#42", tab: DescriptionDetailTab, variant: "sentinel", width: 80}
	subject.cachePullRequestDetailDocument(cacheKey, detailDocument{text: []rune("sentinel")})

	// WHEN the same completion arrives a second time
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/render.go", LoadID: 1, Content: "duplicate"})

	// THEN the stale result is rejected and the cache is not invalidated
	if _, ok := subject.pullRequestDetailDocumentForKey(cacheKey); !ok {
		t.Fatalf("expected the cached document to survive, actual dropped")
	}
	tab, _ := subject.detailState.rawFileTabs.tabFor("internal/tui/render.go")
	if tab.content != "raw review content\nline two\n" {
		t.Fatalf("expected the first content kept, actual %q", tab.content)
	}
}

func TestApplyExitReviewMode_GivenRawTabsUsed_WhenReviewReentered_ThenLoadIDsKeepIncreasing(t *testing.T) {
	// GIVEN
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	subject.applyExitReviewMode()

	// WHEN a new review session opens the same path
	second := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	second.navigationState.reviewSession.selectedFileTreeRow = 1
	second.detailState = subject.detailState.withRawFileTabsCleared()
	second.applyViewRawFileRequested(MsgViewRawFileRequested{})

	// THEN the counter never resets, so old completions stay stale
	tab, _ := second.detailState.rawFileTabs.tabFor("internal/tui/new name.go")
	if tab.loadID != 2 {
		t.Fatalf("expected load ID 2 after review exit, actual %d", tab.loadID)
	}
}

func TestUpdate_GivenHiddenRawTab_WhenItsCompletionArrives_ThenItSettles(t *testing.T) {
	// GIVEN a raw tab that is open but not the active tab
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	loadID := given_issuedRawFileLoadID(t, subject, "internal/tui/new name.go")
	subject.detailState.activeTab = fixedDetailTab(ChangesDetailTab)

	// WHEN the completion arrives while the tab is hidden behind Changes
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/new name.go", LoadID: loadID, Content: "hidden content"})

	// THEN
	tab, _ := subject.detailState.rawFileTabs.tabFor("internal/tui/new name.go")
	if tab.status != rawFileTabReady || tab.content != "hidden content" {
		t.Fatalf("expected a ready hidden tab, actual %+v", tab)
	}
}
