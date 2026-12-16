package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	githubdomain "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/theme"
)

func TestMermaid_GivenPR_WhenWorkerCompletes_ThenReplacePendingWithKittyRows(t *testing.T) {
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), &fakePullRequestDetailLoader{})
	subject.pullRequestDetailCache["acme/widgets#42"] = pullRequestDetailResult{detail: githubdomain.PullRequestDetail{Body: mermaidBlock}}
	runner := &recordingAsyncRunner{}
	subject.asyncRunner = runner
	subject.markdownRenderer = glamourMarkdownRenderer{imageStore: subject.detailImageStore, imageProtocol: kittyImageProtocol{support: fakeImageProtocolSupport{supported: true}}, terminalCellSize: fixedTerminalCellSize{8, 16}}
	manager := &capturingDetailImageManager{}
	subject.detailImageManager = manager
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.configureGUI(gui)
	then_noError(t, subject.layout(gui))
	view, err := gui.View(viewDetailName)
	then_noError(t, err)
	if len(runner.runs) != 1 || !strings.Contains(view.Buffer(), "Rendering Mermaid diagram…") {
		t.Fatalf("%d jobs: %q", len(runner.runs), view.Buffer())
	}
	runner.runs[0]()
	if actual := manager.images; len(actual) != 1 || !strings.Contains(view.Buffer(), string(kittyImagePlaceholderRune)) || strings.Contains(view.Buffer(), "Rendering Mermaid") {
		t.Fatalf("%+v %q", actual, view.Buffer())
	}
}

func TestMermaid_GivenCacheLimit_WhenColorsAndSourceChange_ThenEvictOldImages(t *testing.T) {
	store := newMemoryDetailImageStore()
	original := theme.ActiveTextHex
	defer func() { theme.ActiveTextHex = original }()
	first, _, _ := store.requestMermaid("graph TD\nA --> B")
	store.finishMermaid(store.nextMermaid().render())
	image, _ := store.ImageBySource(first)
	theme.ActiveTextHex = "#123456"
	for i := 0; i < mermaidCacheLimit; i++ {
		key, pending, err := store.requestMermaid("graph TD\nA --> B" + strings.Repeat(" ", i))
		if err != nil || !pending || key == first {
			t.Fatal(key, pending, err)
		}
		store.finishMermaid(msgMermaidRendered{key: store.nextMermaid().key, err: errMermaidGlyph})
	}
	if _, ok := store.ImageByID(image.imageID); ok || len(store.mermaids) != mermaidCacheLimit {
		t.Fatal("old image was not evicted")
	}
	if _, ok := store.ImageBySource(first); ok {
		t.Fatal("old image key remains")
	}
}

func TestMermaid_GivenRepeatedDiagram_WhenRendered_ThenReuseLocalImageAndFitWidth(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "ghostty")
	store := newMemoryDetailImageStore()
	renderer := glamourMarkdownRenderer{imageStore: store, imageProtocol: kittyImageProtocol{support: fakeImageProtocolSupport{supported: true}}, terminalCellSize: fixedTerminalCellSize{8, 16}}
	source := mermaidBlock + "\n\nAfter\n\n" + mermaidBlock
	render := func(width int) string { return renderPullRequestMarkdown(source, "", renderer, width, "") }
	before := render(100)
	if actual := ansi.Strip(before); strings.Count(actual, "Rendering Mermaid diagram…") != 2 || strings.Contains(actual, "A --> B") {
		t.Fatal(actual)
	}
	job := store.nextMermaid()
	if job == nil || store.nextMermaid() != nil {
		t.Fatal("expected one job")
	}
	store.finishMermaid(job.render())
	actual := newDetailDocument(render(100), 100)
	narrow := newDetailDocument(render(12), 12)
	unwrapped := newDetailDocument(renderPullRequestDescriptionWithWordWrap(githubdomain.PullRequest{}, githubdomain.PullRequestDetail{Body: source}, renderer, 12, false), 12)
	if len(unwrapped.images) != 2 || unwrapped.images[0].columns != 11 {
		t.Fatal(unwrapped.images)
	}
	state := detailViewState{}
	for i, line := range newDetailDocument(before, 100).lines {
		if strings.Contains(string(line), "After") {
			state.cursor.line = i
		}
	}
	state.restoreMermaidPosition(newDetailDocument(before, 100), actual)
	if !strings.Contains(string(actual.lines[state.cursor.line]), "After") {
		t.Fatal("lost position between repeated diagrams")
	}
	if len(actual.images) != 2 || len(narrow.images) != 2 || actual.images[0].imageID != actual.images[1].imageID || actual.images[0].columns >= 100 || narrow.images[0].columns != 11 || store.nextMermaid() != nil {
		t.Fatalf("%+v %+v %q", actual.images, narrow.images, render(100))
	}
	if !strings.Contains(string(actual.text), "After") || strings.Contains(string(actual.text), "graph") {
		t.Fatal(string(actual.text))
	}
}

