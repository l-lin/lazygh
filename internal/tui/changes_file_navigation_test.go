package tui

import (
	"strings"
	"testing"

	"github.com/l-lin/lazygh/internal/githubcli"
)

func given_changesDiffWithTwoFiles() githubcli.PullRequestDiff {
	return githubcli.PullRequestDiff{
		UnifiedDiff: strings.Join([]string{
			"diff --git a/widget.go b/widget.go",
			"index 0000000..1111111 100644",
			"--- a/widget.go",
			"+++ b/widget.go",
			"@@ -1,3 +1,3 @@",
			" context",
			"-old",
			"+new",
			"diff --git a/gadget.go b/gadget.go",
			"index 0000000..2222222 100644",
			"--- a/gadget.go",
			"+++ b/gadget.go",
			"@@ -1,1 +1,1 @@",
			"-old gadget",
			"+new gadget",
		}, "\n"),
		Files: []githubcli.PullRequestDiffFile{
			{Path: "widget.go", ChangeType: "modified", Additions: 1, Deletions: 1},
			{Path: "gadget.go", ChangeType: "modified", Additions: 1, Deletions: 1},
		},
	}
}

func then_changesFileHeaderLine(t *testing.T, renderedRows []reviewDiffRenderedRow, filePath string) int {
	t.Helper()

	headerLine := reviewDiffFileHeaderLineIndex(renderedRows, filePath)
	if headerLine < 0 {
		t.Fatalf("expected a file header for %q in %q", filePath, reviewDiffRenderedRowsText(renderedRows))
	}
	return headerLine
}

func given_changesFileNavigationRows() []reviewDiffRenderedRow {
	files := buildReviewDiffData(given_changesDiffWithTwoFiles()).Files
	return buildPullRequestChangesRenderedRowsForViewerWithWordWrap(files, &fakeMarkdownRenderer{}, 72, false, nil, nil, "")
}

func TestChangesFileNavigationTarget_GivenTwoFileHeaders_WhenMovingForward_ThenItReturnsTheNextFileHeader(t *testing.T) {
	renderedRows := given_changesFileNavigationRows()
	widgetHeader := then_changesFileHeaderLine(t, renderedRows, "widget.go")
	expected := then_changesFileHeaderLine(t, renderedRows, "gadget.go")

	actual, actualFound := changesFileNavigationTarget(renderedRows, widgetHeader, reviewNavigationForward)

	if !actualFound {
		t.Fatal("expected a forward navigation target")
	}
	if actual != expected {
		t.Fatalf("expected forward target %d, actual %d", expected, actual)
	}
}

func TestChangesFileNavigationTarget_GivenTwoFileHeaders_WhenMovingBackward_ThenItReturnsThePreviousFileHeader(t *testing.T) {
	renderedRows := given_changesFileNavigationRows()
	gadgetHeader := then_changesFileHeaderLine(t, renderedRows, "gadget.go")
	expected := then_changesFileHeaderLine(t, renderedRows, "widget.go")

	actual, actualFound := changesFileNavigationTarget(renderedRows, gadgetHeader, reviewNavigationBackward)

	if !actualFound {
		t.Fatal("expected a backward navigation target")
	}
	if actual != expected {
		t.Fatalf("expected backward target %d, actual %d", expected, actual)
	}
}

func TestChangesFileNavigationTarget_GivenTheLastFileHeader_WhenMovingForward_ThenItReturnsNoTarget(t *testing.T) {
	renderedRows := given_changesFileNavigationRows()
	gadgetHeader := then_changesFileHeaderLine(t, renderedRows, "gadget.go")

	actual, actualFound := changesFileNavigationTarget(renderedRows, gadgetHeader, reviewNavigationForward)

	if actualFound {
		t.Fatalf("expected no forward target on the last file header, actual %d", actual)
	}
}

func TestChangesFileNavigationTarget_GivenTheFirstFileHeader_WhenMovingBackward_ThenItReturnsNoTarget(t *testing.T) {
	renderedRows := given_changesFileNavigationRows()
	widgetHeader := then_changesFileHeaderLine(t, renderedRows, "widget.go")

	actual, actualFound := changesFileNavigationTarget(renderedRows, widgetHeader, reviewNavigationBackward)

	if actualFound {
		t.Fatalf("expected no backward target on the first file header, actual %d", actual)
	}
}
