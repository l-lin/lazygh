package tui

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jesseduffield/gocui"

	githubdomain "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/githubcli"
)

func TestOpenPullRequestByURL_GivenAValidGitHubPRURLBeforeLayout_WhenRendering_ThenItStartsDirectlyInBrowserModeOnFullscreenDescription(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	subject := given_pullRequestByURLProgram(given_model(), loader)

	actualErr := subject.OpenPullRequestByURL("https://github.com/acme/rocket/pull/77")
	then_noError(t, actualErr)

	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)
	actualErr = subject.layout(gui)
	then_noError(t, actualErr)

	if subject.navigationState.reviewSession.active {
		t.Fatal("expected browser mode to stay active")
	}
	if !reflect.DeepEqual(loader.startReviewCalls, []string(nil)) {
		t.Fatalf("expected no pending review start calls, actual %v", loader.startReviewCalls)
	}
	if subject.model.Focus() != FocusDetailView {
		t.Fatalf("expected focus %v, actual %v", FocusDetailView, subject.model.Focus())
	}
	if subject.model.PaneLayoutSize() != PaneLayoutFullscreen {
		t.Fatalf("expected layout size %v, actual %v", PaneLayoutFullscreen, subject.model.PaneLayoutSize())
	}
	if subject.model.FullscreenPane() != FocusDetailView {
		t.Fatalf("expected fullscreen pane %v, actual %v", FocusDetailView, subject.model.FullscreenPane())
	}
	if !subject.detailState.activeTab.isFixed(DescriptionDetailTab) {
		t.Fatalf("expected active detail tab %v, actual %v", DescriptionDetailTab, subject.detailState.activeTab)
	}

	selectedSummary, ok := subject.model.SelectedPullRequestSummary()
	if !ok {
		t.Fatal("expected a selected pull request summary")
	}
	if selectedSummary.Repository.NameWithOwner != "acme/rocket" {
		t.Fatalf("expected repository %q, actual %q", "acme/rocket", selectedSummary.Repository.NameWithOwner)
	}
	if selectedSummary.Number != 77 {
		t.Fatalf("expected pull request number %d, actual %d", 77, selectedSummary.Number)
	}
	if selectedSummary.URL != "https://github.com/acme/rocket/pull/77" {
		t.Fatalf("expected pull request url %q, actual %q", "https://github.com/acme/rocket/pull/77", selectedSummary.URL)
	}

	then_currentViewNameIs(t, gui, viewDetailName)
	then_viewDoesNotExist(t, gui, viewUserName)
	then_viewDoesNotExist(t, gui, viewPullRequestsName)

	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	then_tabsAre(t, detailView, []string{DescriptionDetailTab.Label(), CommentsDetailTab.Label() + " (0)", CommitsDetailTab.Label() + " (0)", ChangesDetailTab.Label()}, 0)
	if !strings.Contains(detailView.Buffer(), "Body 77") {
		t.Fatalf("expected detail buffer to contain %q, actual %q", "Body 77", detailView.Buffer())
	}
}

func TestOpenPullRequestByURL_GivenAValidGitHubPRURLAfterLayout_WhenOpening_ThenItShowsThatPullRequestInBrowserMode(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	subject := given_pullRequestByURLProgram(given_model(), loader)
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)

	actualErr = subject.OpenPullRequestByURL("https://github.com/acme/rocket/pull/77")
	then_noError(t, actualErr)
	actualErr = subject.afterStateChange(gui)
	then_noError(t, actualErr)

	if subject.navigationState.reviewSession.active {
		t.Fatal("expected browser mode to stay active")
	}
	if subject.model.Focus() != FocusDetailView {
		t.Fatalf("expected focus %v, actual %v", FocusDetailView, subject.model.Focus())
	}
	if subject.model.PaneLayoutSize() != PaneLayoutFullscreen {
		t.Fatalf("expected layout size %v, actual %v", PaneLayoutFullscreen, subject.model.PaneLayoutSize())
	}
	if !subject.detailState.activeTab.isFixed(DescriptionDetailTab) {
		t.Fatalf("expected active detail tab %v, actual %v", DescriptionDetailTab, subject.detailState.activeTab)
	}

	selectedSummary, ok := subject.model.SelectedPullRequestSummary()
	if !ok {
		t.Fatal("expected a selected pull request summary")
	}
	if selectedSummary.Repository.NameWithOwner != "acme/rocket" {
		t.Fatalf("expected repository %q, actual %q", "acme/rocket", selectedSummary.Repository.NameWithOwner)
	}
	if selectedSummary.Number != 77 {
		t.Fatalf("expected pull request number %d, actual %d", 77, selectedSummary.Number)
	}

	then_currentViewNameIs(t, gui, viewDetailName)
	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	if !strings.Contains(detailView.Buffer(), "Body 77") {
		t.Fatalf("expected detail buffer to contain %q, actual %q", "Body 77", detailView.Buffer())
	}
}

