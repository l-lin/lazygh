package tui

import (
	"strings"
	"testing"

	"github.com/l-lin/lazygh/internal/githubcli"
)

func TestReviewMode_GivenASelectedFileWithALongDiffLine_WhenBuildingViewZeroDocument_ThenItWrapsTheFileDiffAcrossVisibleLines(t *testing.T) {
	longLine := strings.Repeat("very-long-diff-segment-", 4)
	subject := given_reviewModeProgramWithLongDiffLine(longLine)
	gui := given_headlessGuiWithSize(t, 60, 30)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = given_startingReviewMode(t, gui, subject)
	then_noError(t, actualErr)

	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	document := subject.currentDetailDocument(detailView)
	lineIndex, actualLine := given_detailDocumentLineContaining(t, document, longLine)

	if actual := reviewDiffDocumentRowCountForLine(document, lineIndex); actual < 2 {
		t.Fatalf("expected the long diff line to wrap across multiple rendered rows, actual %d for %q", actual, actualLine)
	}
}

func TestReviewMode_GivenASelectedFileWithALongDiffLineAndDisabledWordWrap_WhenBuildingViewZeroDocument_ThenItKeepsTheFileDiffOnOneRenderedRow(t *testing.T) {
	longLine := strings.Repeat("very-long-diff-segment-", 4)
	subject := given_reviewModeProgramWithLongDiffLine(longLine)
	gui := given_headlessGuiWithSize(t, 60, 30)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = given_startingReviewMode(t, gui, subject)
	then_noError(t, actualErr)
	subject.model.FocusDetailView()
	Update(subject, MsgToggleDetailWordWrapRequested{})
	actualErr = subject.afterStateChange(gui)
	then_noError(t, actualErr)

	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	document := subject.currentDetailDocument(detailView)
	lineIndex, actualLine := given_detailDocumentLineContaining(t, document, longLine)

	if actual := reviewDiffDocumentRowCountForLine(document, lineIndex); actual != 1 {
		t.Fatalf("expected the long diff line to stay on one rendered row with word wrap disabled, actual %d for %q", actual, actualLine)
	}
}

func TestReviewDiffDetailDocument_GivenWrappedDiffLine_WhenRenderingContinuationRows_ThenItKeepsTheLineNumberGutterBlank(t *testing.T) {
	longLine := strings.Repeat("wrapped-gutter-segment-", 4)
	file := given_reviewDiffFileWithLongLine(longLine)
	renderedRows := buildReviewDiffRenderedRows(file, nil, 60)
	document := newReviewDiffDetailDocumentWithWordWrap(renderedRows, 32, true)
	lineIndex, _ := given_detailDocumentLineContaining(t, document, longLine)

	if actual := reviewDiffDocumentRowCountForLine(document, lineIndex); actual < 2 {
		t.Fatalf("expected the long diff line to wrap across multiple rendered rows, actual %d", actual)
	}

	firstRowIndex := document.lineStartRows[lineIndex]
	firstRowText := given_visibleDetailRowText(document, document.rows[firstRowIndex])
	secondRowText := given_visibleDetailRowText(document, document.rows[firstRowIndex+1])

	if !strings.Contains(firstRowText, "│+wrapped-gutter-segment-") {
		t.Fatalf("expected the first wrapped row to keep the visible diff gutter, actual %q", firstRowText)
	}
	if strings.Contains(secondRowText, ":1│") {
		t.Fatalf("expected the continuation row to drop the repeated line numbers, actual %q", secondRowText)
	}
	if !strings.Contains(secondRowText, "│") {
		t.Fatalf("expected the continuation row to keep the gutter separator, actual %q", secondRowText)
	}
}

