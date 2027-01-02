package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jesseduffield/gocui"
	githubdomain "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/githubcli"
)

func TestReviewDiffDetailDocument_GivenRenderedDiffRows_WhenBuildingTheDocument_ThenItStoresTheLineNumberGutterAsANonSelectablePrefix(t *testing.T) {
	file := buildReviewDiffData(given_reviewSessionPullRequestDiff()).Files[0]
	renderedRows := buildReviewDiffRenderedRows(file, nil, 96)

	document := newReviewDiffDetailDocument(renderedRows, 96)
	lineIndex, actualLine := given_detailDocumentLineContaining(t, document, "-old line")

	if actual := actualLine; actual != "-old line" {
		t.Fatalf("expected diff body line %q, actual %q", "-old line", actual)
	}
	actualPrefix := string(document.prefixLines[lineIndex].runes)
	if actualPrefix == "" {
		t.Fatal("expected a diff gutter prefix")
	}
	if actualPrefix == "-old line" {
		t.Fatalf("expected the gutter prefix to stay outside the selectable text, actual %q", actualPrefix)
	}
	if !strings.HasSuffix(actualPrefix, "│") {
		t.Fatalf("expected diff gutter prefix to end with %q, actual %q", "│", actualPrefix)
	}
	rowIndex := document.lineStartRows[lineIndex]
	if actual := document.rowSelectionText(rowIndex, rowIndex); actual != "-old line" {
		t.Fatalf("expected selectable row text %q, actual %q", "-old line", actual)
	}
}

func TestReviewDiffDetailDocument_GivenRenderedDiffRows_WhenSearching_ThenItIgnoresTheLineNumberGutter(t *testing.T) {
	file := buildReviewDiffData(given_reviewSessionPullRequestDiff()).Files[0]
	renderedRows := buildReviewDiffRenderedRows(file, nil, 96)

	document := newReviewDiffDetailDocument(renderedRows, 96)

	if actual := len(document.searchMatches("2 :")); actual != 0 {
		t.Fatalf("expected no gutter search matches, actual %d", actual)
	}
	if actual := len(document.searchMatches("old line")); actual != 1 {
		t.Fatalf("expected one body search match, actual %d", actual)
	}
}

func TestBrowserChangesCursor_GivenDiffLineAtLogicalColumnZero_WhenRendering_ThenTheVisibleCursorStartsAfterTheGutterAndCannotMoveIntoIt(t *testing.T) {
	loader := &fakePullRequestDetailLoader{
		details: map[string]githubcli.PullRequestDetail{"acme/widgets#42": given_pullRequestDetailForChangesInlineCommentTests()},
		diffs:   map[string]githubcli.PullRequestDiff{"acme/widgets#42": given_reviewSessionPullRequestDiff()},
	}
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), loader)
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	given_browserChangesDetailCursorOnLineContaining(t, gui, subject, "+new line")

	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	document := subject.currentDetailDocument(detailView)
	lineIndex, _ := given_detailDocumentLineContaining(t, document, "+new line")
	expectedCursorX := len(document.prefixLines[lineIndex].runes)

	actualCursorX, _ := detailView.Cursor()
	if actualCursorX != expectedCursorX {
		t.Fatalf("expected browser changes cursor x %d, actual %d", expectedCursorX, actualCursorX)
	}
	if subject.detailState.viewState.cursor.column != 0 {
		t.Fatalf("expected logical diff cursor column %d, actual %d", 0, subject.detailState.viewState.cursor.column)
	}

	handler := given_handlerForBinding(t, subject.keybindingSpecs(), viewDetailName, '0')
	actualErr = handler(gui, detailView)
	then_noError(t, actualErr)

	actualCursorX, _ = detailView.Cursor()
	if actualCursorX != expectedCursorX {
		t.Fatalf("expected browser changes cursor x %d after moving to row start, actual %d", expectedCursorX, actualCursorX)
	}
	if subject.detailState.viewState.cursor.column != 0 {
		t.Fatalf("expected logical diff cursor column %d after moving to row start, actual %d", 0, subject.detailState.viewState.cursor.column)
	}
}

