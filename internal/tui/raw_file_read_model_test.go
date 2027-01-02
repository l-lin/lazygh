package tui

import (
	"strings"
	"testing"
)

func given_rawFileTab(pullRequestKey, filePath string, status rawFileTabStatus) rawFileTab {
	return rawFileTab{pullRequestKey: pullRequestKey, filePath: filePath, status: status}
}

func TestDetailReadModel_GivenRawFileTabLoading_WhenBuildingDocument_ThenItShowsTheLoadingSpinner(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "src/a.go", rawFileTabLoading)
	subject := detailReadModel{width: 40, loadingSpinner: "⠧", rawFileTab: tab, rawFileTabKnown: true}
	// WHEN
	actual := subject.document()
	// THEN
	expected := "⠧"
	if actualText := strings.TrimSpace(string(actual.text)); actualText != expected {
		t.Fatalf("expected loading line %q, actual %q", expected, actualText)
	}
}

func TestDetailReadModel_GivenRawFileTabReady_WhenBuildingDocument_ThenItShowsThePlainContent(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "src/a.go", rawFileTabReady)
	tab.content = "package main\n\nfunc main() {}"
	subject := detailReadModel{width: 40, wordWrapEnabled: false, rawFileTab: tab, rawFileTabKnown: true}
	// WHEN
	actual := subject.document()
	// THEN
	expected := "package main\n\nfunc main() {}"
	if actualText := string(actual.text); actualText != expected {
		t.Fatalf("expected raw content %q, actual %q", expected, actualText)
	}
}

func TestDetailReadModel_GivenRawFileTabFailed_WhenBuildingDocument_ThenItShowsTheErrorMessage(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "src/a.go", rawFileTabFailed)
	tab.errorMessage = "gh: file not found"
	subject := detailReadModel{width: 40, rawFileTab: tab, rawFileTabKnown: true}
	// WHEN
	actual := subject.document()
	// THEN
	expected := "gh: file not found"
	if actualText := strings.TrimSpace(string(actual.text)); actualText != expected {
		t.Fatalf("expected error message %q, actual %q", expected, actualText)
	}
}

func TestDetailReadModel_GivenBinaryRawFileTab_WhenBuildingDocument_ThenItShowsTheBinaryPlaceholder(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "logo.png", rawFileTabReady)
	tab.content = rawFileBinaryPlaceholderMessage
	subject := detailReadModel{width: 40, rawFileTab: tab, rawFileTabKnown: true}
	// WHEN
	actual := subject.document()
	// THEN
	if !strings.Contains(string(actual.text), rawFileBinaryPlaceholderMessage) {
		t.Fatalf("expected binary placeholder %q, actual %q", rawFileBinaryPlaceholderMessage, string(actual.text))
	}
}

func TestDetailReadModel_GivenRawTabActiveDuringReviewDiff_WhenBuildingDocument_ThenTheRawContentWins(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "src/a.go", rawFileTabReady)
	tab.content = "raw content marker"
	subject := detailReadModel{
		width:                   40,
		rawFileTab:              tab,
		rawFileTabKnown:         true,
		reviewSession:           reviewSessionReadModel{active: true, mainContentKind: MainContentKindReviewDiff},
		reviewDiffDocument:      newDetailDocumentWithWrap("review diff marker", 40, false),
		reviewDiffDocumentKnown: true,
	}
	// WHEN
	actual := subject.document()
	// THEN
	actualText := string(actual.text)
	if strings.Contains(actualText, "review diff marker") {
		t.Fatalf("expected the raw document to win, actual review diff content %q", actualText)
	}
	if !strings.Contains(actualText, "raw content marker") {
		t.Fatalf("expected raw content marker, actual %q", actualText)
	}
}

func TestDetailReadModel_GivenRawTabActiveDuringReviewDiff_WhenBuildingContent_ThenTheRawContentWins(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "src/a.go", rawFileTabReady)
	tab.content = "raw content marker"
	subject := detailReadModel{
		width:           40,
		rawFileTab:      tab,
		rawFileTabKnown: true,
		reviewSession:   reviewSessionReadModel{active: true, mainContentKind: MainContentKindReviewDiff},
	}
	// WHEN
	actual := subject.content()
	// THEN
	expected := "raw content marker"
	if actual != expected {
		t.Fatalf("expected content %q, actual %q", expected, actual)
	}
}