func TestKeybindingSpecs_GivenProgram_WhenListingOpenPullRequestByURLBindings_ThenCtrlVIsAvailableInThePullRequestBrowserViews(t *testing.T) {
	subject := NewProgramWithModel(given_model())

	actual := subject.keybindingSpecs()

	then_bindingExists(t, actual, keybindingSpec{viewName: viewPullRequestsName, key: gocui.KeyCtrlV, handler: subject.openPullRequestByClipboardShortcut})
	then_bindingExists(t, actual, keybindingSpec{viewName: viewDetailName, key: gocui.KeyCtrlV, handler: subject.openPullRequestByClipboardShortcut})
	then_bindingDoesNotExist(t, actual, viewUserName, gocui.KeyCtrlV)
	then_bindingDoesNotExist(t, actual, viewNotificationsName, gocui.KeyCtrlV)
}

func TestKeybindingSpecs_GivenThePastedPullRequestTab_WhenListingBindings_ThenDIsOnlyAvailableOnThatTab(t *testing.T) {
	subject := NewProgramWithModel(given_model())
	subject.model.FocusPullRequestsView()
	subject.updatePastedPullRequestTabState(func(state pastedPullRequestTabState) pastedPullRequestTabState {
		return state.withPullRequestAdded(githubdomain.PullRequest{Title: "Widgets PR", Number: 13, Repository: githubdomain.Repository{NameWithOwner: "acme/widgets"}, URL: "https://github.com/acme/widgets/pull/13"})
	})
	pastedTab, ok := subject.syncPastedPullRequestTab()
	if !ok {
		t.Fatal("expected the pasted pull request tab to exist")
	}
	subject.model.SetActivePullRequestTab(pastedTab)

	actual := subject.keybindingSpecs()

	then_bindingExists(t, actual, keybindingSpec{viewName: viewPullRequestsName, key: 'd', handler: subject.removePastedPullRequestShortcut})

	subject.model.SetActivePullRequestTab(MyPullRequestsTab)
	actual = subject.keybindingSpecs()
	then_bindingDoesNotExist(t, actual, viewPullRequestsName, 'd')
}

func TestActionsPopup_GivenThePastedPullRequestTab_WhenOpening_ThenTheRemoveActionIsOnlyShownThere(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	model := given_model()
	model.FocusPullRequestsView()
	subject := given_pullRequestByURLProgram(model, loader)
	subject.updatePastedPullRequestTabState(func(state pastedPullRequestTabState) pastedPullRequestTabState {
		state = state.withPullRequestAdded(githubdomain.PullRequest{Title: "Widgets PR", Number: 13, Repository: githubdomain.Repository{NameWithOwner: "acme/widgets"}, URL: "https://github.com/acme/widgets/pull/13"})
		return state.withPullRequestAdded(githubdomain.PullRequest{Title: "Rocket PR", Number: 77, Repository: githubdomain.Repository{NameWithOwner: "acme/rocket"}, URL: "https://github.com/acme/rocket/pull/77"})
	})
	pastedTab, ok := subject.syncPastedPullRequestTab()
	if !ok {
		t.Fatal("expected the pasted pull request tab to exist")
	}
	subject.model.SetActivePullRequestTab(pastedTab)
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = subject.openActionsPopup(gui, nil)
	then_noError(t, actualErr)
	if !given_hasActionTitle(subject.currentActionsPopupActions(), removePastedPullRequestActionTitle) {
		t.Fatalf("expected actions popup actions %v to contain %q", given_actionTitles(subject.currentActionsPopupActions()), removePastedPullRequestActionTitle)
	}

	subject.closeActionsPopupState()
	subject.model.SetActivePullRequestTab(MyPullRequestsTab)
	actualErr = subject.afterStateChange(gui)
	then_noError(t, actualErr)
	actualErr = subject.openActionsPopup(gui, nil)
	then_noError(t, actualErr)
	if given_hasActionTitle(subject.currentActionsPopupActions(), removePastedPullRequestActionTitle) {
		t.Fatalf("expected the remove-pasted action to stay hidden outside the pasted tab, actual %v", given_actionTitles(subject.currentActionsPopupActions()))
	}
}

func TestActionsPopup_GivenPullRequestsView_WhenExecutingOpenPullRequestByURL_ThenItOpensTheInputBox(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	model := given_model()
	model.FocusPullRequestsView()
	subject := given_pullRequestByURLProgram(model, loader)
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = subject.openActionsPopup(gui, nil)
	then_noError(t, actualErr)
	subject.model.UpdateActionsPopupSearch("open pr from url", matchingActionsPopupIndexes(subject.currentActionsPopupActions(), "open pr from url"))
	actualErr = subject.afterStateChange(gui)
	then_noError(t, actualErr)
	actualErr = subject.executeSelectedActionsPopupAction(gui, nil)
	then_noError(t, actualErr)

	then_currentViewNameIs(t, gui, viewModalEditorName)
	then_viewDoesNotExist(t, gui, viewActionsPopupName)
	if !subject.modalEditorVisible() || !subject.overlayState.modalEditor.isLineEditor() {
		t.Fatal("expected the PR URL prompt to use the single-line editor")
	}
	modalView, actualErr := gui.View(viewModalEditorName)
	then_noError(t, actualErr)
	if !strings.Contains(modalView.Title, "Open PR from URL") {
		t.Fatalf("expected modal title to contain %q, actual %q", "Open PR from URL", modalView.Title)
	}
	_, y0, _, y1, actualErr := gui.ViewPosition(viewModalEditorName)
	then_noError(t, actualErr)
	if actual := y1 - y0 + 1; actual != 3 {
		t.Fatalf("expected the PR URL prompt height %d, actual %d", 3, actual)
	}
}

