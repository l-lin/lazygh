package tui

import (
	"errors"
	"testing"
)

func given_openedRawFileTabsState(key string) rawFileTabsState {
	return rawFileTabsState{}.withOpened(key, "src/a.go", 1)
}

func TestRawFileTabsState_GivenNoTabs_WhenOpened_ThenItAddsOneTabScopedToTheKey(t *testing.T) {
	actual := given_openedRawFileTabsState("repo#1")

	expected := rawFileTabsState{pullRequestKey: "repo#1", tabs: []rawFileTab{
		{pullRequestKey: "repo#1", filePath: "src/a.go", loadID: 1, status: rawFileTabLoading},
	}}
	if !equalRawFileTabsState(actual, expected) {
		t.Fatalf("expected %+v, actual %+v", expected, actual)
	}
}

func TestRawFileTabsState_GivenOpenTab_WhenOpenedAgain_ThenItKeepsOneTab(t *testing.T) {
	subject := given_openedRawFileTabsState("repo#1")

	actual := subject.withOpened("repo#1", "src/a.go", 1)

	expected := subject
	if !equalRawFileTabsState(actual, expected) {
		t.Fatalf("expected unchanged %+v, actual %+v", expected, actual)
	}
}

func TestRawFileTabsState_GivenTabsFromAnotherKey_WhenVisibilityChecked_ThenItIsHidden(t *testing.T) {
	subject := given_openedRawFileTabsState("repo#1")

	actual := subject.visibleForPullRequestKey("repo#2")

	expected := false
	if actual != expected {
		t.Fatalf("expected %v, actual %v", expected, actual)
	}
}

func TestRawFileTabsState_GivenTabsWithSpareCapacity_WhenOpenedTwice_ThenPriorStateStaysUnchanged(t *testing.T) {
	// GIVEN a state with spare capacity, so a plain append would write into
	// the backing array shared with the prior value.
	subject := rawFileTabsState{pullRequestKey: "repo#1", tabs: make([]rawFileTab, 0, 4)}
	subject = subject.withOpened("repo#1", "src/a.go", 1)
	prior := subject

	// WHEN
	subject = subject.withOpened("repo#1", "src/b.go", 2)
	settled, ok := subject.withLoaded(MsgRawFileLoaded{PullRequestKey: "repo#1", FilePath: "src/b.go", LoadID: 2, Content: "done"})

	// THEN
	expected := true
	if !ok {
		t.Fatalf("expected acceptance %v, actual %v", expected, ok)
	}
	_ = settled
	if len(prior.tabs) != 1 || prior.tabs[0].filePath != "src/a.go" {
		t.Fatalf("expected the prior state to keep one tab, actual %+v", prior.tabs)
	}
	if prior.tabs[0].status != rawFileTabLoading || prior.tabs[0].content != "" {
		t.Fatalf("expected the prior tab to stay loading, actual %+v", prior.tabs[0])
	}
	expectedTabs := 2
	if len(settled.tabs) != expectedTabs {
		t.Fatalf("expected %d tabs, actual %d", expectedTabs, len(settled.tabs))
	}
}

func TestRawFileTabsState_GivenEmptyPath_WhenOpened_ThenNoTabIsAdded(t *testing.T) {
	// GIVEN
	subject := given_openedRawFileTabsState("repo#1")

	// WHEN
	actual := subject.withOpened("repo#1", "   ", 2)

	// THEN
	if !equalRawFileTabsState(actual, subject) {
		t.Fatalf("expected unchanged %+v, actual %+v", subject, actual)
	}
}

func TestRawFileTabsState_GivenLoadingTab_WhenLoadedWithTheIssuedID_ThenItStoresContent(t *testing.T) {
	subject := given_openedRawFileTabsState("repo#1")

	actual, ok := subject.withLoaded(MsgRawFileLoaded{PullRequestKey: "repo#1", FilePath: "src/a.go", LoadID: 1, Content: "content"})

	expected := true
	if ok != expected {
		t.Fatalf("expected acceptance %v, actual %v", expected, ok)
	}
	tab, ok := actual.tabFor("src/a.go")
	if !ok {
		t.Fatalf("expected tab present, actual missing")
	}
	expectedTab := rawFileTab{pullRequestKey: "repo#1", filePath: "src/a.go", loadID: 1, status: rawFileTabReady, content: "content"}
	if tab != expectedTab {
		t.Fatalf("expected %+v, actual %+v", expectedTab, tab)
	}
}

func TestRawFileTabsState_GivenLoadingTab_WhenLoadedWithErr_ThenItStoresTheFailure(t *testing.T) {
	subject := given_openedRawFileTabsState("repo#1")

	actual, ok := subject.withLoaded(MsgRawFileLoaded{PullRequestKey: "repo#1", FilePath: "src/a.go", LoadID: 1, Err: errors.New("boom")})

	expected := true
	if ok != expected {
		t.Fatalf("expected acceptance %v, actual %v", expected, ok)
	}
	tab, _ := actual.tabFor("src/a.go")
	if tab.status != rawFileTabFailed || tab.errorMessage != "boom" || tab.content != "" {
		t.Fatalf("expected a failed tab, actual %+v", tab)
	}
}

