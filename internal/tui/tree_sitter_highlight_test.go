package tui

import (
	"strings"
	"testing"
)

func TestRenderTextWithStyleRanges_GivenOverlappingStyles_WhenRendering_ThenPreservesRuneOffsetsAndStyleOrder(t *testing.T) {
	ranges := []styledRuneRange{
		{start: 1, end: 3, prefix: ansiBold},
		{start: -1, end: 2, prefix: ansiItalic},
		{start: 3, end: 8, prefix: ansiBold},
		{start: 2, end: 2, prefix: ansiItalic},
		{start: 1, end: 4, prefix: " "},
	}
	expected := underlineEscape + ansiItalic + "界" + ansiReset +
		underlineEscape + ansiBold + ansiItalic + "🙂" + ansiReset +
		underlineEscape + ansiBold + "éx" + ansiReset

	actual := renderTextWithStyleRanges("界🙂éx", underlineEscape, ranges)

	if actual != expected {
		t.Fatalf("expected %q, actual %q", expected, actual)
	}
}

func TestRenderTextWithStyleRanges_GivenLongHighlight_WhenRendering_ThenAllocationsStayBounded(t *testing.T) {
	text := strings.Repeat("x", 4096)
	ranges := []styledRuneRange{{start: 1, end: len(text) - 1, prefix: ansiBold}}

	actual := testing.AllocsPerRun(10, func() {
		renderTextWithStyleRanges(text, ansiItalic, ranges)
	})

	const expected = 8
	if actual > expected {
		t.Fatalf("expected at most %d allocations, actual %v", expected, actual)
	}
}