func TestMermaid_GivenRex_WhenWidthIsLimited_ThenKeepPlaceholdersOffTheRightBorder(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "rex")
	for _, prefix := range []string{"", "> "} {
		store := newMemoryDetailImageStore()
		renderer := glamourMarkdownRenderer{imageStore: store, imageProtocol: kittyImageProtocol{support: fakeImageProtocolSupport{supported: true}}, terminalCellSize: fixedTerminalCellSize{8, 16}}
		source := prefix + "Before\n" + prefix + strings.ReplaceAll(mermaidBlock, "\n", "\n"+prefix) + "\n" + prefix + "After"
		render := func() string { return renderPullRequestMarkdown(source, "", renderer, 16, "") }
		render()
		store.finishMermaid(store.nextMermaid().render())
		actual := newDetailDocument(render(), 16)
		if len(actual.images) != 1 || actual.images[0].column+actual.images[0].columns >= 16 || actual.images[0].line == 0 {
			t.Fatalf("%q %+v", render(), actual.images)
		}
		ranges := detailSearchMatchRanges(actual.searchMatches("A"))
		image := actual.images[0]
		for i := range image.rows {
			row := actual.rows[actual.lineStartRows[image.line+i]]
			line := renderDetailRow(actual, row, ranges, detailViewState{})
			if !strings.Contains(line, backgroundColorEscape(theme.SearchHighlightHex)+"⠀") || ansi.StringWidth(line) != image.column+image.columns {
				t.Fatalf("prefix %q row %d: %q", prefix, i, line)
			}
		}
	}
}

func TestMermaid_GivenLongLabels_WhenRendered_ThenKeepBreaksAndIdentifiers(t *testing.T) {
	expected := "long_identifier_that_must_not_be_split"
	actual, err := renderMermaid("graph TD\nA[First<br/>"+expected+"] --> B[This sentence has many words and needs a line break]", theme.DefaultPalette())
	if err != nil || !strings.Contains(actual.labels, "First\n"+expected) || strings.Count(actual.labels, "\n") < 3 {
		t.Fatal(actual.labels, err)
	}
}

func TestMermaid_GivenSequenceMessage_WhenWrapped_ThenPreserveBreaksAndOneArrow(t *testing.T) {
	actual, err := renderMermaid("sequenceDiagram\nA->>B: First<br/>A_long_unbroken_identifier_that_stays_whole", theme.DefaultPalette())
	if err != nil || !strings.Contains(actual.labels, "First\nA_long_unbroken_identifier_that_stays_whole") {
		t.Fatal(actual.labels, err)
	}
}

func TestMermaid_GivenReadingPosition_WhenDiagramExpands_ThenKeepTextInPlace(t *testing.T) {
	before := newDetailDocument("pending\nsecond\nthird", 80)
	after := newDetailDocument("a\nb\nc\nsecond\nthird", 80)
	actual := detailViewState{originRow: 1, cursor: detailPosition{line: 2}}
	actual.restoreMermaidPosition(before, after)
	if actual.originRow != 3 || actual.cursor.line != 4 {
		t.Fatal(actual)
	}
}
