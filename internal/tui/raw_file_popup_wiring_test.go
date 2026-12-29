package tui

import (
	"testing"
)

func TestCurrentActionsPopupActions_GivenBrowserChangesTabCursorOnAFile_WhenBuildingActions_ThenViewRawFileIsShownAndCloseIsHidden(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)

	actions := subject.currentActionsPopupActions()

	actualViewIndex := indexOfActionsPopupAction(actions, viewRawFileActionTitle)
	actualCloseIndex := indexOfActionsPopupAction(actions, closeRawFileTabActionTitle)
	expectedViewPresent, expectedClosePresent := true, false
	if (actualViewIndex >= 0) != expectedViewPresent {
		t.Fatalf("expected view action present %v, actual %v", expectedViewPresent, actualViewIndex)
	}
	if (actualCloseIndex >= 0) != expectedClosePresent {
		t.Fatalf("expected close action present %v, actual %v", expectedClosePresent, actualCloseIndex)
	}
}

func TestCurrentActionsPopupActions_GivenRawTabActive_WhenBuildingActions_ThenCloseRawFileIsShown(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	actions := subject.currentActionsPopupActions()

	actual := indexOfActionsPopupAction(actions, closeRawFileTabActionTitle)

	expected := true
	if (actual >= 0) != expected {
		t.Fatalf("expected the close action in the popup, actual titles %v", then_actionTitles(actions))
	}
}

func TestActionsPopupKeyword_GivenRawFileTabActive_WhenMatchingContentQuery_ThenOnlyTheViewActionMatches(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	actual := len(matchingActionsPopupIndexes(subject.currentActionsPopupActions(), "content"))
	expected := 1
	if actual != expected {
		t.Fatalf("expected %d matching actions, actual %d", expected, actual)
	}
}

func TestApplyActionsPopupRequestedMessage_GivenViewRawFileRequested_WhenDispatched_ThenItOpensTheRawTab(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1

	subject.applyActionsPopupRequestedMessage(MsgViewRawFileRequested{})

	_, actual := subject.detailState.rawFileTabs.tabFor("internal/tui/new name.go")
	expected := true
	if actual != expected {
		t.Fatalf("expected the raw tab, actual %v", actual)
	}
}

func TestRouteURLClipboardBrowserAndLinkFollowUps_GivenViewRawFileRequested_WhenRouted_ThenItIsHandled(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1

	result := subject.routeURLClipboardBrowserAndLinkFollowUps(MsgViewRawFileRequested{})

	expected := true
	if result.handled != expected {
		t.Fatalf("expected the message to be handled, actual %v", result.handled)
	}
}

func TestRouteURLClipboardBrowserAndLinkFollowUps_GivenCloseRawFileTabRequested_WhenRouted_ThenItClosesTheRawTab(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	result := subject.routeURLClipboardBrowserAndLinkFollowUps(MsgCloseRawFileTabRequested{})

	expectedHandled := true
	if result.handled != expectedHandled {
		t.Fatalf("expected the message to be handled, actual %v", result.handled)
	}
	expectedTabCount := 0
	if actual := len(subject.detailState.rawFileTabs.tabs); actual != expectedTabCount {
		t.Fatalf("expected %d raw tabs, actual %d", expectedTabCount, actual)
	}
}

func indexOfActionsPopupAction(actions []actionsPopupAction, title string) int {
	for index := range actions {
		if actions[index].title == title {
			return index
		}
	}
	return -1
}

func then_actionTitles(actions []actionsPopupAction) []string {
	titles := make([]string, 0, len(actions))
	for _, action := range actions {
		titles = append(titles, action.title)
	}
	return titles
}