func TestReviewDiffCursor_GivenDiffLineAtLogicalColumnZero_WhenRendering_ThenTheVisibleCursorStartsAfterTheGutterAndCannotMoveIntoIt(t *testing.T) {
	loader := &fakePullRequestDetailLoader{
		startReviewID: "PRR_pending",
		diffs: map[string]githubcli.PullRequestDiff{
			"acme/widgets#42": given_reviewSessionPullRequestDiff(),
		},
	}
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), loader)
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = given_startingReviewMode(t, gui, subject)
	then_noError(t, actualErr)
	actualErr = subject.focusDetailView(gui, nil)
	then_noError(t, actualErr)
	given_reviewModeDetailCursorOnLineContaining(t, gui, subject, "+new line")

	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	document := subject.currentDetailDocument(detailView)
	lineIndex, _ := given_detailDocumentLineContaining(t, document, "+new line")
	expectedCursorX := len(document.prefixLines[lineIndex].runes)

	actualCursorX, _ := detailView.Cursor()
	if actualCursorX != expectedCursorX {
		t.Fatalf("expected review diff cursor x %d, actual %d", expectedCursorX, actualCursorX)
	}
	if subject.detailState.viewState.cursor.column != 0 {
		t.Fatalf("expected logical diff cursor column %d, actual %d", 0, subject.detailState.viewState.cursor.column)
	}

	handler := given_handlerForBinding(t, subject.keybindingSpecs(), viewDetailName, '0')
	actualErr = handler(gui, detailView)
	then_noError(t, actualErr)

	actualCursorX, _ = detailView.Cursor()
	if actualCursorX != expectedCursorX {
		t.Fatalf("expected review diff cursor x %d after moving to row start, actual %d", expectedCursorX, actualCursorX)
	}
	if subject.detailState.viewState.cursor.column != 0 {
		t.Fatalf("expected logical diff cursor column %d after moving to row start, actual %d", 0, subject.detailState.viewState.cursor.column)
	}
}

func TestBrowserConversationDetailDocument_GivenRenderedDiffPreviewLines_WhenSplitting_ThenTheFullBodyStaysSelectable(t *testing.T) {
	tests := []struct {
		name         string
		previewLine  diffPreviewLine
		expectedBody string
	}{
		{name: "addition", previewLine: diffPreviewLine{kind: diffPreviewAdditionLine, text: "abc", rightLine: 1}, expectedBody: "abc"},
		{name: "deletion", previewLine: diffPreviewLine{kind: diffPreviewDeletionLine, text: "xyz", leftLine: 1}, expectedBody: "xyz"},
		{name: "context", previewLine: diffPreviewLine{kind: diffPreviewContextLine, text: "same", leftLine: 2, rightLine: 2}, expectedBody: "same"},
		{name: "empty body", previewLine: diffPreviewLine{kind: diffPreviewContextLine, text: "", leftLine: 3, rightLine: 3}, expectedBody: ""},
		{name: "leading spaces", previewLine: diffPreviewLine{kind: diffPreviewAdditionLine, text: "  indented", rightLine: 4}, expectedBody: "  indented"},
		{name: "wide first rune", previewLine: diffPreviewLine{kind: diffPreviewAdditionLine, text: "消消码", rightLine: 5}, expectedBody: "消消码"},
	}

	for _, test := range tests {
		for _, withRail := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/rail=%v", test.name, withRail), func(t *testing.T) {
				// GIVEN a rendered diff preview line, with and without the
				// conversation timeline rail prefix.
				line := renderDiffPreviewLine("a.txt", test.previewLine, 1, nil)
				if withRail {
					line = renderPullRequestCommitTimelineLine(renderPullRequestCommitTimelineRailPrefix(), line)
				}

				// WHEN the conversation document splits the line
				actual := browserConversationDetailDocumentLine(firstStyledTextLineFromText(line))

				// THEN the prefix ends at the separator and the body keeps
				// every rune after it.
				if prefix := string(actual.prefix.runes); !strings.HasSuffix(prefix, "│") {
					t.Fatalf("expected the prefix to end with %q, actual %q", "│", prefix)
				}
				if actualBody := string(actual.body.runes); actualBody != test.expectedBody {
					t.Fatalf("expected body %q, actual %q", test.expectedBody, actualBody)
				}

				// AND the full body stays searchable and selectable.
				document := newBrowserConversationDetailDocument(line, 80, false)
				if test.expectedBody == "" {
					return
				}
				if matches := document.searchMatches(test.expectedBody); len(matches) != 1 {
					t.Fatalf("expected one search match for %q, actual %d", test.expectedBody, len(matches))
				}
				rowIndex := document.lineStartRows[0]
				if actualSelection := document.rowSelectionText(rowIndex, rowIndex); actualSelection != test.expectedBody {
					t.Fatalf("expected selectable text %q, actual %q", test.expectedBody, actualSelection)
				}
			})
		}
	}
}

