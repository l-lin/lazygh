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
