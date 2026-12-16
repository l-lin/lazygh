package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	appconfig "github.com/l-lin/lazygh/internal/config"
	githubdomain "github.com/l-lin/lazygh/internal/github"
)

const mermaidBlock = "```mermaid\ngraph LR\nA --> B\n```"

func TestMermaidMarkdown_GivenNestedFences_WhenGraphicsUnavailable_ThenOnlyExplicitBlocksGetNotices(t *testing.T) {
	for _, prefix := range []string{"", "> ", "  ", "- ", "1. ", "> - "} {
		continuation := strings.NewReplacer("- ", "  ", "1. ", "   ").Replace(prefix)
		block := "~~~MerMAID\n" + continuation + "graph TD\n" + continuation + "A --> B\n" + continuation + "~~~"
		source := prefix + block
		actual := prepareMermaidMarkdown(source, nil)
		expected := prefix + "Mermaid: terminal graphics unavailable\n" + continuation + block
		if actual != expected {
			t.Errorf("got %q, expected %q", actual, expected)
		}
	}
	for _, source := range []string{"````md\n" + mermaidBlock + "\n````", "```\ngraph LR\nA --> B\n```", "~~~mmd\nA --> B\n~~~", "![mermaid](a.png)", "    ```mermaid\n    graph LR\n    ```"} {
		if actual := prepareMermaidMarkdown(source, nil); actual != source {
			t.Errorf("modified %q", actual)
		}
	}
}

func TestMermaidMarkdown_GivenPRBodies_WhenRendering_ThenPreserveSourceAcrossReadOnlyViews(t *testing.T) {
	renderer := glamourMarkdownRenderer{imageProtocol: kittyImageProtocol{support: fakeImageProtocolSupport{}}}
	detail := githubdomain.PullRequestDetail{Body: mermaidBlock, Comments: []githubdomain.PullRequestComment{{Body: mermaidBlock}}, Reviews: []githubdomain.PullRequestReview{{Body: mermaidBlock, SubmittedAt: "2026-01-01T00:00:00Z"}}}
	summary := githubdomain.PullRequest{}
	bodies := []string{renderPullRequestDescriptionWithWordWrap(summary, detail, renderer, 120, true), renderInlineCommentBody(mermaidBlock, renderer, 120)}
	for _, section := range buildPullRequestDiscussionSections(summary, detail, 120, renderer, true, "", nil) {
		bodies = append(bodies, section.body)
	}
	if len(bodies) != 4 {
		t.Fatal(len(bodies))
	}
	for _, body := range bodies {
		actual := ansi.Strip(body)
		if strings.Count(actual, "terminal graphics unavailable") != 1 || !strings.Contains(actual, "A --> B") {
			t.Errorf("unexpected body: %q", actual)
		}
	}
	if detail.Body != mermaidBlock {
		t.Fatal("changed editor source")
	}
}

func TestMermaidMarkdown_GivenDisplayChanges_WhenDisabled_ThenKeepSourceWithoutNotices(t *testing.T) {
	program := given_pullRequestCommentProgram(given_pullRequestCommentModel(), &fakePullRequestDetailLoader{})
	program.markdownRenderer = glamourMarkdownRenderer{imageProtocol: kittyImageProtocol{support: fakeImageProtocolSupport{}}}
	for _, disabled := range []bool{true, false} {
		program.ApplyDisplayConfig(appconfig.DisplayConfig{MermaidDisabled: disabled})
		actual := ansi.Strip(renderInlineCommentBody(mermaidBlock, program.markdownRenderer, 100))
		if !strings.Contains(actual, "A --> B") || strings.Contains(actual, "terminal graphics unavailable") == disabled {
			t.Fatal(actual)
		}
	}
}

func TestMermaidMarkdown_GivenMixedInlineContent_WhenRendering_ThenPreserveExamplesSuggestionsAndImages(t *testing.T) {
	renderer := glamourMarkdownRenderer{imageProtocol: kittyImageProtocol{support: fakeImageProtocolSupport{}}}
	source := "````markdown\n" + mermaidBlock + "\n````\n\n" + mermaidBlock + "\n\n```suggestion\nreplacement\n```\n\n![chart](https://example.org/chart.png)"
	actual := ansi.Strip(renderInlineCommentBody(source, renderer, 120))
	if strings.Count(actual, "terminal graphics unavailable") != 1 || strings.Count(actual, "A --> B") != 2 || !strings.Contains(actual, "replacement") || !strings.Contains(actual, "https://example.org/chart.png") {
		t.Fatal(actual)
	}
}

func TestMermaidMarkdown_GivenGraphics_WhenSourceUnsupported_ThenExplainFallback(t *testing.T) {
	for source, expected := range map[string]string{"pie": "unsupported diagram type", "graph TD\nA -->": "invalid or unsupported syntax", "graph LR\nA --> B": ""} {
		block := "```mermaid\n" + source + "\n```"
		store := newMemoryDetailImageStore()
		prepareMermaidMarkdown(block, store)
		store.finishMermaid(store.nextMermaid().render())
		actual := prepareMermaidMarkdown(block, store)
		if expected == "" && strings.HasPrefix(actual, "![Mermaid](mermaid:") {
			continue
		}
		if expected != "" {
			expected = "Mermaid: " + expected + "\n"
		}
		if actual != expected+block {
			t.Fatalf("unexpected result: %q", actual)
		}
	}
}
