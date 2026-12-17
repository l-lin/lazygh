package tui

import "testing"

func TestFooterPresenter_GivenReviewDescription_WhenResolvingHints_ThenSkipsUnusedTargets(t *testing.T) {
	subject, gui := given_reviewDescriptionBenchmarkProgram(t)
	defer gui.Close()

	actual := testing.AllocsPerRun(5, func() {
		subject.withRefreshReadCache(func() {
			_ = subject.footerPresenter().statusLineKeyHintsText()
		})
	})
	const expected = 400
	if actual > expected {
		t.Fatalf("expected at most %d allocations, actual %v", expected, actual)
	}
}

func TestScreenComposition_GivenNarrowLayoutWithSearch_WhenPlanningFooters_ThenOnlyVisibleFootersHaveRenderers(t *testing.T) {
	model := given_model()
	model.StartSearch()
	model.UpdateSearchDraft("2")
	model.SubmitSearch()
	subject := NewProgramWithModel(model)
	for _, width := range []int{32, 120} {
		composition := subject.screenCompositionForSize(width, 30)
		for _, frame := range composition.Layout.FooterFrames {
			_, actual := composition.Renderers[frame.ViewName]
			expected := frame.Visible
			if actual != expected {
				t.Errorf("width %d, %s: expected renderer %v, actual %v", width, frame.ViewName, expected, actual)
			}
		}
	}
}

func TestFooterPresenter_GivenNoAppliedSearch_WhenCollectingSummaries_ThenAllocatesNothing(t *testing.T) {
	subject := NewProgramWithModel(given_model())
	screen := subject.screenState()
	actual := testing.AllocsPerRun(5, func() { _ = subject.paneSearchSummaries(screen) })
	if actual != 0 {
		t.Fatalf("expected no allocations, actual %v", actual)
	}
}

func TestFooterPresenter_GivenActiveSearchOnTheSamePane_WhenResolvingPaneFooterState_ThenItHidesTheAppliedSearchSummary(t *testing.T) {
	model := given_model()
	model.StartSearchForTarget(FocusUserView, MyPullRequestsTab)
	model.UpdateSearchDraft("dummy")

	subject := footerPresenter{
		model: model,
		paneSearchSummaries: map[Focus]string{
			FocusUserView: "/dummy (2 matches)",
		},
	}

	actual := subject.paneFooterStateFor(FocusUserView)
	if actual.Visible() {
		t.Fatalf("expected the footer summary to stay hidden while search is active, actual %q", actual.Text())
	}
}

func TestFooterPresenter_GivenFocusedPullRequestsPaneAndResolvedBindings_WhenResolvingStatusLineKeyHints_ThenItUsesTheSnapshotResolver(t *testing.T) {
	model := given_pullRequestCommentModel()
	model.FocusPullRequestsView()

	subject := footerPresenter{
		model:       model,
		screenState: model.ScreenState(),
		keyResolver: newKeybindingLabelResolver(given_footerResolvedActions()),
	}

	actual := subject.statusLineKeyHintsText()
	expected := "!: help, s/Ctrl+S: search, p: action"
	if actual != expected {
		t.Fatalf("expected status line key hints %q, actual %q", expected, actual)
	}
}

func given_footerResolvedActions() []resolvedKeybindingAction {
	return []resolvedKeybindingAction{
		given_footerResolvedAction(keybindingActionID{scope: keymapScopeMain, action: "toggle_help"}, "!"),
		given_footerResolvedAction(keybindingActionID{scope: keymapScopeMain, action: "open_search"}, "s", "ctrl+s"),
		given_footerResolvedAction(keybindingActionID{scope: keymapScopePullRequests, action: "open_actions_popup"}, "p"),
	}
}

func given_footerResolvedAction(actionID keybindingActionID, labels ...string) resolvedKeybindingAction {
	bindings := make([]configuredKeySequence, 0, len(labels))
	for _, label := range labels {
		bindings = append(bindings, configuredKeySequence{label: label})
	}

	return resolvedKeybindingAction{
		action:     keybindingAction{id: actionID},
		bindings:   bindings,
		overridden: true,
	}
}
