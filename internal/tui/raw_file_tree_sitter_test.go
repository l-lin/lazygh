package tui

import (
	"testing"

	"github.com/l-lin/lazygh/internal/theme"
)

func TestDetailReadModel_GivenGoRawFileTab_WhenBuildingDocument_ThenItUsesTreeSitterSyntaxColors(t *testing.T) {
	// GIVEN
	tab := given_rawFileTab("acme/widgets#42", "src/main.go", rawFileTabReady)
	tab.content = "package main\n\nfunc main() {}\n"
	subject := detailReadModel{width: 40, wordWrapEnabled: false, rawFileTab: tab, rawFileTabKnown: true}
	// WHEN
	actual := subject.document()
	// THEN
	lineIndex, visibleLine := given_detailDocumentLineContaining(t, actual, "func main() {}")
	then_linePrefixContainsColor(t, actual.lineStylePrefixes[lineIndex], visibleLine, "func", foregroundColorEscape(theme.SyntaxKeywordHex), "go keyword")
	then_linePrefixContainsColor(t, actual.lineStylePrefixes[lineIndex], visibleLine, "main", foregroundColorEscape(theme.SyntaxFunctionHex), "go function")
}
