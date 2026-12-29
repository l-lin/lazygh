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
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/new name.go", Content: "raw review content"})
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
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/render.go", Content: "raw browser content"})
	// WHEN
	actual := subject.currentDetailDocument(nil)
	// THEN
	if !strings.Contains(string(actual.text), "raw browser content") {
		t.Fatalf("expected raw browser content, actual %q", string(actual.text))
	}
}
