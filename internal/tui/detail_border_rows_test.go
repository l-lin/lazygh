package tui

import (
	"strings"
	"testing"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

func given_detailBorderDocument() detailDocument {
	return newDetailDocument(strings.Join([]string{
		"header",
		"╭─────────╮",
		"│ hello │",
		"╰──────────╯",
		"footer",
	}, "\n"), 80)
}

func TestIsCommentBorderRow_GivenBorderAndContentLines_WhenClassifying_ThenOnlyBorderRowsMatch(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		expect bool
	}{
		{name: "top border", line: "╭──────────╮", expect: true},
		{name: "bottom border", line: "╰──────────╯", expect: true},
		{name: "plain rule", line: "────────", expect: true},
		{name: "border with whitespace", line: "  ╭──╮  ", expect: true},
		{name: "content row", line: "│ hello │", expect: false},
		{name: "blank content row", line: "│          │", expect: false},
		{name: "reply top border, middle", line: "├─╭─────╮", expect: true},
		{name: "reply top border, last", line: "╰─╭─────╮", expect: true},
		{name: "reply bottom border with continuation", line: "│ ╰─────╯", expect: true},
		{name: "rail row", line: "│ body", expect: false},
		{name: "rail only row", line: "│", expect: true},
		{name: "plain text", line: "header", expect: false},
		{name: "empty line", line: "", expect: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := isCommentBorderRow([]rune(test.line))
			if actual != test.expect {
				t.Fatalf("expected border row %v for %q, actual %v", test.expect, test.line, actual)
			}
		})
	}
}

func TestCommentBoxContentBounds_GivenBoxRows_WhenMeasuring_ThenItReturnsTheInnerContentRange(t *testing.T) {
	t.Run("content row", func(t *testing.T) {
		// │ hello │ : borders at 0 and 8, padding at 1 and 7, content at 2..6.
		actualStart, actualEnd, actualOK := commentBoxContentBounds([]rune("│ hello │"))
		if !actualOK || actualStart != 2 || actualEnd != 7 {
			t.Fatalf("expected content range [2,7), actual [%d,%d) ok=%v", actualStart, actualEnd, actualOK)
		}
	})

	t.Run("blank content row", func(t *testing.T) {
		// │  │ : the computed content range is empty, so the padding columns stay reachable.
		actualStart, actualEnd, actualOK := commentBoxContentBounds([]rune("│  │"))
		if !actualOK || actualStart != 1 || actualEnd != 3 {
			t.Fatalf("expected padding range [1,3), actual [%d,%d) ok=%v", actualStart, actualEnd, actualOK)
		}
	})

	t.Run("reply content row", func(t *testing.T) {
		// '  │ Reply │' keeps a two-space reply indent. The bounds skip the
		// indent and the reply box border, and land on the first content character.
		actualStart, actualEnd, actualOK := commentBoxContentBounds([]rune("  │ Reply │"))
		if !actualOK || actualStart != 4 || actualEnd != 9 {
			t.Fatalf("expected reply content range [4,9), actual [%d,%d) ok=%v", actualStart, actualEnd, actualOK)
		}
	})

	t.Run("non box row", func(t *testing.T) {
		_, _, actualOK := commentBoxContentBounds([]rune("header"))
		if actualOK {
			t.Fatal("expected a non box row to be rejected")
		}
	})
}

func TestDetailDocument_GivenCommentBoxBorders_WhenMovingVertically_ThenItSkipsBorderRows(t *testing.T) {
	document := given_detailBorderDocument()

	// header(0), top(1), content(2), bottom(3), footer(4).
	actualDown := document.moveVertical(detailPosition{line: 0, column: 0}, 1, 0)
	if actualDown.line != 2 {
		t.Fatalf("expected move down to skip the top border and land on line 2, actual line %d", actualDown.line)
	}

	actualUp := document.moveVertical(detailPosition{line: 4, column: 0}, -1, 0)
	if actualUp.line != 2 {
		t.Fatalf("expected move up to skip the bottom border and land on line 2, actual line %d", actualUp.line)
	}

	actualPage := document.moveVertical(detailPosition{line: 0, column: 0}, 3, 0)
	if actualPage.line != 4 {
		t.Fatalf("expected a multi-row motion to skip both borders and land on line 4, actual line %d", actualPage.line)
	}
}

func TestDetailDocument_GivenABlankContentRow_WhenMovingDown_ThenItStopsOnTheBlankRow(t *testing.T) {
	document := newDetailDocument("header\n│    │\nfooter", 80)

	actual := document.moveVertical(detailPosition{line: 0, column: 0}, 1, 0)
	if actual.line != 1 {
		t.Fatalf("expected move down to stop on the blank content row 1, actual line %d", actual.line)
	}
}

