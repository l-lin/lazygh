package tui

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

type detailSearchMatch struct {
	start     detailPosition
	endColumn int
	imageRows int
}

func (document detailDocument) searchMatches(query string) []detailSearchMatch {
	pattern := detailSearchPattern(query)
	if pattern == nil {
		return nil
	}

	matches := make([]detailSearchMatch, 0)
	for lineIndex, line := range document.lines {
		lineText := string(line)
		for _, match := range pattern.FindAllStringIndex(lineText, -1) {
			startColumn := utf8.RuneCountInString(lineText[:match[0]])
			endColumn := startColumn + utf8.RuneCountInString(lineText[match[0]:match[1]])
			matches = append(matches, detailSearchMatch{
				start:     detailPosition{line: lineIndex, column: startColumn},
				endColumn: endColumn,
			})
		}
	}

	for _, image := range document.images {
		if image.labels == "" || !pattern.MatchString(image.labels) {
			continue
		}
		column := max(0, image.column-1)
		matches = append(matches, detailSearchMatch{start: detailPosition{line: image.line, column: column}, endColumn: column + 1, imageRows: min(image.rows, len(document.lines)-image.line)})
	}
	if len(document.images) > 0 {
		slices.SortStableFunc(matches, func(a, b detailSearchMatch) int { return document.comparePositions(a.start, b.start) })
	}
	return matches
}

func detailSearchPattern(query string) *regexp.Regexp {
	trimmedQuery := strings.TrimSpace(query)
	if trimmedQuery == "" {
		return nil
	}

	return regexp.MustCompile(`(?i)` + regexp.QuoteMeta(trimmedQuery))
}

func detailSearchMatchRanges(matches []detailSearchMatch) map[int][]detailColumnRange {
	if len(matches) == 0 {
		return nil
	}

	matchRanges := make(map[int][]detailColumnRange)
	for _, match := range matches {
		for offset := range max(1, match.imageRows) {
			line := match.start.line + offset
			matchRanges[line] = append(matchRanges[line], detailColumnRange{start: match.start.column, end: match.endColumn})
		}
	}

	return matchRanges
}

func (state *detailViewState) syncSearch(document detailDocument, query string) {
	trimmedQuery := strings.TrimSpace(query)
	if state.searchCacheDocumentID != document.id || state.searchCacheQuery != trimmedQuery {
		state.searchMatches = document.searchMatches(trimmedQuery)
		state.searchCacheDocumentID = document.id
		state.searchCacheQuery = trimmedQuery
	}
	state.currentSearchMatch = state.searchMatchIndexAtCursor(document)
}

func (state detailViewState) searchMatchIndexAtCursor(document detailDocument) int {
	cursor := document.clampPosition(state.cursor)
	for matchIndex, match := range state.searchMatches {
		if document.comparePositions(match.start, cursor) == 0 {
			return matchIndex
		}
	}

	return -1
}

func (state *detailViewState) followSubmittedSearch(document detailDocument, query string, viewportHeight int) bool {
	state.syncSearch(document, query)
	return state.followSearchMatchByIndex(document, viewportHeight, state.searchMatchIndexAtOrAfterCursor(document))
}

func (state *detailViewState) followNextSearchMatch(document detailDocument, query string, viewportHeight int) bool {
	state.syncSearch(document, query)
	return state.followSearchMatchByIndex(document, viewportHeight, state.searchMatchIndexAfterCursor(document))
}

func (state *detailViewState) followPreviousSearchMatch(document detailDocument, query string, viewportHeight int) bool {
	state.syncSearch(document, query)
	return state.followSearchMatchByIndex(document, viewportHeight, state.searchMatchIndexBeforeCursor(document))
}

func (state detailViewState) searchMatchIndexAtOrAfterCursor(document detailDocument) int {
	if len(state.searchMatches) == 0 {
		return -1
	}

	cursor := document.clampPosition(state.cursor)
	for matchIndex, match := range state.searchMatches {
		if document.comparePositions(match.start, cursor) >= 0 {
			return matchIndex
		}
	}

	return 0
}

func (state detailViewState) searchMatchIndexAfterCursor(document detailDocument) int {
	if len(state.searchMatches) == 0 {
		return -1
	}

	cursor := document.clampPosition(state.cursor)
	for matchIndex, match := range state.searchMatches {
		if document.comparePositions(match.start, cursor) > 0 {
			return matchIndex
		}
	}

	return 0
}

func (state detailViewState) searchMatchIndexBeforeCursor(document detailDocument) int {
	if len(state.searchMatches) == 0 {
		return -1
	}

	cursor := document.clampPosition(state.cursor)
	for matchIndex := len(state.searchMatches) - 1; matchIndex >= 0; matchIndex-- {
		if document.comparePositions(state.searchMatches[matchIndex].start, cursor) < 0 {
			return matchIndex
		}
	}

	return len(state.searchMatches) - 1
}

func (state *detailViewState) followSearchMatchByIndex(document detailDocument, viewportHeight int, matchIndex int) bool {
	if matchIndex < 0 || matchIndex >= len(state.searchMatches) {
		state.currentSearchMatch = -1
		return false
	}

	state.clearPendingPrefix()
	state.cursor = state.searchMatches[matchIndex].start
	state.currentSearchMatch = matchIndex
	state.preferredColumn = document.screenColumnForPosition(state.cursor)
	state.sync(document, viewportHeight)
	return true
}
