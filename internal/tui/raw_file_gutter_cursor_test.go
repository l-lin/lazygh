package tui

import (
	"strings"
	"testing"
)

func TestDetailReadModel_GivenGoRawFileTab_WhenBuildingDocument_ThenItStoresTheLineNumberGutterAsANonSelectablePrefix(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "src/main.go", rawFileTabReady)
	tab.content = "package main\n\nfunc main() {}\n"
	subject := detailReadModel{width: 40, wordWrapEnabled: false, rawFileTab: tab, rawFileTabKnown: true}
	// WHEN
	actual := subject.document()
	// THEN
	lineIndex, actualLine := given_detailDocumentLineContaining(t, actual, "func main() {}")
	if actual := actualLine; actual != "func main() {}" {
		t.Fatalf("expected raw body line %q, actual %q", "func main() {}", actual)
	}
	actualPrefix := string(actual.prefixLines[lineIndex].runes)
	if actualPrefix == "" {
		t.Fatal("expected a raw file gutter prefix")
	}
	if !strings.HasSuffix(actualPrefix, "│") {
		t.Fatalf("expected raw gutter prefix to end with %q, actual %q", "│", actualPrefix)
	}
	if !strings.Contains(actualPrefix, "3") {
		t.Fatalf("expected raw gutter prefix to hold line number 3, actual %q", actualPrefix)
	}
}

func TestRawFileCursor_GivenGutterLineAtLogicalColumnZero_WhenRendering_ThenTheVisibleCursorStartsAfterTheGutterAndCannotMoveIntoIt(t *testing.T) {
	// GIVEN
	gui := given_headlessGui(t)
	defer gui.Close()
	subject := given_browserChangesProgramForRawFileTests(t, gui)
	subject.applyViewRawFileRequested(MsgViewRawFileRequested{})
	loadID := given_issuedRawFileLoadID(t, subject, "internal/tui/render.go")
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "internal/tui/render.go", LoadID: loadID, Content: "package main\n\nfunc main() {}\n"})

	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	document := subject.currentDetailDocument(detailView)
	lineIndex, _ := given_detailDocumentLineContaining(t, document, "func main() {}")
	subject.detailState.viewState.cursor = detailPosition{line: lineIndex, column: 0}
	subject.detailState.viewState.preferredColumn = 0
	subject.syncDetailViewState(document, detailView.InnerHeight())
	subject.detailState.viewState.sync(document, detailView.InnerHeight())
	then_noError(t, subject.refreshDetailView(gui))

	// WHEN
	expectedCursorX := len(document.prefixLines[lineIndex].runes)
	actualCursorX, _ := detailView.Cursor()

	// THEN
	if actualCursorX != expectedCursorX {
		t.Fatalf("expected raw file cursor x %d, actual %d", expectedCursorX, actualCursorX)
	}
	if subject.detailState.viewState.cursor.column != 0 {
		t.Fatalf("expected logical raw cursor column %d, actual %d", 0, subject.detailState.viewState.cursor.column)
	}

	handler := given_handlerForBinding(t, subject.keybindingSpecs(), viewDetailName, '0')
	then_noError(t, handler(gui, detailView))

	actualCursorX, _ = detailView.Cursor()
	if actualCursorX != expectedCursorX {
		t.Fatalf("expected raw file cursor x %d after moving to row start, actual %d", expectedCursorX, actualCursorX)
	}
	if subject.detailState.viewState.cursor.column != 0 {
		t.Fatalf("expected logical raw cursor column %d after moving to row start, actual %d", 0, subject.detailState.viewState.cursor.column)
	}
}