func TestDetailDocument_GivenABorderStripAtTheEdge_WhenMovingVertically_ThenItScansBackToContent(t *testing.T) {
	document := newDetailDocument("footer\n╭────╮\n╰────╯", 80)

	// Moving down from footer lands on a border strip that reaches the edge.
	// The scan must reverse and land back on the footer row.
	actual := document.moveVertical(detailPosition{line: 0, column: 0}, 1, 0)
	if actual.line != 0 {
		t.Fatalf("expected the reversed scan to land on the footer row 0, actual line %d", actual.line)
	}
}

func TestDetailDocument_GivenAnAllBorderRegion_WhenMovingVertically_ThenItLandsOnABorderRow(t *testing.T) {
	document := newDetailDocument("╭──────╮\n╰──────╯", 80)

	actual := document.moveVertical(detailPosition{line: 0, column: 0}, 1, 0)
	if actual.line != 1 {
		t.Fatalf("expected the degenerate fallback to land on line 1, actual line %d", actual.line)
	}

	actualBeyond := document.moveVertical(detailPosition{line: 0, column: 0}, 5, 0)
	if actualBeyond.line != 1 {
		t.Fatalf("expected a motion past the edge to land on the last scanned line 1, actual line %d", actualBeyond.line)
	}
}

func TestDetailDocument_GivenBoxContentRow_WhenMovingHorizontally_ThenItClampsInsideTheContent(t *testing.T) {
	document := given_detailBorderDocument()

	// Content row "│ hello │": content columns are 2..6.
	actualRightAtEnd := document.moveRight(detailPosition{line: 2, column: 6})
	if actualRightAtEnd != (detailPosition{line: 2, column: 6}) {
		t.Fatalf("expected move right at the last content character to stay, actual %v", actualRightAtEnd)
	}

	actualLeftAtStart := document.moveLeft(detailPosition{line: 2, column: 2})
	if actualLeftAtStart != (detailPosition{line: 2, column: 2}) {
		t.Fatalf("expected move left at the first content character to stay, actual %v", actualLeftAtStart)
	}

	actualRight := document.moveRight(detailPosition{line: 2, column: 3})
	if actualRight != (detailPosition{line: 2, column: 4}) {
		t.Fatalf("expected move right inside the content, actual %v", actualRight)
	}

	actualLeft := document.moveLeft(detailPosition{line: 2, column: 4})
	if actualLeft != (detailPosition{line: 2, column: 3}) {
		t.Fatalf("expected move left inside the content, actual %v", actualLeft)
	}
}

func TestDetailDocument_GivenACursorOnABorderRow_WhenClampingToNonBorderRow_ThenItPrefersDownwardThenUpward(t *testing.T) {
	document := given_detailBorderDocument()

	actualDown := document.clampToNonBorderRow(detailPosition{line: 1, column: 0})
	if actualDown.line != 2 {
		t.Fatalf("expected the nudge to prefer the downward content row 2, actual line %d", actualDown.line)
	}

	documentWithTopBorderOnly := newDetailDocument("╭──────╮\nfooter", 80)
	actualUp := documentWithTopBorderOnly.clampToNonBorderRow(detailPosition{line: 0, column: 0})
	if actualUp.line != 1 {
		t.Fatalf("expected the nudge to land on the downward footer row 1, actual line %d", actualUp.line)
	}

	actualKept := document.clampToNonBorderRow(detailPosition{line: 2, column: 3})
	if actualKept != (detailPosition{line: 2, column: 3}) {
		t.Fatalf("expected a content row position to stay unchanged, actual %v", actualKept)
	}

	allBorderDocument := newDetailDocument("╭──────╮\n╰──────╯", 80)
	actualDegenerate := allBorderDocument.clampToNonBorderRow(detailPosition{line: 0, column: 0})
	if actualDegenerate != (detailPosition{line: 0, column: 0}) {
		t.Fatalf("expected an all-border document to keep the position, actual %v", actualDegenerate)
	}
}

func TestDetailViewState_GivenACommentBoxDocument_WhenMovingDownAndUp_ThenTheCursorSkipsBorderRows(t *testing.T) {
	document := given_detailBorderDocument()
	state := newDetailViewState()
	state.cursor = detailPosition{line: 0, column: 0}

	state.moveDown(document, 20)
	if state.cursor.line != 2 {
		t.Fatalf("expected move down to land on content line 2, actual line %d", state.cursor.line)
	}

	state.moveUp(document, 20)
	if state.cursor.line != 0 {
		t.Fatalf("expected move up to land on header line 0, actual line %d", state.cursor.line)
	}
}

func TestDetailViewState_GivenACursorOnABorderRow_WhenSyncing_ThenItNudgesTheCursorOffTheBorder(t *testing.T) {
	document := given_detailBorderDocument()
	state := newDetailViewState()
	state.cursor = detailPosition{line: 1, column: 0}

	state.sync(document, 20)
	if state.cursor.line != 2 {
		t.Fatalf("expected sync to nudge the cursor off the border to line 2, actual line %d", state.cursor.line)
	}
}

