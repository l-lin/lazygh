package tui

import (
	"testing"

	"github.com/jesseduffield/gocui"
)

func TestDetailStateModel_GivenSplitViewToggle_WhenUpdating_ThenItReturnsUpdatedCopyWithoutMutatingTheOriginal(t *testing.T) {
	subject := detailStateModel{wrapWidth: 72}

	actual := subject.withDiffSplitViewToggled()

	if !actual.diffSplitViewEnabled {
		t.Fatal("expected the toggled detail state to enable the split view")
	}
	if actual.wrapWidth != 72 || subject.wrapWidth != 72 {
		t.Fatalf("expected both copies to keep wrap width 72, actual toggled=%d original=%d", actual.wrapWidth, subject.wrapWidth)
	}
}

func TestUpdate_GivenMsgToggleDetailDiffSplitViewRequested_WhenApplying_ThenItTogglesSplitViewInvalidatesRenderCachesAndClosesTheActionsPopup(t *testing.T) {
	model := given_pullRequestCommentModel()
	model.OpenDetail()
	model.OpenActionsPopup(1)
	subject := given_pullRequestCommentProgram(model, &fakePullRequestDetailLoader{})
	subject.model.FocusDetailView()
	subject.pullRequestDetailDocumentCache[pullRequestDetailDocumentCacheKey{pullRequestKey: "acme/widgets#42", tab: DescriptionDetailTab, width: 80}] = detailDocument{width: 80}
	subject.pullRequestConversationDocumentCache[pullRequestDetailDocumentCacheKey{pullRequestKey: "acme/widgets#42", tab: CommentsDetailTab, width: 80}] = browserConversationDocument{text: "cached"}
	subject.reviewDiffRenderCache[reviewDiffRenderCacheKey{filePath: "internal/tui/render.go", width: 80}] = reviewDiffRenderCacheEntry{document: detailDocument{width: 80}}

	Update(subject, MsgToggleDetailDiffSplitViewRequested{})

	if !subject.detailState.diffSplitViewEnabled {
		t.Fatal("expected the split diff view to be enabled after toggling it once")
	}
	if len(subject.pullRequestDetailDocumentCache) != 0 || len(subject.pullRequestConversationDocumentCache) != 0 {
		t.Fatalf("expected pull request detail render caches to be invalidated, actual detail=%d conversation=%d", len(subject.pullRequestDetailDocumentCache), len(subject.pullRequestConversationDocumentCache))
	}
	if len(subject.reviewDiffRenderCache) != 0 {
		t.Fatalf("expected the review diff render cache to be invalidated, actual %d entries", len(subject.reviewDiffRenderCache))
	}
	if subject.model.ActionsPopupVisible() {
		t.Fatal("expected the accepted popup action to close the actions popup")
	}
	if actual := subject.feedbackMessage; actual != diffSplitViewEnabledMessage {
		t.Fatalf("expected feedback message %q, actual %q", diffSplitViewEnabledMessage, actual)
	}
}

func TestCurrentActionsPopupActions_GivenDetailViewFocus_WhenResolving_ThenItIncludesTheSplitDiffViewAction(t *testing.T) {
	model := given_model()
	model.OpenDetail()
	subject := NewProgramWithModel(model)

	actual := subject.currentActionsPopupActions()

	if !given_hasActionTitle(actual, enableDiffSplitViewActionTitle) {
		t.Fatalf("expected actions to contain %q, actual %v", enableDiffSplitViewActionTitle, given_actionTitles(actual))
	}
}

func TestCurrentActionsPopupActions_GivenPullRequestsView_WhenResolving_ThenItOmitsTheSplitDiffViewAction(t *testing.T) {
	subject := NewProgramWithModel(given_pullRequestCommentModel())

	actual := subject.currentActionsPopupActions()

	if given_hasActionTitle(actual, enableDiffSplitViewActionTitle) || given_hasActionTitle(actual, disableDiffSplitViewActionTitle) {
		t.Fatalf("expected the split-view action to stay off non-detail views, actual %v", given_actionTitles(actual))
	}
}