func TestReviewMode_GivenAnInlineThreadWithALongMarkdownComment_WhenBuildingViewZeroDocument_ThenItWrapsTheThreadBody(t *testing.T) {
	threadBody := strings.Repeat("wrap this review comment ", 18)
	loader := &fakePullRequestDetailLoader{
		startReviewID: "PRR_pending",
		diffs: map[string]githubcli.PullRequestDiff{
			"acme/widgets#42": {
				UnifiedDiff: strings.Join([]string{
					"diff --git a/internal/tui/render.go b/internal/tui/render.go",
					"index 1111111..2222222 100644",
					"--- a/internal/tui/render.go",
					"+++ b/internal/tui/render.go",
					"@@ -1,1 +1,1 @@",
					"+new line",
				}, "\n"),
				Files: []githubcli.PullRequestDiffFile{{Path: "internal/tui/render.go", ChangeType: "modified", Additions: 1}},
				Threads: []githubcli.PullRequestReviewThread{{
					ID:       "thread-1",
					Path:     "internal/tui/render.go",
					Line:     1,
					DiffSide: "RIGHT",
					Comments: []githubcli.PullRequestComment{{
						Author:    &githubcli.PullRequestCommentAuthor{Login: "reviewer-one"},
						Body:      threadBody,
						CreatedAt: "2026-05-05T10:00:00Z",
					}},
				}},
			},
		},
	}
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), loader)
	gui := given_headlessGuiWithSize(t, 60, 30)
	defer gui.Close()
	subject.configureGUI(gui)

	actualErr := subject.layout(gui)
	then_noError(t, actualErr)
	actualErr = given_startingReviewMode(t, gui, subject)
	then_noError(t, actualErr)

	detailView, actualErr := gui.View(viewDetailName)
	then_noError(t, actualErr)
	actualWrappedLineCount := 0
	for _, line := range detailView.BufferLines() {
		if strings.Contains(line, "wrap this review comment") || strings.Contains(line, "review comment") {
			actualWrappedLineCount++
		}
	}
	if actualWrappedLineCount < 2 {
		t.Fatalf("expected the review thread body to wrap onto multiple visible lines, actual %d in %q", actualWrappedLineCount, detailView.Buffer())
	}
}

func given_reviewModeProgramWithLongDiffLine(longLine string) *Program {
	loader := &fakePullRequestDetailLoader{
		startReviewID: "PRR_pending",
		diffs: map[string]githubcli.PullRequestDiff{
			"acme/widgets#42": {
				UnifiedDiff: strings.Join([]string{
					"diff --git a/internal/tui/render.go b/internal/tui/render.go",
					"index 1111111..2222222 100644",
					"--- a/internal/tui/render.go",
					"+++ b/internal/tui/render.go",
					"@@ -1,1 +1,1 @@",
					"+" + longLine,
				}, "\n"),
				Files: []githubcli.PullRequestDiffFile{{Path: "internal/tui/render.go", ChangeType: "modified", Additions: 1}},
			},
		},
	}
	return given_pullRequestCommentProgram(given_pullRequestCommentModel(), loader)
}

func given_reviewDiffFileWithLongLine(longLine string) reviewDiffFile {
	return buildReviewDiffData(githubcli.PullRequestDiff{
		UnifiedDiff: strings.Join([]string{
			"diff --git a/internal/tui/render.go b/internal/tui/render.go",
			"index 1111111..2222222 100644",
			"--- a/internal/tui/render.go",
			"+++ b/internal/tui/render.go",
			"@@ -1,1 +1,1 @@",
			"+" + longLine,
		}, "\n"),
		Files: []githubcli.PullRequestDiffFile{{Path: "internal/tui/render.go", ChangeType: "modified", Additions: 1}},
	}).Files[0]
}

func given_visibleDetailRowText(document detailDocument, row detailWrappedRow) string {
	return string(firstStyledTextLineFromText(renderDetailRow(document, row, nil, detailViewState{})).runes)
}

func reviewDiffDocumentRowCountForLine(document detailDocument, lineIndex int) int {
	count := 0
	for _, row := range document.rows {
		if row.line == lineIndex {
			count++
		}
	}
	return count
}

