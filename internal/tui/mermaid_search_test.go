package tui

import (
	"strings"
	"testing"

	githubdomain "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/theme"
)

func TestMermaidSearch_GivenMixedMarkdown_WhenNavigating_ThenMarkEachDiagramOnce(t *testing.T) {
	store := newMemoryDetailImageStore()
	renderer := glamourMarkdownRenderer{imageStore: store, imageProtocol: kittyImageProtocol{support: fakeImageProtocolSupport{supported: true}}, terminalCellSize: fixedTerminalCellSize{8, 16}}
	block := "```mermaid\nsequenceDiagram\nClient->>API: Client request\n```"
	source := block + "\n\nClient text\n\n" + block
	render := func(width int) detailDocument {
		return newDetailDocument(renderPullRequestMarkdown(source, "", renderer, width, ""), width)
	}
	render(80)
	store.finishMermaid(store.nextMermaid().render())
	state := detailViewState{}
	for _, width := range []int{80, 14} {
		doc := render(width)
		state.cursor = detailPosition{}
		state.followSubmittedSearch(doc, "client", 3)
		if actual := len(state.searchMatches); actual != 3 || len(doc.searchMatches("request")) != 2 || len(doc.searchMatches("sequenceDiagram")) != 0 {
			t.Fatalf("%d matches: %+v", actual, doc.images)
		}
		ranges := detailSearchMatchRanges(state.searchMatches)
		for _, image := range doc.images {
			if image.column < 1 || state.cursor.line != image.line {
				t.Fatal(state.cursor, image.line)
			}
			for i := 0; i < image.rows; i++ {
				row := doc.rows[doc.lineStartRows[image.line+i]]
				actual := renderDetailRow(doc, row, ranges, state)
				if !strings.Contains(actual, backgroundColorEscape(theme.SearchHighlightHex)+"⠀") || strings.Count(actual, string(kittyImagePlaceholderRune)) != image.columns {
					t.Fatalf("row %d: %q", i, actual)
				}
			}
			state.followNextSearchMatch(doc, "client", 3)
			state.followNextSearchMatch(doc, "client", 3)
		}
	}
	renderer.mermaidDisabled = true
	state.syncSearch(render(80), "client")
	if actual := len(state.searchMatches); actual != 5 {
		t.Fatal(actual)
	}
}

func TestMermaidSearch_GivenDiffThread_WhenFoldedAndRefreshed_ThenSearchOnlyVisibleLabels(t *testing.T) {
	store := newMemoryDetailImageStore()
	renderer := glamourMarkdownRenderer{imageStore: store, imageProtocol: kittyImageProtocol{support: fakeImageProtocolSupport{supported: true}}, terminalCellSize: fixedTerminalCellSize{8, 16}}
	thread := reviewDiffThread{Comments: []githubdomain.PullRequestComment{{}}}
	render := func(folded bool) detailDocument {
		return newReviewDiffDetailDocumentWithWordWrap(renderReviewDiffThreadRowsForViewerWithWordWrap(thread, renderer, 32, false, 3, folded, ""), 32, false)
	}
	state := detailViewState{}
	original := theme.ActiveTextHex
	defer func() { theme.ActiveTextHex = original }()
	for _, label := range []string{"Before", "After"} {
		thread.Comments[0].Body = "```mermaid\ngraph LR\nhidden[" + label + "] --> B[Done]\n```"
		render(false)
		store.finishMermaid(store.nextMermaid().render())
		doc := render(false)
		state.syncSearch(doc, "Before")
		if len(doc.images) != 1 || len(doc.searchMatches(label)) != 1 || len(doc.searchMatches("hidden")) != 0 || (len(state.searchMatches) == 1) != (label == "Before") {
			t.Fatalf("%+v %q", doc.images, string(doc.text))
		}
		image := doc.images[0]
		if image.column+image.columns > 32 || len(render(true).searchMatches(label)) != 0 {
			t.Fatal(image)
		}
		theme.ActiveTextHex = "#123456"
	}
}
