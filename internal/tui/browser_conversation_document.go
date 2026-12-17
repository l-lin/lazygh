package tui

import (
	"strings"
)

type browserConversationDocument struct {
	text               string
	sections           []browserDetailSection
	sectionHeaderLines []browserConversationSectionHeaderLines
	lineMap            []browserConversationLineMapEntry
}

type browserConversationSectionHeaderLines struct {
	headerLine      int
	headerFocusLine int
}

type browserConversationLineMapEntry struct {
	sectionIndex             int
	bodyLine                 int
	inBody                   bool
	inlineThreadCommentIndex int
}

func buildBrowserConversationDocument(sections []browserDetailSection) browserConversationDocument {
	document := browserConversationDocument{
		sections:           append([]browserDetailSection(nil), sections...),
		sectionHeaderLines: make([]browserConversationSectionHeaderLines, 0, len(sections)),
		lineMap:            make([]browserConversationLineMapEntry, 0),
	}

	var lines []string
	rail := renderPullRequestCommitTimelineRailPrefix()
	for sectionIndex, section := range sections {
		currentLine := len(document.lineMap)
		lines = append(lines, section.header)
		headerLineCount := renderedTextLineCount(strings.TrimSpace(section.header))
		headerFocusLine := currentLine + minInt(section.headerFocusOffset, maxInt(headerLineCount-1, 0))
		document.sectionHeaderLines = append(document.sectionHeaderLines, browserConversationSectionHeaderLines{
			headerLine:      currentLine,
			headerFocusLine: headerFocusLine,
		})
		for range headerLineCount {
			document.lineMap = append(document.lineMap, browserConversationLineMapEntry{sectionIndex: sectionIndex, bodyLine: -1, inlineThreadCommentIndex: -1})
		}
		last := sectionIndex == len(sections)-1
		body := strings.TrimSpace(section.body)
		if section.collapsed || body == "" {
			if !last {
				lines = append(lines, rail)
				document.lineMap = append(document.lineMap, browserConversationLineMapEntry{sectionIndex: -1})
			}
			continue
		}
		prefix := rail
		if last {
			prefix = " "
		}
		for bodyLine, line := range strings.Split(body, "\n") {
			lines = append(lines, renderPullRequestCommitTimelineLine(prefix, line))
			commentIndex := -1
			if bodyLine < len(section.inlineThreadBodyCommentIndex) {
				commentIndex = section.inlineThreadBodyCommentIndex[bodyLine]
			}
			document.lineMap = append(document.lineMap, browserConversationLineMapEntry{sectionIndex: sectionIndex, bodyLine: bodyLine, inBody: true, inlineThreadCommentIndex: commentIndex})
		}
	}
	document.text = strings.Join(lines, "\n")
	return document
}

func (document browserConversationDocument) sectionAtCursor(cursorLine int) (browserDetailSectionCursor, bool) {
	if cursorLine < 0 || cursorLine >= len(document.lineMap) {
		return browserDetailSectionCursor{}, false
	}

	line := document.lineMap[cursorLine]
	if line.sectionIndex < 0 || line.sectionIndex >= len(document.sections) || line.sectionIndex >= len(document.sectionHeaderLines) {
		return browserDetailSectionCursor{}, false
	}

	section := document.sections[line.sectionIndex]
	headerLines := document.sectionHeaderLines[line.sectionIndex]
	return browserDetailSectionCursor{
		section:                  section,
		headerLine:               headerLines.headerLine,
		headerFocusLine:          headerLines.headerFocusLine,
		bodyLine:                 line.bodyLine,
		inBody:                   line.inBody,
		inlineThreadCommentIndex: line.inlineThreadCommentIndex,
	}, true
}

func pullRequestConversationDocumentCacheKey(summary any, width int) (pullRequestDetailDocumentCacheKey, bool) {
	if width < 1 {
		return pullRequestDetailDocumentCacheKey{}, false
	}

	summaryValue, ok := toDomainPullRequestSummary(summary)
	if !ok {
		return pullRequestDetailDocumentCacheKey{}, false
	}

	pullRequestKey := pullRequestDetailKey(summaryValue.Repository, summaryValue.Number)
	if pullRequestKey == "" {
		return pullRequestDetailDocumentCacheKey{}, false
	}

	return pullRequestDetailDocumentCacheKey{pullRequestKey: pullRequestKey, tab: CommentsDetailTab, width: width}, true
}