func TestDetailReadModel_GivenRawFileTabReady_WhenBuildingDocumentCacheKey_ThenItUsesTheRawVariant(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "src/a.go", rawFileTabReady)
	subject := detailReadModel{width: 40, rawFileTab: tab, rawFileTabKnown: true}
	// WHEN
	actual, ok := subject.documentCacheKey()
	// THEN
	if !ok {
		t.Fatal("expected a document cache key, actual none")
	}
	expected := pullRequestDetailDocumentCacheKey{pullRequestKey: "acme/widgets#42", tab: DescriptionDetailTab, variant: "raw:src/a.go", width: 40}
	if actual != expected {
		t.Fatalf("expected cache key %+v, actual %+v", expected, actual)
	}
}

func TestDetailReadModel_GivenRawFileTabLoading_WhenBuildingDocumentCacheKey_ThenItIsNotCached(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "src/a.go", rawFileTabLoading)
	subject := detailReadModel{width: 40, rawFileTab: tab, rawFileTabKnown: true}
	// WHEN
	_, ok := subject.documentCacheKey()
	// THEN
	expected := false
	if ok != expected {
		t.Fatalf("expected cache key %v while loading, actual %v", expected, ok)
	}
}

func TestDetailReadModel_GivenRawFileTabActive_WhenDerivingIdentity_ThenItNamesTheRawFile(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "src/a.go", rawFileTabReady)
	subject := detailReadModel{rawFileTab: tab, rawFileTabKnown: true}
	// WHEN
	actual := subject.identity()
	// THEN
	expected := "raw:acme/widgets#42:src/a.go"
	if actual != expected {
		t.Fatalf("expected identity %q, actual %q", expected, actual)
	}
}

func TestCurrentDetailDocument_GivenRawTabActiveDuringReview_WhenRendering_ThenItShowsTheRawContent(t *testing.T) {
	// GIVEN
	subject := given_reviewModeProgramForRawFileTests(t, reviewSessionModeDiff)
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.detailState.wrapWidth = 80
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	loadID := given_issuedRawFileLoadID(t, subject, "internal/tui/new name.go")
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/new name.go", LoadID: loadID, Content: "raw review content"})
	// WHEN
	actual := subject.currentDetailDocument(nil)
	// THEN
	if !strings.Contains(string(actual.text), "raw review content") {
		t.Fatalf("expected raw review content, actual %q", string(actual.text))
	}
}

func TestCurrentDetailDocument_GivenRawTabActiveInBrowser_WhenRendering_ThenItShowsTheRawContent(t *testing.T) {
	// GIVEN
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	given_reviewModeDetailCursorOnLineContaining(t, gui, subject, "old line")
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	loadID := given_issuedRawFileLoadID(t, subject, "internal/tui/render.go")
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/render.go", LoadID: loadID, Content: "raw browser content"})
	// WHEN
	actual := subject.currentDetailDocument(nil)
	// THEN
	if !strings.Contains(string(actual.text), "raw browser content") {
		t.Fatalf("expected raw browser content, actual %q", string(actual.text))
	}
}

// given_reviewModeRawTabProgram opens a raw tab on a review whose selected
// file carries an inline thread. The threaded diff makes the raw guard
// observable: without it, folding and toggling would mutate that thread and
// an inline comment would bind raw text to a diff row.
func given_reviewModeRawTabProgram(t *testing.T, mode reviewSessionMode) *Program {
	t.Helper()

	subject := given_reviewModeProgramForRawFileTests(t, mode)
	subject.pullRequestDiffCache["acme/widgets#42"] = pullRequestDiffResult{
		data: buildReviewDiffData(given_reviewSessionPullRequestDiffWithComments()),
	}
	subject.navigationState.reviewSession.selectedFileTreeRow = 1
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	return subject
}

// given_reviewThreadedRawFileDelivered loads ready raw content over the
// threaded review of given_reviewModeRawTabProgram. The completion carries
// the load ID issued by the open request.
func given_reviewThreadedRawFileDelivered(t *testing.T, subject *Program) *Program {
	t.Helper()

	loadID := given_issuedRawFileLoadID(t, subject, "internal/tui/render.go")
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/render.go", LoadID: loadID, Content: "raw review content\nline two\n"})
	return subject
}

// reviewThreadRenderedRow returns the first rendered row that carries a
// thread, so a test can put the cursor on a real inline comment.
func reviewThreadRenderedRow(t *testing.T, subject *Program) int {
	t.Helper()

	file, ok := subject.selectedReviewSessionDiffFile()
	if !ok {
		t.Fatal("expected a selected diff file, actual none")
	}
	for index, row := range subject.currentReviewDiffRenderedRows(file, 80) {
		if row.Thread != nil {
			return index
		}
	}
	t.Fatal("expected a rendered thread row, actual none")
	return -1
}