func TestOpenPullRequestByURL_GivenTheURLInputPopup_WhenPressingEnter_ThenItSubmitsTheRequestedPullRequest(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	loader.details["acme/widgets#13"] = githubcli.PullRequestDetail{
		Title:       "Widgets PR",
		Number:      13,
		URL:         "https://github.com/acme/widgets/pull/13",
		Body:        "Body 13",
		BaseRefName: "main",
		HeadRefName: "feature/widgets",
		State:       "OPEN",
	}
	model := given_model()
	model.FocusPullRequestsView()
	subject := given_pullRequestByURLProgram(model, loader)
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = subject.openActionsPopup(gui, nil)
	then_noError(t, actualErr)
	subject.model.UpdateActionsPopupSearch("open pr from url", matchingActionsPopupIndexes(subject.currentActionsPopupActions(), "open pr from url"))
	actualErr = subject.afterStateChange(gui)
	then_noError(t, actualErr)
	actualErr = subject.executeSelectedActionsPopupAction(gui, nil)
	then_noError(t, actualErr)
	then_currentViewNameIs(t, gui, viewModalEditorName)

	modalView, actualErr := gui.View(viewModalEditorName)
	then_noError(t, actualErr)
	if !subject.modalEditorVisible() || !subject.overlayState.modalEditor.isLineEditor() {
		t.Fatal("expected the PR URL prompt to use the single-line editor")
	}
	subject.overlayState.modalEditor.lineEditor.SetText("https://github.com/acme/widgets/pull/13")
	actualHandler := given_handlerForBinding(t, subject.keybindingSpecs(), viewModalEditorName, gocui.KeyEnter)
	actualErr = actualHandler(gui, modalView)
	then_noError(t, actualErr)

	then_currentViewNameIs(t, gui, viewDetailName)
	if subject.model.Focus() != FocusDetailView {
		t.Fatalf("expected focus %v, actual %v", FocusDetailView, subject.model.Focus())
	}
	if subject.model.PaneLayoutSize() != PaneLayoutFullscreen {
		t.Fatalf("expected layout size %v, actual %v", PaneLayoutFullscreen, subject.model.PaneLayoutSize())
	}
	if subject.model.FullscreenPane() != FocusDetailView {
		t.Fatalf("expected fullscreen pane %v, actual %v", FocusDetailView, subject.model.FullscreenPane())
	}

	selectedSummary, ok := subject.model.SelectedPullRequestSummary()
	if !ok {
		t.Fatal("expected a selected pull request summary")
	}
	if selectedSummary.Repository.NameWithOwner != "acme/widgets" {
		t.Fatalf("expected repository %q, actual %q", "acme/widgets", selectedSummary.Repository.NameWithOwner)
	}
	if selectedSummary.Number != 13 {
		t.Fatalf("expected pull request number %d, actual %d", 13, selectedSummary.Number)
	}
	if selectedSummary.URL != "https://github.com/acme/widgets/pull/13" {
		t.Fatalf("expected pull request url %q, actual %q", "https://github.com/acme/widgets/pull/13", selectedSummary.URL)
	}

	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	if !strings.Contains(detailView.Buffer(), "Body 13") {
		t.Fatalf("expected detail buffer to contain %q, actual %q", "Body 13", detailView.Buffer())
	}
}