func TestDetailViewState_GivenAReplyCommentBox_WhenMovingVertically_ThenTheCursorSkipsTheReplyBorders(t *testing.T) {
	document := newDetailDocument("header\n├─╭─────╮\n│ │ hi  │\n│ ╰─────╯\nfooter", 80)
	state := newDetailViewState()
	state.cursor = detailPosition{line: 0, column: 0}

	state.moveDown(document, 20)
	if state.cursor.line != 2 {
		t.Fatalf("expected move down to skip the reply top border and land on line 2, actual %v", state.cursor)
	}

	state.moveUp(document, 20)
	if state.cursor.line != 0 {
		t.Fatalf("expected move up to skip the reply bottom border and land on line 0, actual %v", state.cursor)
	}
}

func TestDetailViewState_GivenACursorAtTheTopBorder_WhenMovingDownOntoAContentRow_ThenTheCursorSkipsTheVerticalBorder(t *testing.T) {
	document := newDetailDocument("╭─────╮\n│ hi  │\n╰─────╯", 80)
	state := newDetailViewState()
	state.cursor = detailPosition{line: 0, column: 0}

	state.moveDown(document, 20)
	// The content row starts with '│' at column 0. The preferred column 0
	// would land on that glyph, so the clamp must move it to the content.
	if state.cursor.line != 1 || state.cursor.column != 2 {
		t.Fatalf("expected the cursor at content column 2 of line 1, actual %v", state.cursor)
	}
}

func TestDetailViewState_GivenAPlainTextLine_WhenMovingRightOntoAContentRow_ThenTheCursorSkipsTheVerticalBorder(t *testing.T) {
	document := newDetailDocument("header\n│ hello │", 80)
	state := newDetailViewState()
	state.cursor = detailPosition{line: 0, column: 5}

	state.moveRight(document, 20)
	if state.cursor.line != 1 || state.cursor.column != 2 {
		t.Fatalf("expected the wrapped cursor at content column 2 of line 1, actual %v", state.cursor)
	}
}

func TestDetailViewState_GivenVisualMode_WhenMovingVertically_ThenItInheritsTheBorderSkip(t *testing.T) {
	document := given_detailBorderDocument()
	state := newDetailViewState()
	state.cursor = detailPosition{line: 0, column: 0}
	state.enterVisualMode()

	state.moveDown(document, 20)
	if state.cursor.line != 2 {
		t.Fatalf("expected visual move down to land on content line 2, actual line %d", state.cursor.line)
	}
	if _, _, actualOK := state.visualSelection(document); !actualOK {
		t.Fatal("expected a visual selection to remain active")
	}
}

func given_replyThreadDocument() detailDocument {
	file := reviewDiffFile{
		Path: "main.go",
		Hunks: []reviewDiffHunk{{
			Header: "@@ -1,2 +1,2 @@\n",
			Lines: []reviewDiffLine{
				{Kind: reviewDiffContextLine, Text: "context", LeftLine: 1, RightLine: 1, Side: reviewDiffLineSideBoth},
			},
		}},
		Threads: []reviewDiffThread{{
			ID:   "thread-1",
			Path: "main.go",
			Line: 2,
			Side: reviewDiffLineSideRight,
			Comments: []githubdomain.PullRequestComment{{
				ID:        "comment-1",
				Body:      "Top comment",
				CreatedAt: "2026-04-20T10:00:00Z",
			}, {
				ID:        "comment-2",
				Body:      "Reply comment",
				CreatedAt: "2026-04-20T11:00:00Z",
			}},
		}},
	}
	return newReviewDiffDetailDocument(buildReviewDiffRenderedRows(file, nil, 60), 60)
}

func TestReplyNavigation_GivenAReplyThread_WhenMovingDownOntoAReplyRow_ThenTheCursorRestsOnReplyContent(t *testing.T) {
	document := given_replyThreadDocument()
	replyContentLine := -1
	for lineIndex, line := range document.lines {
		if strings.Contains(string(line), "Reply comment") {
			replyContentLine = lineIndex
			break
		}
	}
	if replyContentLine < 0 {
		t.Fatal("expected a reply content row in the document")
	}

	state := newDetailViewState()
	state.cursor = detailPosition{line: replyContentLine - 1, column: 0}

	state.moveDown(document, 20)
	if state.cursor.line != replyContentLine {
		t.Fatalf("expected the cursor on the reply content row %d, actual %v", replyContentLine, state.cursor)
	}
	if state.cursor.column < 4 {
		t.Fatalf("expected the cursor past the reply indent and border, actual %v", state.cursor)
	}
}