func TestCurrentReviewDiffCursorContext_GivenRawTabDisplayed_WhenReadingContext_ThenNoDiffRowsAreReturned(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))

	// WHEN
	_, ok := subject.currentReviewDiffCursorContext()

	// THEN
	expected := false
	if ok != expected {
		t.Fatalf("expected no review diff context, actual %v", expected)
	}
}

func TestCurrentDetailCursorReadModel_GivenRawTabDisplayed_WhenReadingModel_ThenOnlyTheSelectionIsPopulated(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))

	// WHEN
	model := subject.currentDetailCursorReadModel()

	// THEN
	if model.reviewDiffKnown {
		t.Fatalf("expected no review diff context, actual known with %d rows", len(model.reviewDiffRenderedRows))
	}
	if model.descriptionKnown {
		t.Fatalf("expected no description context, actual known")
	}
	if !strings.Contains(string(model.selection.document.text), "raw review content") {
		t.Fatalf("expected the raw document, actual %q", string(model.selection.document.text))
	}
}

func TestBuildDetailReadModel_GivenRawTabDisplayed_WhenReadingModel_ThenReviewDiffInputsAreSkipped(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))

	// WHEN
	model := subject.buildDetailReadModel(80, true)

	// THEN
	if !model.rawFileTabKnown {
		t.Fatalf("expected the raw tab to be known, actual unknown")
	}
	if model.reviewDiffDocumentKnown {
		t.Fatalf("expected no review diff document, actual known")
	}
}

func TestCurrentDetailImageSourceReadModel_GivenRawTabDisplayed_WhenReadingModel_ThenNoImageSourceExists(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeDiff))

	// WHEN
	model := subject.currentDetailImageSourceReadModel()

	// THEN
	if model.reviewModeActive {
		t.Fatalf("expected an empty image source model, actual review mode active")
	}
}

// The raw guard must hold for every raw tab status. A loading tab has no
// content yet and a failed tab carries an error message, but neither may
// expose diff rows.
func TestCurrentDetailCursorReadModel_GivenRawTabStatus_WhenReadingModel_ThenDiffContextStaysEmpty(t *testing.T) {
	for _, status := range []rawFileTabStatus{rawFileTabLoading, rawFileTabReady, rawFileTabFailed} {
		// GIVEN
		subject := given_reviewModeRawTabProgram(t, reviewSessionModeDiff)
		tabs := subject.detailState.rawFileTabs
		tabs.tabs[0].status = status
		tabs.tabs[0].errorMessage = "gh: not found"
		if status == rawFileTabReady {
			tabs.tabs[0].content = "raw content"
		}
		subject.detailState.rawFileTabs = tabs

		// WHEN
		model := subject.currentDetailCursorReadModel()

		// THEN
		if model.reviewDiffKnown {
			t.Fatalf("status %d: expected no review diff context, actual known", status)
		}
	}
}

func TestBuildDetailReadModel_GivenStoryReviewRawTabDisplayed_WhenReadingModel_ThenTheRawTabWins(t *testing.T) {
	// GIVEN
	subject := given_reviewThreadedRawFileDelivered(t, given_reviewModeRawTabProgram(t, reviewSessionModeStory))

	// WHEN
	model := subject.buildDetailReadModel(80, true)
	document := subject.currentDetailDocument(nil)

	// THEN
	if !model.rawFileTabKnown {
		t.Fatalf("expected the raw tab to be known, actual unknown")
	}
	if model.reviewDiffDocumentKnown {
		t.Fatalf("expected no review diff document, actual known")
	}
	if !strings.Contains(string(document.text), "raw review content") {
		t.Fatalf("expected raw content, actual %q", string(document.text))
	}
}

func TestBuildDetailReadModel_GivenLoadingRawTab_WhenBuildingModel_ThenTheDocumentShowsTheSpinner(t *testing.T) {
	// GIVEN a raw tab that has not settled yet
	subject := given_reviewModeRawTabProgram(t, reviewSessionModeDiff)

	// WHEN the detail model builds the raw document
	model := subject.buildDetailReadModel(80, true)
	document := model.document()

	// THEN the loading pane shows the spinner frame, not an empty document
	expected := strings.TrimSpace(subject.loadingSpinnerFrame())
	if actual := strings.TrimSpace(string(document.text)); actual != expected {
		t.Fatalf("expected spinner %q, actual %q", expected, actual)
	}
}
