package tui

import (
	"testing"

	"github.com/jesseduffield/gocui"

	githubdomain "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/githubcli"
	"github.com/l-lin/lazygh/internal/story"
)

func TestCurrentRawFileActionTarget_GivenBrowserChangesTabCursorOnAFile_WhenResolving_ThenItReturnsTheFilePath(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	given_reviewModeDetailCursorOnLineContaining(t, gui, subject, "old line")

	actual, ok := subject.currentRawFileActionTarget()

	if !ok {
		t.Fatal("expected a raw file target, actual unavailable")
	}
	expected := "internal/tui/render.go"
	if actual.filePath != expected {
		t.Fatalf("expected file path %q, actual %q", expected, actual.filePath)
	}
	if actual.summary.Number != 42 {
		t.Fatalf("expected summary number 42, actual %d", actual.summary.Number)
	}
}

func TestCurrentRawFileActionTarget_GivenBrowserTabIsNotChanges_WhenResolving_ThenItIsUnavailable(t *testing.T) {
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	subject.detailState.activeTab = fixedDetailTab(DescriptionDetailTab)

	_, ok := subject.currentRawFileActionTarget()

	expected := false
	if ok != expected {
		t.Fatalf("expected unavailable %v, actual %v", expected, ok)
	}
}

func TestCurrentRawFileActionTarget_GivenBrowserChangesWithoutDiffData_WhenResolving_ThenItIsUnavailable(t *testing.T) {
	loader := &fakePullRequestDetailLoader{
		details: map[string]githubcli.PullRequestDetail{"acme/widgets#42": given_pullRequestDetailForChangesInlineCommentTests()},
	}
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), loader)
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)
	given_browserChangesDetailFocusForInlineComment(t, gui, subject)

	_, ok := subject.currentRawFileActionTarget()

	expected := false
	if ok != expected {
		t.Fatalf("expected unavailable %v, actual %v", expected, ok)
	}
}

func TestCurrentRawFileActionTarget_GivenReviewFileRowSelected_WhenResolving_ThenItReturnsTheFilePath(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1

	actual, ok := subject.currentRawFileActionTarget()

	if !ok {
		t.Fatal("expected a raw file target, actual unavailable")
	}
	expected := "internal/tui/new name.go"
	if actual.filePath != expected {
		t.Fatalf("expected file path %q, actual %q", expected, actual.filePath)
	}
}

func TestCurrentRawFileActionTarget_GivenReviewDirectoryRowSelected_WhenResolving_ThenItIsUnavailable(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 0

	_, ok := subject.currentRawFileActionTarget()

	expected := false
	if ok != expected {
		t.Fatalf("expected unavailable %v, actual %v", expected, ok)
	}
}

func TestCurrentRawFileActionTarget_GivenStoryReviewChapterRowSelected_WhenResolving_ThenItIsUnavailable(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeStory)
	subject.navigationState.reviewSession.selectedFileTreeRow = 0

	_, ok := subject.currentRawFileActionTarget()

	expected := false
	if ok != expected {
		t.Fatalf("expected unavailable %v, actual %v", expected, ok)
	}
}

func TestCurrentRawFileActionTarget_GivenStoryReviewFileRowSelected_WhenResolving_ThenItReturnsTheFilePath(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeStory)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1

	actual, ok := subject.currentRawFileActionTarget()

	if !ok {
		t.Fatal("expected a raw file target, actual unavailable")
	}
	expected := "internal/tui/new name.go"
	if actual.filePath != expected {
		t.Fatalf("expected file path %q, actual %q", expected, actual.filePath)
	}
}

func TestApplyViewRawFileRequested_GivenReviewFileRowSelected_WhenRequested_ThenItOpensALoadingTabAndReturnsLoadCmd(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1

	actual := subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	if len(actual) != 1 {
		t.Fatalf("expected 1 command, actual %d", len(actual))
	}
	command, ok := actual[0].(loadRawFileCmd)
	if !ok {
		t.Fatalf("expected loadRawFileCmd, actual %T", actual[0])
	}
	expected := loadRawFileCmd{PullRequestKey: "acme/widgets#42", Repository: "acme/widgets", Number: 42, FilePath: "internal/tui/new name.go", LoadID: 1}
	if command != expected {
		t.Fatalf("expected command %+v, actual %+v", expected, command)
	}
	if !subject.detailState.activeTab.isRawFile() || subject.detailState.activeTab.rawFilePath != expected.FilePath {
		t.Fatalf("expected active raw tab %q, actual %+v", expected.FilePath, subject.detailState.activeTab)
	}
	tab, ok := subject.detailState.rawFileTabs.tabFor(expected.FilePath)
	if !ok || tab.status != rawFileTabLoading {
		t.Fatalf("expected a loading tab, actual %+v (found %v)", tab, ok)
	}
}

func TestApplyViewRawFileRequested_GivenTabAlreadyOpen_WhenRequestedAgain_ThenItRefocusesWithoutLoadCmd(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	actual := subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	if len(actual) != 0 {
		t.Fatalf("expected no commands, actual %d", len(actual))
	}
	if len(subject.detailState.rawFileTabs.tabs) != 1 {
		t.Fatalf("expected 1 tab, actual %d", len(subject.detailState.rawFileTabs.tabs))
	}
	if !subject.detailState.activeTab.isRawFile() {
		t.Fatalf("expected the raw tab active, actual %+v", subject.detailState.activeTab)
	}
	// A refocus keeps the issued load ID, so the running load still settles.
	tab, _ := subject.detailState.rawFileTabs.tabFor("internal/tui/new name.go")
	if tab.loadID != 1 {
		t.Fatalf("expected the tab to keep load ID 1, actual %d", tab.loadID)
	}
	if subject.detailState.lastRawFileLoadID != 1 {
		t.Fatalf("expected the counter to stay at 1, actual %d", subject.detailState.lastRawFileLoadID)
	}
}

