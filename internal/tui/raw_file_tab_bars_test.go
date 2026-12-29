package tui

import (
	"testing"
)

func TestVisibleDetailTabs_GivenRawTabsOpenForCurrentPR_WhenBuildingBrowserTabs_ThenRawTabsAreAppended(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	actual := subject.visibleDetailTabs()

	expected := []detailTabID{
		fixedDetailTab(DescriptionDetailTab),
		fixedDetailTab(CommentsDetailTab),
		fixedDetailTab(CommitsDetailTab),
		fixedDetailTab(ChangesDetailTab),
		rawFileDetailTab("internal/tui/render.go"),
	}
	if !then_detailTabIDsEqual(actual, expected) {
		t.Fatalf("expected tabs %v, actual %v", expected, actual)
	}
}

func TestVisibleDetailTabs_GivenRawTabsForAnotherPR_WhenBuildingBrowserTabs_ThenRawTabsAreHidden(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	subject.detailState.rawFileTabs = rawFileTabsState{
		pullRequestKey: "other/widgets#7",
		tabs:           []rawFileTab{{pullRequestKey: "other/widgets#7", filePath: "main.go", status: rawFileTabReady}},
	}

	actual := subject.visibleDetailTabs()

	for _, tab := range actual {
		if tab.isRawFile() {
			t.Fatalf("expected no raw tabs, actual contains %v", tab)
		}
	}
}

func TestReviewVisibleDetailTabs_GivenNoRawTabs_WhenBuildingReviewTabs_ThenOnlyChangesTabIsShown(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)

	actual := subject.reviewVisibleDetailTabs()

	expected := []detailTabID{fixedDetailTab(ChangesDetailTab)}
	if !then_detailTabIDsEqual(actual, expected) {
		t.Fatalf("expected tabs %v, actual %v", expected, actual)
	}
}

func TestReviewVisibleDetailTabs_GivenRawTabsOpen_WhenBuildingReviewTabs_ThenRawTabsAreAppended(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	actual := subject.reviewVisibleDetailTabs()

	expected := []detailTabID{
		fixedDetailTab(ChangesDetailTab),
		rawFileDetailTab("internal/tui/new name.go"),
	}
	if !then_detailTabIDsEqual(actual, expected) {
		t.Fatalf("expected tabs %v, actual %v", expected, actual)
	}
}

func TestActiveDetailTabIndex_GivenReviewRawTabActive_WhenComputingIndex_ThenItIndexesTheReviewTabList(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	actual := subject.activeDetailTabIndex()

	expected := 1
	if actual != expected {
		t.Fatalf("expected tab index %d, actual %d", expected, actual)
	}
}

func TestDetailTabLabels_GivenReviewRawTabActive_WhenBuildingLabels_ThenChangesLabelComesFirst(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	actual := subject.detailTabLabels()

	expected := []string{detailChangesIcon + " Changes", iconRawFileTab + " new name.go"}
	if len(actual) != len(expected) {
		t.Fatalf("expected labels %v, actual %v", expected, actual)
	}
	for index := range expected {
		if actual[index] != expected[index] {
			t.Fatalf("expected labels %v, actual %v", expected, actual)
		}
	}
}

func TestApplyAdvanceDetailTab_GivenReviewMode_WhenAdvancingForward_ThenItMovesToTheNextReviewTab(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	firstTab := subject.reviewVisibleDetailTabs()[0]

	subject.applyAdvanceDetailTab(MsgAdvanceDetailTab{Delta: 1})

	expected := firstTab
	if subject.detailState.activeTab != expected {
		t.Fatalf("expected active tab %v, actual %+v", expected, subject.detailState.activeTab)
	}
}

func TestApplyAdvanceDetailTab_GivenReviewModeWithOneTab_WhenAdvancing_ThenTheChangesTabStaysActive(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)

	subject.applyAdvanceDetailTab(MsgAdvanceDetailTab{Delta: 1})

	expected := fixedDetailTab(ChangesDetailTab)
	if subject.detailState.activeTab != expected {
		t.Fatalf("expected active tab %v, actual %+v", expected, subject.detailState.activeTab)
	}
}

func TestDetailTabNavigationAllowed_GivenReviewMode_WhenCheckingNavigation_ThenItIsAllowed(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)

	actual := subject.detailTabNavigationAllowed()

	expected := true
	if actual != expected {
		t.Fatalf("expected navigation allowed %v, actual %v", expected, actual)
	}
}

func TestConfigureDetailView_GivenReviewMode_WhenConfiguring_ThenTheTabBarIsShown(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	gui := given_headlessGui(t)
	defer gui.Close()
	view, actualErr := gui.SetView(viewDetailName, 0, 0, 40, 6, 0)
	if actualErr != nil && !isUnknownViewError(actualErr) {
		t.Fatalf("expected no error, actual %v", actualErr)
	}

	subject.configureDetailView(view)

	expectedLabels := []string{detailChangesIcon + " Changes", "new name.go"}
	if len(view.Tabs) != len(expectedLabels) {
		t.Fatalf("expected tabs %v, actual %v", expectedLabels, view.Tabs)
	}
	if view.TitlePrefix != "[0]" {
		t.Fatalf("expected title prefix [0], actual %q", view.TitlePrefix)
	}
	if view.TabIndex != 1 {
		t.Fatalf("expected tab index 1, actual %d", view.TabIndex)
	}
}

func then_detailTabIDsEqual(actual []detailTabID, expected []detailTabID) bool {
	if len(actual) != len(expected) {
		return false
	}
	for index := range expected {
		if actual[index] != expected[index] {
			return false
		}
	}
	return true
}
