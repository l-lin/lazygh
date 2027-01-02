package tui

import "strings"

var (
	browserConversationLocationLinePrefixRune     = firstRuneOrZero(detailInlineCommentLocationIcon)
	browserConversationExpandedChevronPrefixRune  = firstRuneOrZero(browserDetailExpandedChevron)
	browserConversationCollapsedChevronPrefixRune = firstRuneOrZero(browserDetailCollapsedChevron)
)

func newBrowserConversationDetailDocument(text string, width int, wordWrapEnabled bool) detailDocument {
	styledLines := splitStyledTextLines(text)
	lines := make([]detailDocumentLine, 0, len(styledLines))
	for _, styledLine := range styledLines {
		lines = append(lines, browserConversationDetailDocumentLine(styledLine))
	}
	return newDetailDocumentFromLines(lines, width, wordWrapEnabled)
}

func browserConversationDetailDocumentLine(styledLine styledTextLine) detailDocumentLine {
	if splitColumn := browserConversationDiffPreviewBodyStartColumn(styledLine); splitColumn > 0 {
		prefix, body := splitStyledTextLine(styledLine, splitColumn)
		return detailDocumentLine{prefix: prefix, body: body}
	}
	if len(styledLine.runes) >= 2 && (styledLine.runes[0] == '│' || styledLine.runes[0] == ' ') && styledLine.runes[1] == ' ' {
		prefix, body := splitStyledTextLine(styledLine, 2)
		// Conversation body rows opt in to comment box border handling after
		// the timeline rail is removed. Diff preview rows keep the whole
		// body selectable and never opt in.
		return detailDocumentLine{prefix: prefix, body: body, preserveSingleRow: !browserConversationLineUsesDetailWordWrap(body), commentDecorations: true}
	}
	if browserConversationLineUsesDetailWordWrap(styledLine) {
		return detailDocumentLine{body: cloneStyledTextLine(styledLine)}
	}
	return detailDocumentLine{body: cloneStyledTextLine(styledLine), preserveSingleRow: true}
}

func browserConversationLineUsesDetailWordWrap(line styledTextLine) bool {
	if len(line.runes) < 2 || line.runes[1] != ' ' {
		return false
	}
	switch line.runes[0] {
	case browserConversationLocationLinePrefixRune, browserConversationExpandedChevronPrefixRune, browserConversationCollapsedChevronPrefixRune:
		return true
	default:
		return false
	}
}

func firstRuneOrZero(value string) rune {
	for _, character := range value {
		return character
	}
	return 0
}

func browserConversationDiffPreviewBodyStartColumn(line styledTextLine) int {
	offset := 0
	if len(line.runes) > 1 && line.runes[0] == '│' && line.runes[1] == ' ' {
		offset = 2
	}
	separatorColumn := -1
	for index, character := range line.runes[offset:] {
		if character == '│' {
			separatorColumn = offset + index
			break
		}
	}
	if separatorColumn <= 0 {
		return 0
	}
	if !browserConversationUsesDiffPreviewPrefix(string(line.runes[offset:separatorColumn])) {
		return 0
	}
	// The separator stays in the non-selectable prefix; every rune after it
	// belongs to the selectable body. The preview parser already removed the
	// diff sign, so do not trim spaces here.
	return minInt(separatorColumn+1, len(line.runes))
}

func browserConversationUsesDiffPreviewPrefix(prefix string) bool {
	leftText, rightText, ok := strings.Cut(prefix, ":")
	if !ok {
		return false
	}
	leftNumber := strings.TrimSpace(leftText)
	rightNumber := strings.TrimSpace(rightText)
	if leftNumber == "" && rightNumber == "" {
		return false
	}
	return browserConversationUsesDiffPreviewLineNumber(leftNumber) && browserConversationUsesDiffPreviewLineNumber(rightNumber)
}

func browserConversationUsesDiffPreviewLineNumber(text string) bool {
	if text == "" {
		return true
	}
	for _, character := range text {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}