func given_browserChangesDetailCursorOnLineContaining(t *testing.T, gui *gocui.Gui, subject *Program, segment string) {
	t.Helper()

	given_browserChangesDetailFocusForInlineComment(t, gui, subject)

	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	document := subject.currentDetailDocument(detailView)
	subject.syncDetailViewState(document, detailView.InnerHeight())
	lineIndex, _ := given_detailDocumentLineContaining(t, document, segment)
	subject.detailState.viewState.cursor = detailPosition{line: lineIndex, column: 0}
	subject.detailState.viewState.preferredColumn = 0
	subject.detailState.viewState.sync(document, detailView.InnerHeight())
	actualErr = subject.refreshDetailView(gui)
	then_noError(t, actualErr)
}

func TestGutterCursorBindings_GivenProgram_WhenListingTheDetailKeymaps_ThenTheLeftMotionStillUsesTheNormalBinding(t *testing.T) {
	subject := NewProgramWithModel(given_model())

	then_bindingExists(t, subject.keybindingSpecs(), keybindingSpec{viewName: viewDetailName, key: 'h', handler: subject.moveDetailCursorLeft})
	then_bindingExists(t, subject.keybindingSpecs(), keybindingSpec{viewName: viewDetailName, key: gocui.KeyArrowLeft, handler: subject.moveDetailCursorLeft})
}

func TestReviewDiffDetailDocument_GivenInlineThreadRows_WhenBuildingTheDocument_ThenTheThreadRailIsANonSelectablePrefix(t *testing.T) {
	// GIVEN a rendered diff whose inline thread rows carry the gutter rail
	file := reviewDiffFile{
		Path: "main.go",
		Hunks: []reviewDiffHunk{{
			Header: "@@ -1,2 +1,2 @@\n",
			Lines: []reviewDiffLine{
				{Kind: reviewDiffContextLine, Text: "context", LeftLine: 1, RightLine: 1, Side: reviewDiffLineSideBoth},
				{Kind: reviewDiffAdditionLine, Text: "+added", LeftLine: 0, RightLine: 2, Side: reviewDiffLineSideRight},
			},
		}},
		Threads: []reviewDiffThread{{
			ID:   "thread-1",
			Path: "main.go",
			Line: 2,
			Side: reviewDiffLineSideRight,
			Comments: []githubdomain.PullRequestComment{{
				ID:        "comment-1",
				Body:      "Thread body",
				CreatedAt: "2026-04-20T10:00:00Z",
			}},
		}},
	}
	renderedRows := buildReviewDiffRenderedRows(file, nil, 60)

	// WHEN building the detail document
	document := newReviewDiffDetailDocument(renderedRows, 60)

	// THEN every thread row stores the indent and rail as a non-selectable
	// prefix, and the selectable body starts after the rail.
	threadRowCount := 0
	for lineIndex, renderedRow := range renderedRows {
		isThreadRow := renderedRow.Kind == reviewDiffRenderedRowKindInlineCommentDecoration ||
			renderedRow.Kind == reviewDiffRenderedRowKindInlineCommentHeader ||
			(renderedRow.Kind == reviewDiffRenderedRowKindSpacer && strings.Contains(then_stripAnsiSequences(renderedRow.Text), "│"))
		if !isThreadRow {
			continue
		}
		threadRowCount++
		if prefix := string(document.prefixLines[lineIndex].runes); !strings.HasSuffix(prefix, "│ ") && !strings.HasSuffix(prefix, "│") {
			t.Fatalf("line %d: expected the thread rail in the non-selectable prefix, actual %q", lineIndex, prefix)
		}
		if strings.HasPrefix(string(document.lines[lineIndex]), " ") {
			t.Fatalf("line %d: expected the selectable body to start after the rail, actual %q", lineIndex, string(document.lines[lineIndex]))
		}
	}
	if threadRowCount == 0 {
		t.Fatal("expected thread rows with a gutter rail prefix")
	}
}

