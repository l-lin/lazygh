package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/l-lin/lazygh/internal/theme"
)

func TestNewRawFileDetailDocument_GivenTwelveLines_WhenBuilding_ThenItNumbersEveryLineWithAnAlignedGutter(t *testing.T) {
	// GIVEN
	lines := make([]string, 0, 12)
	for index := 1; index <= 12; index++ {
		lines = append(lines, fmt.Sprintf("line %d", index))
	}
	tab := rawFileTab{filePath: "notes.txt", content: strings.Join(lines, "\n")}

	// WHEN
	actual := newRawFileDetailDocument(tab, 40, false)

	// THEN
	if actual.lineCount() != len(lines) {
		t.Fatalf("expected %d lines, actual %d", len(lines), actual.lineCount())
	}
	for index := range lines {
		expectedGutter := fmt.Sprintf("%2d │ ", index+1)
		actualGutter := string(actual.prefixLines[index].runes)
		if actualGutter != expectedGutter {
			t.Fatalf("expected gutter %q for line %d, actual %q", expectedGutter, index+1, actualGutter)
		}
		actualBody := string(actual.lines[index])
		if actualBody != lines[index] {
			t.Fatalf("expected body %q for line %d, actual %q", lines[index], index+1, actualBody)
		}
	}
}

func TestNewRawFileDetailDocument_GivenAnyFile_WhenBuilding_ThenItColorsEveryGutterRuneWithTheLineNumberColor(t *testing.T) {
	// GIVEN
	tab := rawFileTab{filePath: "notes.txt", content: "first\nsecond\n"}
	expected := foregroundColorEscape(theme.DiffLineNumberHex)

	// WHEN
	actual := newRawFileDetailDocument(tab, 40, false)

	// THEN
	if actual.lineCount() != 3 {
		t.Fatalf("expected 3 lines, actual %d", actual.lineCount())
	}
	for lineIndex := range actual.prefixLines {
		for styleIndex, style := range actual.prefixLines[lineIndex].stylePrefixes {
			if style != expected {
				t.Fatalf("expected gutter rune %d of line %d to use %q, actual %q", styleIndex, lineIndex, expected, style)
			}
		}
	}
}

func TestNewRawFileDetailDocument_GivenWordWrapOff_WhenBuilding_ThenItKeepsOneRowPerLine(t *testing.T) {
	// GIVEN
	longLine := strings.Repeat("x", 80)
	tab := rawFileTab{filePath: "notes.txt", content: longLine}

	// WHEN
	actual := newRawFileDetailDocument(tab, 40, false)

	// THEN
	if actual.wrap {
		t.Fatal("expected wrapping off, actual on")
	}
	if actual.rowCount() != 1 {
		t.Fatalf("expected 1 row, actual %d", actual.rowCount())
	}
}

func TestNewRawFileDetailDocument_GivenWordWrapOn_WhenBuilding_ThenItWrapsTheBodyInsideThePaneWidth(t *testing.T) {
	// GIVEN
	longLine := strings.Repeat("x", 80)
	tab := rawFileTab{filePath: "notes.txt", content: longLine}

	// WHEN
	actual := newRawFileDetailDocument(tab, 40, true)

	// THEN
	if !actual.wrap {
		t.Fatal("expected wrapping on, actual off")
	}
	prefixWidth := len(actual.prefixLines[0].runes)
	expectedWrapWidth := 40 - prefixWidth
	if actualWidth := actual.wrapWidthForLine(0); actualWidth != expectedWrapWidth {
		t.Fatalf("expected wrap width %d, actual %d", expectedWrapWidth, actualWidth)
	}
	// 80 body columns over a 36-column wrap width produce 3 rows.
	expected := 3
	if actual.rowCount() != expected {
		t.Fatalf("expected %d rows, actual %d", expected, actual.rowCount())
	}
}

func TestNewRawFileDetailDocument_GivenEmptyContent_WhenBuilding_ThenItShowsOneNumberedEmptyLine(t *testing.T) {
	// GIVEN
	tab := rawFileTab{filePath: "notes.txt", content: ""}

	// WHEN
	actual := newRawFileDetailDocument(tab, 40, false)

	// THEN
	if actual.lineCount() != 1 {
		t.Fatalf("expected 1 line, actual %d", actual.lineCount())
	}
	if actualGutter := string(actual.prefixLines[0].runes); actualGutter != "1 │ " {
		t.Fatalf("expected gutter %q, actual %q", "1 │ ", actualGutter)
	}
	if len(actual.lines[0]) != 0 {
		t.Fatalf("expected an empty body, actual %q", string(actual.lines[0]))
	}
}

func TestNewRawFileDetailDocument_GivenTrailingNewline_WhenBuilding_ThenItNumbersTheFinalEmptyLine(t *testing.T) {
	// GIVEN
	tab := rawFileTab{filePath: "notes.txt", content: "first\n"}

	// WHEN
	actual := newRawFileDetailDocument(tab, 40, false)

	// THEN
	if actual.lineCount() != 2 {
		t.Fatalf("expected 2 lines, actual %d", actual.lineCount())
	}
	if actualGutter := string(actual.prefixLines[1].runes); actualGutter != "2 │ " {
		t.Fatalf("expected gutter %q, actual %q", "2 │ ", actualGutter)
	}
}

func TestNewRawFileDetailDocument_GivenHugeGoFile_WhenBuilding_ThenItSkipsTreeSitterHighlighting(t *testing.T) {
	// GIVEN
	tab := rawFileTab{filePath: "src/main.go", content: strings.Repeat("func main() {}\n", reviewDiffSyntaxHighlightLargeFileLineCount)}

	// WHEN
	actual := newRawFileDetailDocument(tab, 40, false)

	// THEN
	lineIndex, visibleLine := given_detailDocumentLineContaining(t, actual, "func main() {}")
	then_linePrefixDoesNotContainColor(t, actual.lineStylePrefixes[lineIndex], visibleLine, "func", foregroundColorEscape(theme.SyntaxKeywordHex), "go keyword")
}
