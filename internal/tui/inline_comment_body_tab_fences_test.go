package tui

import (
	"strings"
	"testing"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

// Phase 5b regression tests. The old boolean fence toggle in
// expandTabsInsideFencedCodeBlocks expanded prose when a fence example
// contained shorter delimiters. The render plan now owns one fence scan.

func TestPrepareInlineCommentMarkdownRenderPlan_GivenMixedFenceLengths_WhenBodyHasTabs_ThenOnlyTheCodeBodyExpands(t *testing.T) {
	// GIVEN a four-backtick fence whose example contains three literal
	// backticks, tabbed code, and tabbed prose after the closing fence
	markdown := "````\n```\n\tcode line\n````\n\nprose\twith tabs"

	actual := prepareInlineCommentMarkdownRenderPlan(markdown, givenPullRequestInlineCommentForTabTests())

	expected := "````\n```\n    code line\n````\n\nprose\twith tabs"
	if actual.markdown != expected {
		t.Fatalf("expected %q, actual %q", expected, actual.markdown)
	}
	if len(actual.suggestionBlocks) != 0 {
		t.Fatalf("expected no suggestion blocks, actual %d", len(actual.suggestionBlocks))
	}
}

func TestPrepareInlineCommentMarkdownRenderPlan_GivenSuggestionFenceWithTabs_WhenPreparing_ThenSuggestionLinesExpand(t *testing.T) {
	markdown := "Apply:\n\n```suggestion\n\tfirst := 1\n\tsecond := 2\n```"

	actual := prepareInlineCommentMarkdownRenderPlan(markdown, givenPullRequestInlineCommentForTabTests())

	if len(actual.suggestionBlocks) != 1 {
		t.Fatalf("expected 1 suggestion block, actual %d", len(actual.suggestionBlocks))
	}
	expectedLines := []string{"    first := 1", "    second := 2"}
	actualLines := actual.suggestionBlocks[0].suggestionLines
	if strings.Join(actualLines, "\n") != strings.Join(expectedLines, "\n") {
		t.Fatalf("expected suggestion lines %v, actual %v", expectedLines, actualLines)
	}
	if !strings.Contains(actual.markdown, "§lazyghs0§") {
		t.Fatalf("expected a suggestion marker in the plan, actual %q", actual.markdown)
	}
}

func TestPrepareInlineCommentMarkdownRenderPlan_GivenTabOnlyProse_WhenPreparing_ThenWhitespaceStaysUntouched(t *testing.T) {
	markdown := "\tprose line\n\n\ttrailing prose\t\n"

	actual := prepareInlineCommentMarkdownRenderPlan(markdown, givenPullRequestInlineCommentForTabTests())

	if actual.markdown != markdown {
		t.Fatalf("expected %q, actual %q", markdown, actual.markdown)
	}
}

func TestPrepareInlineCommentMarkdownRenderPlan_GivenUnclosedSuggestionFence_WhenPreparing_ThenTheTailStaysAsSubmitted(t *testing.T) {
	markdown := "Apply:\n\n```suggestion\n\tfirst := 1\n\tsecond := 2\n"

	actual := prepareInlineCommentMarkdownRenderPlan(markdown, givenPullRequestInlineCommentForTabTests())

	if len(actual.suggestionBlocks) != 0 {
		t.Fatalf("expected no suggestion blocks for an unclosed fence, actual %d", len(actual.suggestionBlocks))
	}
	// Unclosed fences keep the existing behavior: the tail is emitted as-is.
	expected := "Apply:\n\n```suggestion\n\tfirst := 1\n\tsecond := 2"
	if actual.markdown != expected {
		t.Fatalf("expected %q, actual %q", expected, actual.markdown)
	}
}

func TestPrepareInlineCommentMarkdownRenderPlan_GivenNoTabsAndNoSuggestion_WhenPreparing_ThenMarkdownStaysUntouched(t *testing.T) {
	markdown := "plain prose\n\n```go\nfmt.Println(\"hi\")\n```\n"

	actual := prepareInlineCommentMarkdownRenderPlan(markdown, givenPullRequestInlineCommentForTabTests())

	if actual.markdown != markdown {
		t.Fatalf("expected %q, actual %q", markdown, actual.markdown)
	}
}

func givenPullRequestInlineCommentForTabTests() githubdomain.PullRequestInlineComment {
	return githubdomain.PullRequestInlineComment{}
}