func TestDetailDocument_GivenPreservedRowLongerThanPane_WhenLookingUpRows_ThenEachRowKeepsItsLastCharacter(t *testing.T) {
	// GIVEN a preserved row longer than the pane followed by a wrappable row
	given_longPreserved := strings.Repeat("x", 50)
	given_wrappable := strings.Repeat("y", 30)
	given_lines := []detailDocumentLine{
		{body: styledTextLine{runes: []rune(given_longPreserved)}, preserveSingleRow: true},
		{body: styledTextLine{runes: []rune(given_wrappable)}},
	}
	given_document := newDetailDocumentFromLines(given_lines, 20, true)

	// WHEN the lookup walks the rows of the preserved line
	preservedRow := given_document.lineStartRows[0]
	actualPreserved := given_document.positionForRow(preservedRow, 1000)
	expectedPreserved := detailPosition{line: 0, column: 49}
	if actualPreserved != expectedPreserved {
		t.Fatalf("expected the preserved row to end at %v, actual %v", expectedPreserved, actualPreserved)
	}
	if actualColumn := given_document.screenColumnForPosition(actualPreserved); actualColumn != 49 {
		t.Fatalf("expected screen column 49 for the preserved row, actual %d", actualColumn)
	}

	// AND the lookup walks the rows of the wrappable line
	wrappedRowCount := reviewDiffDocumentRowCountForLine(given_document, 1)
	expectedWrappedRows := 2
	if wrappedRowCount != expectedWrappedRows {
		t.Fatalf("expected the wrappable line to span %d rows, actual %d", expectedWrappedRows, wrappedRowCount)
	}
	lastRow := given_document.lineStartRows[1] + expectedWrappedRows - 1
	actualLast := given_document.positionForRow(lastRow, 1000)
	expectedLast := detailPosition{line: 1, column: 29}
	if actualLast != expectedLast {
		t.Fatalf("expected the last wrapped row to end at %v, actual %v", expectedLast, actualLast)
	}
}

func TestReviewDiffDetailDocument_GivenUnifiedFallbackRows_WhenWordWrapIsOn_ThenLongLinesWrap(t *testing.T) {
	given_file := given_reviewDiffFileWithLongLine(strings.Repeat("fallback-segment-", 6))
	given_numberWidth := reviewDiffLineNumberWidth(given_file.Hunks)

	// GIVEN the narrow width that forces the unified fallback
	given_width := 50
	given_rows := buildReviewDiffSplitFileContentRows(given_file, nil, given_width, true, given_numberWidth, nil, "")

	// WHEN the document builds with word wrap on
	given_document := newReviewDiffDetailDocumentWithWordWrap(given_rows, given_width, true)
	lineIndex, actualLine := given_detailDocumentLineContaining(t, given_document, "fallback-segment-")

	// THEN the fallback row wraps across visible rows
	if actual := reviewDiffDocumentRowCountForLine(given_document, lineIndex); actual < 2 {
		t.Fatalf("expected the fallback line to wrap, actual %d rows for %q", actual, actualLine)
	}
}

func TestReviewDiffDetailDocument_GivenUnifiedFallbackRows_WhenWordWrapIsOff_ThenLongLinesStayOnOneRow(t *testing.T) {
	given_file := given_reviewDiffFileWithLongLine(strings.Repeat("fallback-segment-", 6))
	given_numberWidth := reviewDiffLineNumberWidth(given_file.Hunks)

	given_width := 50
	given_rows := buildReviewDiffSplitFileContentRows(given_file, nil, given_width, false, given_numberWidth, nil, "")

	given_document := newReviewDiffDetailDocumentWithWordWrap(given_rows, given_width, false)
	lineIndex, _ := given_detailDocumentLineContaining(t, given_document, "fallback-segment-")

	expected := 1
	if actual := reviewDiffDocumentRowCountForLine(given_document, lineIndex); actual != expected {
		t.Fatalf("expected the fallback line to stay on %d row, actual %d", expected, actual)
	}
}

func TestReviewDiffSplitLayoutFor_GivenWidth50_WhenResolvingLayouts_ThenAddedFilesUseOneColumnAndModifiedFilesFallBack(t *testing.T) {
	given_added := given_splitViewFileWithChangeType(reviewDiffChangeTypeAdded)
	given_addedActual := reviewDiffSplitLayoutFor(given_added, 50, reviewDiffLineNumberWidth(given_added.Hunks))
	given_addedExpected := reviewDiffSplitLayoutRightOnly
	if given_addedActual != given_addedExpected {
		t.Fatalf("expected the added file to use one column, actual %d", given_addedActual)
	}

	given_modified := given_splitViewModifiedFile()
	given_modifiedActual := reviewDiffSplitLayoutFor(given_modified, 50, reviewDiffLineNumberWidth(given_modified.Hunks))
	given_modifiedExpected := reviewDiffSplitLayoutUnified
	if given_modifiedActual != given_modifiedExpected {
		t.Fatalf("expected the modified file to fall back, actual %d", given_modifiedActual)
	}
}
