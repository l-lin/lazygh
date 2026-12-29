package tui

import (
	"testing"
)

func given_openedRawFileTabsState(key string) rawFileTabsState {
	return rawFileTabsState{}.withOpened(key, "src/a.go")
}

func TestRawFileTabsState_GivenNoTabs_WhenOpened_ThenItAddsOneTabScopedToTheKey(t *testing.T) {
	actual := given_openedRawFileTabsState("repo#1")

	expected := rawFileTabsState{pullRequestKey: "repo#1", tabs: []rawFileTab{
		{pullRequestKey: "repo#1", filePath: "src/a.go", status: rawFileTabLoading},
	}}
	if !equalRawFileTabsState(actual, expected) {
		t.Fatalf("expected %+v, actual %+v", expected, actual)
	}
}

func TestRawFileTabsState_GivenOpenTab_WhenOpenedAgain_ThenItKeepsOneTab(t *testing.T) {
	subject := given_openedRawFileTabsState("repo#1")

	actual := subject.withOpened("repo#1", "src/a.go")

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

func TestRawFileTabsState_GivenLoadingTab_WhenStatusUpdated_ThenItStoresContent(t *testing.T) {
	subject := given_openedRawFileTabsState("repo#1")

	actual := subject.withStatus("repo#1", "src/a.go", rawFileTabReady, "content", "")

	tab, ok := actual.tabFor("src/a.go")
	if !ok {
		t.Fatalf("expected tab present, actual missing")
	}
	expected := rawFileTab{pullRequestKey: "repo#1", filePath: "src/a.go", status: rawFileTabReady, content: "content"}
	if tab != expected {
		t.Fatalf("expected %+v, actual %+v", expected, tab)
	}
}

func TestRawFileTabsState_GivenClosedTab_WhenClosed_ThenItRemovesTheTab(t *testing.T) {
	subject := given_openedRawFileTabsState("repo#1").withOpened("repo#1", "src/b.go")

	actual := subject.closed("src/a.go")

	if _, ok := actual.tabFor("src/a.go"); ok {
		t.Fatalf("expected tab removed, actual present")
	}
	if _, ok := actual.tabFor("src/b.go"); !ok {
		t.Fatalf("expected tab kept, actual removed")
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
	if _, ok := actual.rawFileTabs.tabFor("src/a.go"); !ok {
		t.Fatalf("expected tab recorded, actual missing")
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