func TestOpenPullRequestByURL_GivenClipboardContainsAGitHubPRURL_WhenPressingCtrlV_ThenItAddsThatPullRequestToAPastedTabWithoutOverridingTheExistingTabs(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	loader.details["acme/widgets#13"] = githubcli.PullRequestDetail{
		Title:       "Widgets PR",
		Number:      13,
		URL:         "https://github.com/acme/widgets/pull/13",
		Body:        "Body 13",
		BaseRefName: "main",
		HeadRefName: "feature/widgets",
		State:       "OPEN",
	}
	model := given_model()
	model.FocusPullRequestsView()
	subject := given_pullRequestByURLProgram(model, loader)
	subject.clipboardReader = &fakeClipboardWriter{readText: "https://github.com/acme/widgets/pull/13"}
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	existingLabels := append([]string(nil), subject.pullRequestsTabLabels()...)
	existingRows := subject.model.PullRequestRows(MyPullRequestsTab)
	actualErr = given_handlerForBinding(t, subject.keybindingSpecs(), viewPullRequestsName, gocui.KeyCtrlV)(gui, nil)
	then_noError(t, actualErr)

	then_currentViewNameIs(t, gui, viewDetailName)
	then_viewDoesNotExist(t, gui, viewModalEditorName)

	then_viewDoesNotExist(t, gui, viewPullRequestsName)
	expectedLabels := append(existingLabels, "Pasted (1)")
	if actual := subject.pullRequestsTabLabels(); !reflect.DeepEqual(actual, expectedLabels) {
		t.Fatalf("expected pull request tab labels %v, actual %v", expectedLabels, actual)
	}
	if actual := subject.model.ActivePullRequestTab(); actual != PullRequestTab(len(expectedLabels)-1) {
		t.Fatalf("expected the pasted tab index %d, actual %d", len(expectedLabels)-1, actual)
	}
	actualRows := subject.model.PullRequestRows(MyPullRequestsTab)
	if len(actualRows) != len(existingRows) || len(actualRows) != 1 || actualRows[0].Summary == nil || existingRows[0].Summary == nil || !reflect.DeepEqual(*actualRows[0].Summary, *existingRows[0].Summary) {
		t.Fatalf("expected the existing My PRs tab summary to stay intact, actual %+v", actualRows)
	}
	if actualRows[0].Unread {
		t.Fatal("expected opening the same pull request in view zero to mark it as read in the existing tab")
	}

	selectedSummary, ok := subject.model.SelectedPullRequestSummary()
	if !ok {
		t.Fatal("expected a selected pull request summary")
	}
	if selectedSummary.Repository.NameWithOwner != "acme/widgets" {
		t.Fatalf("expected repository %q, actual %q", "acme/widgets", selectedSummary.Repository.NameWithOwner)
	}
	if selectedSummary.Number != 13 {
		t.Fatalf("expected pull request number %d, actual %d", 13, selectedSummary.Number)
	}
	if selectedSummary.URL != "https://github.com/acme/widgets/pull/13" {
		t.Fatalf("expected pull request url %q, actual %q", "https://github.com/acme/widgets/pull/13", selectedSummary.URL)
	}

	pastedRows := subject.model.PullRequestRows(PullRequestTab(2))
	if len(pastedRows) != 1 || pastedRows[0].Summary == nil || pastedRows[0].Summary.Number != 13 {
		t.Fatalf("expected the pasted tab rows to contain the clipboard pull request, actual %+v", pastedRows)
	}
	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	if !strings.Contains(detailView.Buffer(), "Body 13") {
		t.Fatalf("expected detail buffer to contain %q, actual %q", "Body 13", detailView.Buffer())
	}
}

func TestOpenPullRequestByURL_GivenClipboardContainsDistinctPRURLs_WhenPressingCtrlVRepeatedly_ThenItKeepsAListInThePastedTab(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	loader.details["acme/widgets#13"] = githubcli.PullRequestDetail{
		Title:       "Widgets PR",
		Number:      13,
		URL:         "https://github.com/acme/widgets/pull/13",
		Body:        "Body 13",
		BaseRefName: "main",
		HeadRefName: "feature/widgets",
		State:       "OPEN",
	}
	subject := given_pullRequestByURLProgram(given_model(), loader)
	clipboard := &fakeClipboardWriter{readText: "https://github.com/acme/widgets/pull/13"}
	subject.clipboardReader = clipboard
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	existingLabels := append([]string(nil), subject.pullRequestsTabLabels()...)
	actualErr = given_handlerForBinding(t, subject.keybindingSpecs(), viewPullRequestsName, gocui.KeyCtrlV)(gui, nil)
	then_noError(t, actualErr)

	clipboard.readText = "https://github.com/acme/rocket/pull/77"
	actualErr = given_handlerForBinding(t, subject.keybindingSpecs(), viewDetailName, gocui.KeyCtrlV)(gui, nil)
	then_noError(t, actualErr)

	then_viewDoesNotExist(t, gui, viewPullRequestsName)
	expectedLabels := append(existingLabels, "Pasted (2)")
	if actual := subject.pullRequestsTabLabels(); !reflect.DeepEqual(actual, expectedLabels) {
		t.Fatalf("expected pull request tab labels %v, actual %v", expectedLabels, actual)
	}
	if actual := subject.model.ActivePullRequestTab(); actual != PullRequestTab(len(expectedLabels)-1) {
		t.Fatalf("expected the pasted tab index %d, actual %d", len(expectedLabels)-1, actual)
	}
	actualRows := subject.model.PullRequestRows(PullRequestTab(len(expectedLabels) - 1))
	if len(actualRows) != 2 {
		t.Fatalf("expected two pasted pull request rows, actual %+v", actualRows)
	}
	if actualRows[0].Summary == nil || actualRows[0].Summary.Repository.NameWithOwner != "acme/rocket" || actualRows[0].Summary.Number != 77 {
		t.Fatalf("expected the newest pasted pull request to be first, actual %+v", actualRows[0])
	}
	if actualRows[1].Summary == nil || actualRows[1].Summary.Repository.NameWithOwner != "acme/widgets" || actualRows[1].Summary.Number != 13 {
		t.Fatalf("expected the earlier pasted pull request to stay visible, actual %+v", actualRows[1])
	}
}