func TestRawFileTabsState_GivenZeroLoadID_WhenLoaded_ThenItIsRejected(t *testing.T) {
	// GIVEN
	subject := given_openedRawFileTabsState("repo#1")

	// WHEN
	actual, ok := subject.withLoaded(MsgRawFileLoaded{PullRequestKey: "repo#1", FilePath: "src/a.go", Content: "stale"})

	// THEN
	expected := false
	if ok != expected {
		t.Fatalf("expected rejection %v, actual %v", expected, ok)
	}
	if !equalRawFileTabsState(actual, subject) {
		t.Fatalf("expected unchanged %+v, actual %+v", subject, actual)
	}
}

func TestRawFileTabsState_GivenSettledTab_WhenLoadedAgain_ThenItIsRejected(t *testing.T) {
	// GIVEN
	subject, _ := given_openedRawFileTabsState("repo#1").withLoaded(MsgRawFileLoaded{PullRequestKey: "repo#1", FilePath: "src/a.go", LoadID: 1, Content: "first"})

	// WHEN a duplicate completion for the same request arrives
	actual, ok := subject.withLoaded(MsgRawFileLoaded{PullRequestKey: "repo#1", FilePath: "src/a.go", LoadID: 1, Content: "duplicate"})

	// THEN
	expected := false
	if ok != expected {
		t.Fatalf("expected rejection %v, actual %v", expected, ok)
	}
	tab, _ := actual.tabFor("src/a.go")
	if tab.content != "first" {
		t.Fatalf("expected the first content kept, actual %q", tab.content)
	}
}

func TestRawFileTabsState_GivenReopenedTab_WhenTheOldLoadArrives_ThenItIsRejected(t *testing.T) {
	// GIVEN a tab closed and reopened: the reopen consumes a new load ID.
	subject := detailStateModel{}.withRawFileTabOpened("repo#1", "src/a.go")
	subject = subject.withRawFileTabClosed("repo#1", "src/a.go")
	subject = subject.withRawFileTabOpened("repo#1", "src/a.go")
	oldLoadID := rawFileLoadID(1)

	// WHEN the completion of the first request arrives late
	_, ok := subject.rawFileTabs.withLoaded(MsgRawFileLoaded{PullRequestKey: "repo#1", FilePath: "src/a.go", LoadID: oldLoadID, Content: "old"})

	// THEN
	expected := false
	if ok != expected {
		t.Fatalf("expected rejection %v, actual %v", expected, ok)
	}
}

func TestRawFileTabsState_GivenClosedTab_WhenClosed_ThenItRemovesTheTab(t *testing.T) {
	subject := given_openedRawFileTabsState("repo#1").withOpened("repo#1", "src/b.go", 2)

	actual := subject.closed("repo#1", "src/a.go")

	if _, ok := actual.tabFor("src/a.go"); ok {
		t.Fatalf("expected tab removed, actual present")
	}
	if _, ok := actual.tabFor("src/b.go"); !ok {
		t.Fatalf("expected tab kept, actual removed")
	}
}

func TestRawFileTabsState_GivenTabsOfAnotherKey_WhenClosed_ThenTheTabsStay(t *testing.T) {
	// GIVEN
	subject := given_openedRawFileTabsState("repo#1")

	// WHEN a close targets another pull request key
	actual := subject.closed("repo#2", "src/a.go")

	// THEN
	if !equalRawFileTabsState(actual, subject) {
		t.Fatalf("expected unchanged %+v, actual %+v", subject, actual)
	}
}

func TestRawFileTabsState_GivenTabs_WhenCleared_ThenAllTabsAreRemoved(t *testing.T) {
	subject := given_openedRawFileTabsState("repo#1")

	actual := subject.cleared()

	expected := rawFileTabsState{}
	if !equalRawFileTabsState(actual, expected) {
		t.Fatalf("expected %+v, actual %+v", expected, actual)
	}
}

func TestRawFileTab_GivenNestedPath_WhenLabeled_ThenItUsesTheBasename(t *testing.T) {
	subject := rawFileTab{filePath: "src/nested/widget.go"}

	actual := rawFileTabLabel(subject.filePath)

	expected := iconRawFileTab + " widget.go"
	if actual != expected {
		t.Fatalf("expected %q, actual %q", expected, actual)
	}
}

func TestDetailStateModel_GivenRawTabActive_WhenRawTabOpened_ThenItBecomesActiveTab(t *testing.T) {
	subject := detailStateModel{}

	actual := subject.withRawFileTabOpened("repo#1", "src/a.go")

	if !actual.activeTab.isRawFile() || actual.activeTab.rawFilePath != "src/a.go" {
		t.Fatalf("expected active raw tab src/a.go, actual %+v", actual.activeTab)
	}
	tab, ok := actual.rawFileTabs.tabFor("src/a.go")
	if !ok {
		t.Fatalf("expected tab recorded, actual missing")
	}
	if tab.loadID != 1 {
		t.Fatalf("expected the first load ID 1, actual %d", tab.loadID)
	}
}

