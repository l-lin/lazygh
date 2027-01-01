package tui

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	githubdomain "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/theme"
)

var given_ansiEscapeSequencePattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

func given_threadIndentThread() reviewDiffThread {
	return reviewDiffThread{
		ID:   "thread-1",
		Path: "main.go",
		Line: 2,
		Side: reviewDiffLineSideRight,
		Comments: []githubdomain.PullRequestComment{{
			ID:        "comment-1",
			Body:      "Thread body",
			CreatedAt: "2026-04-20T10:00:00Z",
		}},
	}
}

func then_stripAnsiSequences(text string) string {
	return given_ansiEscapeSequencePattern.ReplaceAllString(text, "")
}

// given_stripGutterRail removes the ANSI codes, the block indent, and one
// '│' gutter rail from a rendered line, so tests can check the reply box
// geometry underneath.
func given_stripGutterRail(line string) string {
	return strings.TrimPrefix(strings.TrimLeft(then_stripAnsiSequences(line), " "), "│")
}

func TestRenderReviewDiffThreadRows_GivenNumberWidth_WhenRendering_ThenEveryRowStartsAtTheSeparatorColumn(t *testing.T) {
	// GIVEN a thread, a pane width of 60, and a diff gutter numberWidth of 3
	width := 60
	numberWidth := 3

	// AND a rendered diff line, to derive the real '│' separator column
	diffLine := then_stripAnsiSequences(renderReviewDiffLine("main.go", reviewDiffLine{Kind: reviewDiffAdditionLine, Text: "code", RightLine: 2}, numberWidth, nil, false))
	separatorColumn := strings.Index(diffLine, "│")
	if separatorColumn < 0 {
		t.Fatalf("expected a '│' separator in the diff line, actual %q", diffLine)
	}
	indent := strings.Repeat(" ", separatorColumn)

	// WHEN rendering the thread rows
	actualRows := renderReviewDiffThreadRowsForViewerWithWordWrap(given_threadIndentThread(), nil, width, true, numberWidth, false, "")

	// THEN every row carries the gutter rail at the same column as the
	// diff line '│' separator, colored with the diff gutter color,
	// AND the comment box reaches the right pane edge.
	if len(actualRows) == 0 {
		t.Fatal("expected rendered thread rows")
	}
	railPrefix := indent + "│"
	for rowIndex, actualRow := range actualRows {
		if !strings.HasPrefix(then_stripAnsiSequences(actualRow.Text), railPrefix) {
			t.Fatalf("row %d: expected rail prefix %q, actual %q", rowIndex, railPrefix, then_stripAnsiSequences(actualRow.Text))
		}
		if !strings.Contains(actualRow.Text, foregroundColorEscape(theme.DiffHunkHeaderHex)) {
			t.Fatalf("row %d: expected the gutter rail color, actual %q", rowIndex, actualRow.Text)
		}
	}

	maxBoxVisibleWidth := 0
	for _, actualRow := range actualRows {
		if actualRow.Kind != reviewDiffRenderedRowKindInlineCommentDecoration {
			continue
		}
		maxBoxVisibleWidth = max(maxBoxVisibleWidth, utf8.RuneCountInString(then_stripAnsiSequences(actualRow.Text)))
	}
	expected := width
	if maxBoxVisibleWidth != expected {
		t.Fatalf("expected the comment box to reach the right pane edge at width %d, actual visible width %d", expected, maxBoxVisibleWidth)
	}
}

func TestRenderReviewDiffThreadRows_GivenNarrowPane_WhenRendering_ThenRowsFallBackToFullWidth(t *testing.T) {
	// GIVEN a narrow pane (24 columns) that cannot fit a usable box after the gutter
	width := 24
	numberWidth := 3

	// WHEN rendering the thread rows
	actualRows := renderReviewDiffThreadRowsForViewerWithWordWrap(given_threadIndentThread(), nil, width, true, numberWidth, false, "")

	// THEN rows stay at column 0, matching the full-width fallback layout.
	if len(actualRows) == 0 {
		t.Fatal("expected rendered thread rows")
	}
	// The metadata line does not wrap, so at very narrow widths the box can
	// still overflow the pane. That overflow is pre-existing full-width
	// behavior; this test only pins the no-indent fallback.
	for rowIndex, actualRow := range actualRows {
		if strings.HasPrefix(actualRow.Text, " ") {
			t.Fatalf("row %d: expected no indent in the narrow fallback, actual %q", rowIndex, then_stripAnsiSequences(actualRow.Text))
		}
	}
}

func TestBuildReviewDiffRenderedRows_GivenThreadWithoutVisibleDiffContext_WhenRendering_ThenNoteAndThreadIndentWithTheGutter(t *testing.T) {
	// GIVEN a file whose thread anchors to a line outside the visible hunks
	file := reviewDiffFile{
		Path: "main.go",
		Hunks: []reviewDiffHunk{{
			Header: "@@ -1,1 +1,1 @@",
			Lines: []reviewDiffLine{
				{Kind: reviewDiffContextLine, Text: "context line", LeftLine: 1, RightLine: 1, Side: reviewDiffLineSideBoth},
			},
		}},
		Threads: []reviewDiffThread{{
			ID:   "thread-1",
			Path: "main.go",
			Line: 99,
			Side: reviewDiffLineSideRight,
			Comments: []githubdomain.PullRequestComment{{
				ID:        "comment-1",
				Body:      "Orphan body",
				CreatedAt: "2026-04-20T10:00:00Z",
			}},
		}},
	}
	numberWidth := reviewDiffLineNumberWidth(file.Hunks)
	indent := strings.Repeat(" ", 2*numberWidth+1)

	// WHEN building the rendered rows
	actualRows := buildReviewDiffRenderedRows(file, nil, 60)

	// THEN the note row and the thread rows carry the gutter rail at the file gutter.
	noteFound := false
	railPrefix := indent + "│"
	for rowIndex, actualRow := range actualRows {
		if actualRow.Kind == reviewDiffRenderedRowKindNote && strings.Contains(actualRow.Text, "Inline discussion without visible diff context.") {
			noteFound = true
			if !strings.HasPrefix(then_stripAnsiSequences(actualRow.Text), railPrefix) {
				t.Fatalf("note row %d: expected rail prefix %q, actual %q", rowIndex, railPrefix, then_stripAnsiSequences(actualRow.Text))
			}
		}
		if actualRow.Kind == reviewDiffRenderedRowKindInlineCommentHeader || actualRow.Kind == reviewDiffRenderedRowKindInlineCommentDecoration {
			if !strings.HasPrefix(then_stripAnsiSequences(actualRow.Text), railPrefix) {
				t.Fatalf("thread row %d: expected rail prefix %q, actual %q", rowIndex, railPrefix, then_stripAnsiSequences(actualRow.Text))
			}
		}
	}
	if !noteFound {
		t.Fatal("expected the unmatched-thread note row")
	}
}