func TestOpenPullRequestByURL_GivenClipboardContainsAGitHubPRURL_WhenTheDetailTitleLoads_ThenThePastedRowRefreshesWithThatTitle(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	loader.details["acme/widgets#13"] = githubcli.PullRequestDetail{
		Title:       "Widgets PR",
		Number:      13,
		URL:         "https://github.com/acme/widgets/pull/13",
		Body:        "Body 13",
		BaseRefName: "main",
		HeadRefName: "feature/widgets",
		State:       "OPEN",
	}
	subject := given_pullRequestByURLProgram(given_model(), loader)
	subject.clipboardReader = &fakeClipboardWriter{readText: "https://github.com/acme/widgets/pull/13"}
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = given_handlerForBinding(t, subject.keybindingSpecs(), viewPullRequestsName, gocui.KeyCtrlV)(gui, nil)
	then_noError(t, actualErr)

	actualRows := subject.model.PullRequestRows(PullRequestTab(2))
	if len(actualRows) != 1 || actualRows[0].Summary == nil {
		t.Fatalf("expected one pasted pull request row, actual %+v", actualRows)
	}
	if actual := actualRows[0].Summary.Title; actual != "Widgets PR" {
		t.Fatalf("expected the pasted pull request title %q after loading detail, actual %q", "Widgets PR", actual)
	}
	if actual := subject.pastedPullRequests.pullRequests[0].Title; actual != "Widgets PR" {
		t.Fatalf("expected the pasted pull request state to keep title %q after loading detail, actual %q", "Widgets PR", actual)
	}

	actualSelectedSummary, ok := subject.model.SelectedPullRequestSummary()
	if !ok {
		t.Fatal("expected a selected pull request summary")
	}
	if actualSelectedSummary.Title != "Widgets PR" {
		t.Fatalf("expected the selected pasted pull request title %q after loading detail, actual %q", "Widgets PR", actualSelectedSummary.Title)
	}
}

func TestOpenPullRequestByURL_GivenClipboardContainsAGitHubPRURL_WhenPressingCtrlV_ThenItSavesThePastedPullRequestListInPersistentCache(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	loader.details["acme/widgets#13"] = githubcli.PullRequestDetail{
		Title:       "Widgets PR",
		Number:      13,
		URL:         "https://github.com/acme/widgets/pull/13",
		Body:        "Body 13",
		BaseRefName: "main",
		HeadRefName: "feature/widgets",
		State:       "OPEN",
	}
	cache := &fakePersistentPullRequestCache{}
	subject := given_pullRequestByURLProgram(given_model(), loader)
	subject.pullRequestCache = cache
	subject.clipboardReader = &fakeClipboardWriter{readText: "https://github.com/acme/widgets/pull/13"}
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = given_handlerForBinding(t, subject.keybindingSpecs(), viewPullRequestsName, gocui.KeyCtrlV)(gui, nil)
	then_noError(t, actualErr)

	expected := []githubcli.PullRequest{{
		Title:      "Widgets PR",
		Number:     13,
		Repository: githubcli.Repository{Name: "widgets", NameWithOwner: "acme/widgets"},
		URL:        "https://github.com/acme/widgets/pull/13",
		Body:       "Body 13",
		State:      "OPEN",
	}}
	actual := cache.savedPullRequestsBySearchKey[fakePersistentPullRequestSearchKey(pastedPullRequestsPersistentSearch())]
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected saved pasted pull requests %+v, actual %+v", expected, actual)
	}
}

func TestOpenPullRequestByURL_GivenThePastedPullRequestTab_WhenPressingD_ThenItRemovesTheSelectedPullRequestAndPersistsTheRemainingList(t *testing.T) {
	cache := &fakePersistentPullRequestCache{}
	subject := NewProgramWithModel(given_model())
	subject.pullRequestCache = cache
	subject.connectedUserLoadStarted = true
	subject.notificationsLoadStarted = true
	subject.updatePastedPullRequestTabState(func(state pastedPullRequestTabState) pastedPullRequestTabState {
		state = state.withPullRequestAdded(githubdomain.PullRequest{Title: "Earlier pasted PR", Number: 13, Repository: githubdomain.Repository{NameWithOwner: "acme/widgets"}, URL: "https://github.com/acme/widgets/pull/13", Body: "Body 13", State: "OPEN"})
		return state.withPullRequestAdded(githubdomain.PullRequest{Title: "Newest pasted PR", Number: 77, Repository: githubdomain.Repository{NameWithOwner: "acme/rocket"}, URL: "https://github.com/acme/rocket/pull/77", Body: "Body 77", State: "OPEN"})
	})
	pastedTab, ok := subject.syncPastedPullRequestTab()
	if !ok {
		t.Fatal("expected the pasted pull request tab to exist")
	}
	subject.model.FocusPullRequestsView()
	subject.model.SetActivePullRequestTab(pastedTab)
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = given_handlerForBinding(t, subject.keybindingSpecs(), viewPullRequestsName, 'd')(gui, nil)
	then_noError(t, actualErr)

	expectedLabels := []string{"My PRs", "Requested", "Pasted (1)"}
	if actual := subject.pullRequestsTabLabels(); !reflect.DeepEqual(actual, expectedLabels) {
		t.Fatalf("expected pull request tab labels %v, actual %v", expectedLabels, actual)
	}
	actualRows := subject.model.PullRequestRows(PullRequestTab(len(expectedLabels) - 1))
	if len(actualRows) != 1 || actualRows[0].Summary == nil || actualRows[0].Summary.Title != "Earlier pasted PR" {
		t.Fatalf("expected only the earlier pasted pull request to remain, actual %+v", actualRows)
	}
	actualSaved := cache.savedPullRequestsBySearchKey[fakePersistentPullRequestSearchKey(pastedPullRequestsPersistentSearch())]
	expectedSaved := []githubcli.PullRequest{{
		Title:      "Earlier pasted PR",
		Number:     13,
		Repository: githubcli.Repository{NameWithOwner: "acme/widgets"},
		URL:        "https://github.com/acme/widgets/pull/13",
		Body:       "Body 13",
		State:      "OPEN",
	}}
	if !reflect.DeepEqual(actualSaved, expectedSaved) {
		t.Fatalf("expected saved pasted pull requests %+v, actual %+v", expectedSaved, actualSaved)
	}
}