func TestPullRequestChangesRenderedRowsCacheKey_GivenSplitViewFlag_WhenBuildingKeys_ThenUnifiedAndSplitKeysDoNotCollide(t *testing.T) {
	given_summary, ok := given_pullRequestCommentModel().SelectedPullRequestSummary()
	if !ok {
		t.Fatal("expected the pull request comment model to carry a selected summary")
	}

	unifiedKey, unifiedOK := pullRequestChangesRenderedRowsCacheKey(given_summary, 120, false)
	splitKey, splitOK := pullRequestChangesRenderedRowsCacheKey(given_summary, 120, true)

	if !unifiedOK || !splitOK {
		t.Fatal("expected both cache keys to resolve")
	}
	if unifiedKey == splitKey {
		t.Fatalf("expected unified and split cache keys to differ, actual %+v", unifiedKey)
	}
}

func TestReviewDiffRenderKey_GivenSplitViewFlag_WhenBuildingKeys_ThenUnifiedAndSplitKeysDoNotCollide(t *testing.T) {
	model := given_pullRequestCommentModel()
	model.OpenDetail()
	subject := given_pullRequestCommentProgram(model, &fakePullRequestDetailLoader{})
	given_file := given_splitViewModifiedFile()

	subject.detailState = subject.detailState.withDiffSplitViewEnabled(false)
	unifiedKey := subject.reviewDiffRenderKey(given_file, 120)
	subject.detailState = subject.detailState.withDiffSplitViewEnabled(true)
	splitKey := subject.reviewDiffRenderKey(given_file, 120)

	if unifiedKey == splitKey {
		t.Fatalf("expected unified and split review diff cache keys to differ, unified=%+v split=%+v", unifiedKey, splitKey)
	}
	if !splitKey.splitView {
		t.Fatal("expected the split review diff cache key to carry the split view flag")
	}
}

func TestCommitDiffRenderedRowsCacheKey_GivenSplitViewFlag_WhenBuildingKeys_ThenUnifiedAndSplitKeysDoNotCollide(t *testing.T) {
	unifiedKey, unifiedOK := commitDiffRenderedRowsCacheKey("acme/widgets#42", "abc123", 120, false)
	splitKey, splitOK := commitDiffRenderedRowsCacheKey("acme/widgets#42", "abc123", 120, true)

	if !unifiedOK || !splitOK {
		t.Fatal("expected both cache keys to resolve")
	}
	if unifiedKey == splitKey {
		t.Fatalf("expected unified and split cache keys to differ, actual %+v", unifiedKey)
	}
	if !splitKey.splitView {
		t.Fatal("expected the split cache key to carry the split view flag")
	}
}

func TestDiffSplitViewActionTitle_GivenEnabled_WhenResolving_ThenItReturnsTheDisableTitle(t *testing.T) {
	actual := diffSplitViewActionTitle(true)
	expected := disableDiffSplitViewActionTitle

	if actual != expected {
		t.Fatalf("expected %q, actual %q", expected, actual)
	}
}

func TestDiffSplitViewFeedbackMessage_GivenDisabled_WhenResolving_ThenItReturnsTheDisabledMessage(t *testing.T) {
	actual := diffSplitViewFeedbackMessage(false)
	expected := diffSplitViewDisabledMessage

	if actual != expected {
		t.Fatalf("expected %q, actual %q", expected, actual)
	}
}

func TestDetailDiffSplitViewEnabled_GivenANilProgram_WhenResolving_ThenItReportsDisabled(t *testing.T) {
	var subject *Program

	if subject.detailDiffSplitViewEnabled() {
		t.Fatal("expected a nil program to report the split view as disabled")
	}
}