func TestApplyViewRawFileRequested_GivenSummaryWithoutRepository_WhenRequested_ThenNoTabOpens(t *testing.T) {
	// GIVEN
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.navigationState.reviewSession.summary.Repository = githubdomain.Repository{}

	// WHEN
	actual := subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	// THEN
	if len(actual) != 0 {
		t.Fatalf("expected no commands, actual %d", len(actual))
	}
	if actual := len(subject.detailState.rawFileTabs.tabs); actual != 0 {
		t.Fatalf("expected no raw tabs, actual %d", actual)
	}
	if subject.detailState.activeTab.isRawFile() {
		t.Fatalf("expected the active tab to stay fixed, actual %+v", subject.detailState.activeTab)
	}
}

func TestActionContext_GivenRawFileTabActive_WhenResolving_ThenTheDescriptionIsHidden(t *testing.T) {
	// GIVEN
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	given_reviewModeDetailCursorOnLineContaining(t, gui, subject, "old line")

	// WHEN
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	actual := subject.actionContext()

	// THEN
	if !actual.ActiveRawFileTab {
		t.Fatal("expected the raw file tab flag, actual false")
	}
	if actual.ActiveDetailTab != DescriptionDetailTab {
		t.Fatalf("expected the mapped detail tab %v, actual %v", DescriptionDetailTab, actual.ActiveDetailTab)
	}
	if actual.ShowsPullRequestDescription() {
		t.Fatal("expected the description hidden behind the raw tab, actual shown")
	}
}

func TestApplyCloseRawFileTabRequested_GivenRawTabActive_WhenRequested_ThenItClosesTheTabAndMovesFocus(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})

	actual := subject.applyCloseRawFileTabRequested(MsgCloseRawFileTabRequested{})

	if len(actual) != 0 {
		t.Fatalf("expected no commands, actual %d", len(actual))
	}
	if _, ok := subject.detailState.rawFileTabs.tabFor("internal/tui/new name.go"); ok {
		t.Fatal("expected the tab closed, actual present")
	}
	// Review mode: the first tab of the review tab bar is Changes.
	expected := fixedDetailTab(ChangesDetailTab)
	if subject.detailState.activeTab != expected {
		t.Fatalf("expected active tab %v, actual %+v", expected, subject.detailState.activeTab)
	}
}

func TestApplyCloseRawFileTabRequested_GivenFixedTabActive_WhenRequested_ThenItDoesNothing(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	subject.detailState.activeTab = fixedDetailTab(DescriptionDetailTab)

	actual := subject.applyCloseRawFileTabRequested(MsgCloseRawFileTabRequested{})

	if len(actual) != 0 {
		t.Fatalf("expected no commands, actual %d", len(actual))
	}
	if _, ok := subject.detailState.rawFileTabs.tabFor("internal/tui/new name.go"); !ok {
		t.Fatal("expected the tab kept, actual closed")
	}
}

func TestCurrentRawFileActions_GivenReviewFileRowSelected_WhenBuildingPopupActions_ThenViewRawFileIsShownAndCloseIsHidden(t *testing.T) {
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1

	_, viewOK := subject.currentViewRawFileAction()
	_, closeOK := subject.currentCloseRawFileTabAction()

	expectedView := true
	expectedClose := false
	if viewOK != expectedView {
		t.Fatalf("expected view action %v, actual %v", expectedView, viewOK)
	}
	if closeOK != expectedClose {
		t.Fatalf("expected close action %v, actual %v", expectedClose, closeOK)
	}
}

func given_browserChangesProgramForRawFileTests(t *testing.T, gui *gocui.Gui) *Program {
	t.Helper()

	loader := &fakePullRequestDetailLoader{
		details: map[string]githubcli.PullRequestDetail{"acme/widgets#42": given_pullRequestDetailForChangesInlineCommentTests()},
		diffs:   map[string]githubcli.PullRequestDiff{"acme/widgets#42": given_reviewSessionPullRequestDiff()},
	}
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), loader)
	subject.configureGUI(gui)
	given_browserChangesDetailFocusForInlineComment(t, gui, subject)
	return subject
}

func given_reviewModeProgramForRawFileTests(t *testing.T, mode reviewSessionMode) *Program {
	t.Helper()

	model := given_model()
	model.FocusPullRequestsView()
	subject := NewProgramWithModel(model)
	files := []reviewDiffFile{
		{Path: "internal/tui/new name.go", PreviousPath: "internal/tui/old.go", ChangeType: reviewDiffChangeTypeRenamed},
		{Path: "internal/tui/deleted.go", ChangeType: reviewDiffChangeTypeRemoved},
		{Path: "assets/image.png", Placeholder: "Binary file"},
	}
	subject.navigationState.reviewSession = reviewSessionState{
		active: true,
		mode:   mode,
		summary: githubcli.ToDomainPullRequestSummary(githubcli.PullRequest{
			Number:     42,
			Repository: githubcli.Repository{NameWithOwner: "acme/widgets"},
		}),
	}
	subject.pullRequestDiffCache["acme/widgets#42"] = pullRequestDiffResult{data: reviewDiffData{Files: files, FileTree: buildReviewDiffFileTree(files)}}
	if mode == reviewSessionModeStory {
		subject.navigationState.reviewSession.story = buildReviewStoryData(story.Review{Chapters: []story.Chapter{{
			ID: "chapter", Title: "Changes", Files: []string{files[0].Path, files[1].Path, files[2].Path},
		}}}, files)
	}
	return subject
}
