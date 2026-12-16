package tui

import (
	githubdomain "github.com/l-lin/lazygh/internal/github"
	"testing"
)

func TestDispatch_GivenLoadingPRs_WhenStatusChanges_ThenLayoutWaitsForGUIFlush(t *testing.T) {
	subject := NewProgramWithModel(given_model())
	subject.myPullRequestsLoading = true
	gui := given_headlessGui(t)
	defer gui.Close()
	before := subject.loadingSpinnerFrame()

	for _, msg := range []Msg{MsgLoadingSpinnerTick{}, MsgCommandActivity{}, MsgGHCommandStarted{Command: "gh pr list"}} {
		then_noError(t, subject.dispatch(gui, msg))
		if _, actual := gui.View(viewPullRequestsName); !isUnknownViewError(actual) {
			t.Fatalf("%T created the PR view before flush", msg)
		}
	}
	if actual := subject.loadingSpinnerFrame(); actual == before {
		t.Fatal("expected the spinner to advance before flush")
	}
	then_noError(t, subject.layout(gui))
	then_viewExists(t, gui, viewPullRequestsName)
}

func BenchmarkDispatch_GivenPRRefresh_WhenNavigating_ThenDrawFrame(b *testing.B) {
	repo := githubdomain.RepositoryRef{NameWithOwner: "acme/widgets"}
	for name, events := range map[string][]Msg{
		"single": {MsgLoadingSpinnerTick{}, MsgMoveSideSelection{Delta: 1}},
		"repeat": {MsgCommandActivity{}, MsgMoveSideSelection{Delta: 1}, MsgLoadingSpinnerTick{}, MsgMoveSideSelection{Delta: -1}},
		"result": {MsgCommandActivity{}, MsgPullRequestsLoaded{Tab: MyPullRequestsTab, PullRequests: []githubdomain.PullRequest{{Repository: repo, Number: 1, Title: "First"}, {Repository: repo, Number: 2, Title: "Second"}}}, MsgMoveSideSelection{Delta: 1}},
	} {
		b.Run(name, func(b *testing.B) {
			subject := NewProgramWithModel(given_model())
			subject.model.FocusPullRequestsView()
			gui := given_benchmarkHeadlessGuiWithSize(b, 120, 40)
			defer gui.Close()
			for b.Loop() {
				subject.myPullRequestsLoading = true
				subject.model.SelectPullRequestIndex(MyPullRequestsTab, 0)
				for _, msg := range events {
					if err := subject.dispatch(gui, msg); err != nil {
						b.Fatal(err)
					}
				}
				if err := subject.layout(gui); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