func TestOpenPullRequestByURL_GivenClipboardDoesNotContainAGitHubPRURL_WhenPressingCtrlV_ThenItShowsFeedbackAndDoesNotOpenThePrompt(t *testing.T) {
	model := given_model()
	model.FocusPullRequestsView()
	subject := given_pullRequestByURLProgram(model, given_pullRequestByURLLoader())
	subject.clipboardReader = &fakeClipboardWriter{readText: "not a pull request url"}
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = given_handlerForBinding(t, subject.keybindingSpecs(), viewPullRequestsName, gocui.KeyCtrlV)(gui, nil)
	then_noError(t, actualErr)

	then_currentViewNameIs(t, gui, viewPullRequestsName)
	then_viewDoesNotExist(t, gui, viewModalEditorName)

	statusView, actualErr := gui.View(viewStatusLineName)
	then_noError(t, actualErr)
	if !strings.Contains(statusView.Buffer(), "Clipboard does not contain a GitHub pull request URL") {
		t.Fatalf("expected status line to contain %q, actual %q", "Clipboard does not contain a GitHub pull request URL", statusView.Buffer())
	}
}

func TestOpenPullRequestByURL_GivenAnInvalidGitHubURL_WhenOpening_ThenItReturnsAValidationError(t *testing.T) {
	subject := given_pullRequestByURLProgram(given_model(), &fakePullRequestDetailLoader{})

	actualErr := subject.OpenPullRequestByURL("https://github.com/acme/widgets/issues/42")

	if !errors.Is(actualErr, githubdomain.ErrInvalidPullRequestURL) {
		t.Fatalf("expected error %v, actual %v", githubdomain.ErrInvalidPullRequestURL, actualErr)
	}
	if subject.navigationState.reviewSession.active {
		t.Fatal("expected review mode to stay inactive after the validation error")
	}
}

func TestOpenPullRequestByURL_GivenAValidGitHubPRURLBeforeLayout_WhenResolvingTheSelectedActionTargetFromViewZero_ThenItUsesTheOpenedPullRequestDetail(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	subject := given_pullRequestByURLProgram(given_model(), loader)

	actualErr := subject.OpenPullRequestByURL("https://github.com/acme/rocket/pull/77")
	then_noError(t, actualErr)

	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)
	actualErr = subject.layout(gui)
	then_noError(t, actualErr)

	actual, ok := subject.selectedPullRequestActionTarget()
	if !ok {
		t.Fatal("expected a pull request action target")
	}

	expected := pullRequestActionTarget{repository: "acme/rocket", number: 77, title: "Rocket PR", body: "Body 77"}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected action target %+v, actual %+v", expected, actual)
	}
}

func TestOpenPullRequestByURL_GivenAValidGitHubPRURLBeforeLayout_WhenYankingFromTheActionsPopup_ThenItUsesTheOpenedPullRequestURL(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	clipboardWriter := &fakeClipboardWriter{}
	subject := given_pullRequestByURLProgram(given_model(), loader)
	subject.clipboardWriter = clipboardWriter

	actualErr := subject.OpenPullRequestByURL("https://github.com/acme/rocket/pull/77")
	then_noError(t, actualErr)

	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)
	actualErr = subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = subject.openActionsPopup(gui, nil)
	then_noError(t, actualErr)
	subject.model.UpdateActionsPopupSearch("clipboard", matchingActionsPopupIndexes(subject.currentActionsPopupActions(), "clipboard"))
	actualErr = subject.afterStateChange(gui)
	then_noError(t, actualErr)
	actualErr = subject.executeSelectedActionsPopupAction(gui, nil)
	then_noError(t, actualErr)

	if !reflect.DeepEqual(clipboardWriter.writes, []string{"https://github.com/acme/rocket/pull/77"}) {
		t.Fatalf("expected clipboard writes %v, actual %v", []string{"https://github.com/acme/rocket/pull/77"}, clipboardWriter.writes)
	}
}

