package tui

import (
	"fmt"
	"strings"

	"github.com/l-lin/lazygh/internal/theme"
)

// newRawFileDetailDocument builds the raw file tab document. The line number
// gutter is a non-selectable prefix, so the cursor, selection, and search stay
// inside the file body, like in the diff view:
//
//	line = "  3 │ func main() {}"
//	        \____/   \_________/
//	        prefix      body
func newRawFileDetailDocument(tab rawFileTab, width int, wrap bool) detailDocument {
	content := tab.content
	// Huge files skip tree-sitter, matching the diff view line-count threshold.
	if strings.Count(content, "\n") < reviewDiffSyntaxHighlightLargeFileLineCount {
		content = renderSyntaxHighlightedCode(tab.filePath, content, "", nil)
	}

	bodyLines := parseStyledTextLines(content)
	numberWidth := len(fmt.Sprint(len(bodyLines)))
	gutterColor := foregroundColorEscape(theme.DiffLineNumberHex)
	lines := make([]detailDocumentLine, 0, len(bodyLines))
	for index, body := range bodyLines {
		// Build the prefix directly; parseStyledTextLines would trim the trailing space.
		gutterRunes := []rune(fmt.Sprintf("%*d │ ", numberWidth, index+1))
		gutter := styledTextLine{runes: gutterRunes, stylePrefixes: make([]string, len(gutterRunes))}
		for gutterIndex := range gutter.stylePrefixes {
			gutter.stylePrefixes[gutterIndex] = gutterColor
		}
		lines = append(lines, detailDocumentLine{prefix: gutter, body: body})
	}
	return newDetailDocumentFromLines(lines, width, wrap)
}