func TestDetailStateModel_GivenTabsOpened_WhenOpenedAgain_ThenRefocusDoesNotConsumeAnID(t *testing.T) {
	// GIVEN
	subject := detailStateModel{}.withRawFileTabOpened("repo#1", "src/a.go")
	subject = subject.withRawFileTabOpened("repo#1", "src/b.go")

	// WHEN the first tab is refocused
	actual := subject.withRawFileTabOpened("repo#1", "src/a.go")

	// THEN
	tab, _ := actual.rawFileTabs.tabFor("src/a.go")
	if tab.loadID != 1 {
		t.Fatalf("expected the refocused tab to keep ID 1, actual %d", tab.loadID)
	}
	if actual.lastRawFileLoadID != 2 {
		t.Fatalf("expected the counter to stay at 2, actual %d", actual.lastRawFileLoadID)
	}
	if !actual.activeTab.isRawFile() || actual.activeTab.rawFilePath != "src/a.go" {
		t.Fatalf("expected the refocused tab active, actual %+v", actual.activeTab)
	}
}

func TestDetailStateModel_GivenEmptyPath_WhenRawTabOpened_ThenFocusAndTabsStay(t *testing.T) {
	// GIVEN
	subject := detailStateModel{activeTab: fixedDetailTab(DescriptionDetailTab)}

	// WHEN
	actual := subject.withRawFileTabOpened("repo#1", "   ")

	// THEN
	if actual.activeTab != subject.activeTab || actual.lastRawFileLoadID != subject.lastRawFileLoadID ||
		!equalRawFileTabsState(actual.rawFileTabs, subject.rawFileTabs) {
		t.Fatalf("expected unchanged state %+v, actual %+v", subject, actual)
	}
}

func TestDetailStateModel_GivenTabsClosed_WhenRawTabReopened_ThenItConsumesTheNextID(t *testing.T) {
	// GIVEN
	subject := detailStateModel{}.withRawFileTabOpened("repo#1", "src/a.go")
	subject = subject.withRawFileTabClosed("repo#1", "src/a.go")

	// WHEN the same path reopens
	actual := subject.withRawFileTabOpened("repo#1", "src/a.go")

	// THEN a closed and reopened tab is a new request with a new ID.
	tab, _ := actual.rawFileTabs.tabFor("src/a.go")
	if tab.loadID != 2 {
		t.Fatalf("expected load ID 2, actual %d", tab.loadID)
	}
}

func TestDetailStateModel_GivenRawTabActive_WhenRawTabClosed_ThenFocusMovesToTheFirstTab(t *testing.T) {
	subject := detailStateModel{}.withRawFileTabOpened("repo#1", "src/a.go")

	actual := subject.withRawFileTabClosed("repo#1", "src/a.go")

	expected := fixedDetailTab(DescriptionDetailTab)
	if !actual.activeTab.isFixed(DescriptionDetailTab) || actual.activeTab != expected {
		t.Fatalf("expected active %v, actual %+v", expected, actual.activeTab)
	}
	if _, ok := actual.rawFileTabs.tabFor("src/a.go"); ok {
		t.Fatalf("expected tab removed, actual present")
	}
}

func TestDetailStateModel_GivenOtherTabActive_WhenRawTabClosed_ThenActiveTabStays(t *testing.T) {
	subject := detailStateModel{activeTab: fixedDetailTab(ChangesDetailTab)}.withRawFileTabOpened("repo#1", "src/a.go")
	subject.activeTab = fixedDetailTab(ChangesDetailTab)

	actual := subject.withRawFileTabClosed("repo#1", "src/a.go")

	if !actual.activeTab.isFixed(ChangesDetailTab) {
		t.Fatalf("expected active Changes tab, actual %+v", actual.activeTab)
	}
}

func TestDetailStateModel_GivenRawTabs_WhenCleared_ThenTheyAreRemoved(t *testing.T) {
	subject := detailStateModel{activeTab: rawFileDetailTab("src/a.go")}.withRawFileTabOpened("repo#1", "src/a.go")

	actual := subject.withRawFileTabsCleared()

	if len(actual.rawFileTabs.tabs) != 0 {
		t.Fatalf("expected no tabs, actual %d", len(actual.rawFileTabs.tabs))
	}
	if !actual.activeTab.isFixed(DescriptionDetailTab) {
		t.Fatalf("expected fallback to Description tab, actual %+v", actual.activeTab)
	}
}

func equalRawFileTabsState(left, right rawFileTabsState) bool {
	if left.pullRequestKey != right.pullRequestKey || len(left.tabs) != len(right.tabs) {
		return false
	}
	for index := range left.tabs {
		if left.tabs[index] != right.tabs[index] {
			return false
		}
	}
	return true
}