func TestOpenPullRequestByURL_GivenAValidGitHubPRURLBeforeLayout_WhenOpeningInBrowserFromTheActionsPopup_ThenItUsesTheOpenedPullRequestIdentity(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	subject := given_pullRequestByURLProgram(given_model(), loader)

	actualErr := subject.OpenPullRequestByURL("https://github.com/acme/rocket/pull/77")
	then_noError(t, actualErr)

	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)
	actualErr = subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = subject.openActionsPopup(gui, nil)
	then_noError(t, actualErr)
	subject.model.UpdateActionsPopupSearch("browser", matchingActionsPopupIndexes(subject.currentActionsPopupActions(), "browser"))
	actualErr = subject.afterStateChange(gui)
	then_noError(t, actualErr)
	actualErr = subject.executeSelectedActionsPopupAction(gui, nil)
	then_noError(t, actualErr)

	if !reflect.DeepEqual(loader.openBrowserCalls, []string{"acme/rocket#77"}) {
		t.Fatalf("expected open browser calls %v, actual %v", []string{"acme/rocket#77"}, loader.openBrowserCalls)
	}
}

func TestOpenPullRequestByURL_GivenAValidGitHubPRURLBeforeLayout_WhenStartingReviewFromTheActionsPopup_ThenItUsesTheOpenedPullRequestIdentity(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	subject := given_pullRequestByURLProgram(given_model(), loader)

	actualErr := subject.OpenPullRequestByURL("https://github.com/acme/rocket/pull/77")
	then_noError(t, actualErr)

	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)
	actualErr = subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = subject.openActionsPopup(gui, nil)
	then_noError(t, actualErr)
	subject.model.UpdateActionsPopupSearch("start review", matchingActionsPopupIndexes(subject.currentActionsPopupActions(), "start review"))
	actualErr = subject.afterStateChange(gui)
	then_noError(t, actualErr)
	actualErr = subject.executeSelectedActionsPopupAction(gui, nil)
	then_noError(t, actualErr)

	if !reflect.DeepEqual(loader.startReviewCalls, []string{"acme/rocket#77"}) {
		t.Fatalf("expected start review calls %v, actual %v", []string{"acme/rocket#77"}, loader.startReviewCalls)
	}
	if !subject.navigationState.reviewSession.active {
		t.Fatal("expected review mode to become active")
	}
	if subject.navigationState.reviewSession.summary.Repository.NameWithOwner != "acme/rocket" {
		t.Fatalf("expected review repository %q, actual %q", "acme/rocket", subject.navigationState.reviewSession.summary.Repository.NameWithOwner)
	}
	if subject.navigationState.reviewSession.summary.Number != 77 {
		t.Fatalf("expected review pull request number %d, actual %d", 77, subject.navigationState.reviewSession.summary.Number)
	}
}

func TestOpenPullRequestByURL_GivenAValidGitHubPRURLBeforeLayout_WhenRefreshingFromTheActionsPopup_ThenItKeepsTheOpenedPullRequestSelected(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	subject := given_pullRequestByURLProgram(given_model(), loader)

	actualErr := subject.OpenPullRequestByURL("https://github.com/acme/rocket/pull/77")
	then_noError(t, actualErr)

	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)
	actualErr = subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = subject.openActionsPopup(gui, nil)
	then_noError(t, actualErr)
	subject.model.UpdateActionsPopupSearch("refresh", matchingActionsPopupIndexes(subject.currentActionsPopupActions(), "refresh"))
	actualErr = subject.afterStateChange(gui)
	then_noError(t, actualErr)
	actualErr = subject.executeSelectedActionsPopupAction(gui, nil)
	then_noError(t, actualErr)

	if !reflect.DeepEqual(loader.detailCalls, []string{"acme/rocket#77", "acme/rocket#77"}) {
		t.Fatalf("expected detail calls %v, actual %v", []string{"acme/rocket#77", "acme/rocket#77"}, loader.detailCalls)
	}

	selectedSummary, ok := subject.model.SelectedPullRequestSummary()
	if !ok {
		t.Fatal("expected a selected pull request summary")
	}
	if selectedSummary.Repository.NameWithOwner != "acme/rocket" {
		t.Fatalf("expected repository %q, actual %q", "acme/rocket", selectedSummary.Repository.NameWithOwner)
	}
	if selectedSummary.Number != 77 {
		t.Fatalf("expected pull request number %d, actual %d", 77, selectedSummary.Number)
	}
}