func TestBrowserChangesCursor_GivenInlineThreadRowAtLogicalColumnZero_WhenRendering_ThenTheVisibleCursorStartsAfterTheRailAndCannotMoveIntoIt(t *testing.T) {
	loader := &fakePullRequestDetailLoader{
		details: map[string]githubcli.PullRequestDetail{"acme/widgets#42": given_pullRequestDetailForChangesInlineCommentTests()},
		diffs:   map[string]githubcli.PullRequestDiff{"acme/widgets#42": given_reviewSessionPullRequestDiffWithComments()},
	}
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), loader)
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)

	given_browserChangesDetailCursorOnLineContaining(t, gui, subject, "Render thread")

	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	document := subject.currentDetailDocument(detailView)
	lineIndex, _ := given_detailDocumentLineContaining(t, document, "Render thread")
	// The thread row is a box content row (│ Render thread │). The cursor
	// skips the rail prefix and the left │ border, and rests on the first
	// content character.
	expectedCursorColumn := 1 + commentBoxHorizontalPadding
	expectedCursorX := len(document.prefixLines[lineIndex].runes) + expectedCursorColumn

	actualCursorX, _ := detailView.Cursor()
	if actualCursorX != expectedCursorX {
		t.Fatalf("expected thread row cursor x %d, actual %d", expectedCursorX, actualCursorX)
	}
	if subject.detailState.viewState.cursor.column != expectedCursorColumn {
		t.Fatalf("expected logical thread cursor column %d, actual %d", expectedCursorColumn, subject.detailState.viewState.cursor.column)
	}

	handler := given_handlerForBinding(t, subject.keybindingSpecs(), viewDetailName, '0')
	actualErr = handler(gui, detailView)
	then_noError(t, actualErr)

	actualCursorX, _ = detailView.Cursor()
	if actualCursorX != expectedCursorX {
		t.Fatalf("expected thread row cursor x %d after moving to row start, actual %d", expectedCursorX, actualCursorX)
	}
	if subject.detailState.viewState.cursor.column != expectedCursorColumn {
		t.Fatalf("expected logical thread cursor column %d after moving to row start, actual %d", expectedCursorColumn, subject.detailState.viewState.cursor.column)
	}
}

func TestDetailDocument_GivenWideRunesInPrefix_WhenMeasuringTheCursor_ThenItCountsDisplayColumns(t *testing.T) {
	// GIVEN a document whose prefix holds wide runes
	given_lines := []detailDocumentLine{{
		prefix: styledTextLine{runes: []rune("消消")},
		body:   styledTextLine{runes: []rune("abc")},
	}}
	given_document := newDetailDocumentFromLines(given_lines, 80, false)

	// WHEN the visual column of the first body rune is measured
	actual := given_document.visualScreenColumnForPosition(detailPosition{line: 0, column: 0})

	// THEN the prefix counts 4 display columns, not 2 runes
	expected := 4
	if actual != expected {
		t.Fatalf("expected visual column %d, actual %d", expected, actual)
	}
}

func TestReviewDiffDetailDocument_GivenWideLeftCell_WhenSearchingAndSelecting_ThenTheRightBodyStaysIntact(t *testing.T) {
	// GIVEN a split pair with a wide deletion on the left and a plain addition
	given_file := given_splitViewModifiedFile()
	given_pair := reviewDiffSplitRow{
		Left:       reviewDiffLine{Kind: reviewDiffDeletionLine, Text: "消消", LeftLine: 1, Side: reviewDiffLineSideLeft},
		HasLeft:    true,
		LeftIndex:  0,
		Right:      reviewDiffLine{Kind: reviewDiffAdditionLine, Text: "abc", RightLine: 1, Side: reviewDiffLineSideRight},
		HasRight:   true,
		RightIndex: 1,
	}
	given_rows := reviewDiffSplitRenderedRows(given_file, given_pair, reviewDiffSplitLayoutSplit, 2, 100, true, nil, false)
	given_document := newReviewDiffDetailDocumentWithWordWrap(given_rows, 100, true)
	lineIndex, _ := given_detailDocumentLineContaining(t, given_document, "abc")

	// WHEN the body is searched and selected
	if matches := given_document.searchMatches("abc"); len(matches) != 1 {
		t.Fatalf("expected one search match, actual %d", len(matches))
	}
	rowIndex := given_document.lineStartRows[lineIndex]
	actual := given_document.rowSelectionText(rowIndex, rowIndex)

	// THEN the selectable body holds the sign and every rune
	expected := "+abc"
	if actual != expected {
		t.Fatalf("expected selectable %q, actual %q", expected, actual)
	}
}