func TestToggleDetailDiffSplitView_GivenDetailViewFocus_WhenInvokingTheHandler_ThenItTogglesTheSplitView(t *testing.T) {
	model := given_pullRequestCommentModel()
	model.OpenDetail()
	subject := given_pullRequestCommentProgram(model, &fakePullRequestDetailLoader{})
	subject.model.FocusDetailView()
	gui := given_headlessGui(t)
	defer gui.Close()

	then_noError(t, subject.toggleDetailDiffSplitView(gui, nil))

	if !subject.detailState.diffSplitViewEnabled {
		t.Fatal("expected the handler to enable the split diff view")
	}
}

func TestBuildPullRequestChangesSplitRows_GivenMultipleModifiedFiles_WhenRendering_ThenEverySplitRowSharesTheSeparatorColumn(t *testing.T) {
	given_first := given_splitViewModifiedFile()
	given_second := given_splitViewModifiedFile()
	given_second.Path = "internal/tui/other.go"
	given_files := []reviewDiffFile{given_first, given_second}
	given_width := 100
	given_numberWidth := reviewDiffFilesLineNumberWidth(given_files)
	given_separatorColumn := reviewDiffSplitContentWidth(given_numberWidth, given_width) + given_numberWidth + 1 + 1

	actual := buildPullRequestChangesSplitRows(given_files, nil, given_width, false, nil, nil, "")

	diffRows := then_splitRowsOfKind(actual, reviewDiffRenderedRowKindDiffLine)
	if len(diffRows) < 2 {
		t.Fatalf("expected split diff lines from both files, actual %d", len(diffRows))
	}
	for _, row := range diffRows {
		then_reviewDiffSplitRowHasBarAt(t, row, given_separatorColumn, "separator")
	}
}

func TestBuildPullRequestChangesSplitRows_GivenACollapsedFile_WhenRendering_ThenItOmitsTheFileContent(t *testing.T) {
	given_file := given_splitViewModifiedFile()
	given_collapsed := map[string]bool{given_file.Path: true}

	actual := buildPullRequestChangesSplitRows([]reviewDiffFile{given_file}, nil, 100, false, nil, given_collapsed, "")

	if len(then_splitRowsOfKind(actual, reviewDiffRenderedRowKindDiffLine)) != 0 {
		t.Fatal("expected a collapsed file to omit its diff content")
	}
	if len(then_splitRowsOfKind(actual, reviewDiffRenderedRowKindFileHeader)) != 1 {
		t.Fatal("expected the collapsed file header to render")
	}
}

func then_splitRowsOfKind(rows []reviewDiffRenderedRow, kind reviewDiffRenderedRowKind) []reviewDiffRenderedRow {
	matched := make([]reviewDiffRenderedRow, 0)
	for _, row := range rows {
		if row.Kind == kind {
			matched = append(matched, row)
		}
	}
	return matched
}

func TestKeybindingSpecs_GivenProgram_WhenListingSplitViewBindings_ThenCtrlTIsAvailableOnlyInTheDetailView(t *testing.T) {
	subject := NewProgramWithModel(given_model())

	actual := subject.keybindingSpecs()

	then_bindingExists(t, actual, keybindingSpec{viewName: viewDetailName, key: gocui.KeyCtrlT, handler: subject.toggleDetailDiffSplitView})
	then_bindingDoesNotExist(t, actual, viewPullRequestsName, gocui.KeyCtrlT)
	then_bindingDoesNotExist(t, actual, viewUserName, gocui.KeyCtrlT)
}

func TestHelpPopup_GivenDetailFocus_WhenTogglingHelp_ThenItShowsTheSplitViewBinding(t *testing.T) {
	model := given_model()
	model.OpenDetail()
	subject := NewProgramWithModel(model)
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = subject.toggleHelp(gui, nil)
	then_noError(t, actualErr)

	helpView, actualErr := gui.View(viewHelpName)
	then_noError(t, actualErr)
	then_helpEntryUsesKey(t, helpView.Buffer(), diffSplitViewHelpLabel, "Ctrl+T")
}