func TestUpdate_GivenOpenedPullRequestByURLAndCachedRowsMissingThatSummary_WhenApplyingPullRequestsCacheHydrated_ThenItKeepsTheOpenedSummaryVisibleAndCountsTheVisibleRows(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	subject := given_pullRequestByURLProgram(given_model(), loader)

	actualErr := subject.OpenPullRequestByURL("https://github.com/acme/rocket/pull/77")
	then_noError(t, actualErr)

	Update(subject, MsgPullRequestsCacheHydrated{Tab: MyPullRequestsTab, PullRequests: []githubdomain.PullRequest{
		githubcli.ToDomainPullRequestSummary(githubcli.PullRequest{
			Title:      "Unrelated cached PR",
			Number:     13,
			Repository: githubcli.Repository{NameWithOwner: "acme/widgets"},
			URL:        "https://github.com/acme/widgets/pull/13",
			Body:       "Cached body",
			State:      "OPEN",
		}),
	}})

	actualRows := subject.model.PullRequestRows(MyPullRequestsTab)
	if len(actualRows) != 2 {
		t.Fatalf("expected two pull request rows, actual %+v", actualRows)
	}
	if actualRows[0].Summary == nil || actualRows[0].Summary.Repository.NameWithOwner != "acme/rocket" || actualRows[0].Summary.Number != 77 {
		t.Fatalf("expected the opened pull request summary to stay first, actual %+v", actualRows[0])
	}
	if actualRows[1].Summary == nil || actualRows[1].Summary.Repository.NameWithOwner != "acme/widgets" || actualRows[1].Summary.Number != 13 {
		t.Fatalf("expected the hydrated cached pull request summary to stay visible, actual %+v", actualRows[1])
	}

	actualCount, actualKnown := subject.pullRequestsCount(MyPullRequestsTab)
	if !actualKnown || actualCount != 2 {
		t.Fatalf("expected visible pull request count (%d, %t), actual (%d, %t)", 2, true, actualCount, actualKnown)
	}
}

func TestUpdate_GivenOpenedPullRequestByURLAndHydratedListContainingThatSummaryLater_WhenApplyingPullRequestsCacheHydrated_ThenItKeepsTheOpenedPullRequestSelected(t *testing.T) {
	loader := given_pullRequestByURLLoader()
	subject := given_pullRequestByURLProgram(given_model(), loader)

	actualErr := subject.OpenPullRequestByURL("https://github.com/acme/rocket/pull/77")
	then_noError(t, actualErr)

	Update(subject, MsgPullRequestsCacheHydrated{Tab: MyPullRequestsTab, PullRequests: []githubdomain.PullRequest{
		githubcli.ToDomainPullRequestSummary(githubcli.PullRequest{
			Title:      "Unrelated cached PR",
			Number:     13,
			Repository: githubcli.Repository{NameWithOwner: "acme/widgets"},
			URL:        "https://github.com/acme/widgets/pull/13",
			Body:       "Cached body",
			State:      "OPEN",
		}),
		githubcli.ToDomainPullRequestSummary(githubcli.PullRequest{
			Title:      "Hydrated Rocket PR",
			Number:     77,
			Repository: githubcli.Repository{NameWithOwner: "acme/rocket"},
			URL:        "https://github.com/acme/rocket/pull/77",
			Body:       "Hydrated body",
			State:      "OPEN",
			UpdatedAt:  "2026-05-27T13:45:00Z",
		}),
	}})

	actualSelectedSummary, ok := subject.model.SelectedPullRequestSummary()
	if !ok {
		t.Fatal("expected a selected pull request summary")
	}
	if actualSelectedSummary.Repository.NameWithOwner != "acme/rocket" || actualSelectedSummary.Number != 77 || actualSelectedSummary.Title != "Hydrated Rocket PR" {
		t.Fatalf("expected the hydrated opened pull request summary to stay selected, actual %+v", actualSelectedSummary)
	}
}

func given_pullRequestByURLProgram(model *Model, loader *fakePullRequestDetailLoader) *Program {
	subject := given_programWithTestGitHubDeps(model, loader)
	subject.connectedUserLoadStarted = true
	subject.asyncRunner = inlineAsyncRunner{}
	subject.uiUpdater = immediateUIUpdater{}
	return subject
}

func given_pullRequestByURLLoader() *fakePullRequestDetailLoader {
	return &fakePullRequestDetailLoader{
		myPullRequests: []githubcli.PullRequest{{
			Title:      "Unrelated PR",
			Number:     13,
			Repository: githubcli.Repository{NameWithOwner: "acme/widgets"},
			URL:        "https://github.com/acme/widgets/pull/13",
			Body:       "Unrelated summary body",
			State:      "OPEN",
		}},
		details: map[string]githubcli.PullRequestDetail{
			"acme/rocket#77": {
				Title:       "Rocket PR",
				Number:      77,
				URL:         "https://github.com/acme/rocket/pull/77",
				Body:        "Body 77",
				BaseRefName: "main",
				HeadRefName: "feature/view-url",
				State:       "OPEN",
			},
		},
		diffs: map[string]githubcli.PullRequestDiff{
			"acme/rocket#77": given_reviewSessionPullRequestDiff(),
		},
		startReviewID: "PRR_pending",
	}
}
