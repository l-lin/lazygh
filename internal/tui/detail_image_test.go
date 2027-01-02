package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/l-lin/lazygh/internal/theme"
)

func TestGlamourMarkdownRenderer_GivenRex_WhenRendering_ThenEnableImagesAndMermaid(t *testing.T) {
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("TERM_PROGRAM", "rex")
	store := newMemoryDetailImageStore()
	store.Store("https://example.com/image.png", loadedDetailImage{pixelWidth: 40, pixelHeight: 20})
	renderer := glamourMarkdownRenderer{imageStore: store, terminalCellSize: fixedTerminalCellSize{8, 16}}
	source := "![Example](https://example.com/image.png)\n\n" + mermaidBlock
	render := func() detailDocument {
		return newDetailDocument(renderPullRequestMarkdown(source, "", renderer, 80, ""), 80)
	}
	pending := render()
	job := store.nextMermaid()
	if job == nil || len(pending.images) != 1 {
		t.Fatalf("expected an image and a pending diagram: %s", string(pending.text))
	}
	store.finishMermaid(job.render())
	if actual := render(); len(actual.images) != 2 {
		t.Fatalf("expected both images: %s", string(actual.text))
	}
}

func TestGlamourMarkdownRenderer_GivenALoadedImageAndKittyProtocol_WhenRendering_ThenItTracksAnImagePlacementWithoutFallbackText(t *testing.T) {
	renderer := glamourMarkdownRenderer{
		imageStore: &fakeDetailImageStore{
			imagesBySource: map[string]storedDetailImage{"https://example.com/diagram.png": {imageID: 42, pixelWidth: 40, pixelHeight: 20, pngData: []byte("png")}},
		},
		imageProtocol:    kittyImageProtocol{support: fakeImageProtocolSupport{supported: true}},
		terminalCellSize: fixedTerminalCellSize{width: 10, height: 10},
	}

	actual, actualErr := renderer.Render("![Architecture](https://example.com/diagram.png)", 12)

	then_noError(t, actualErr)
	actualDocument := newDetailDocumentWithWrap(actual, 12, false)
	if len(actualDocument.images) != 1 {
		t.Fatalf("expected one tracked image placement, actual %d", len(actualDocument.images))
	}
	actualImage := actualDocument.images[0]
	if actualImage.imageID != 42 {
		t.Fatalf("expected image id %d, actual %d", 42, actualImage.imageID)
	}
	if actualImage.columns != 4 || actualImage.rows != 2 {
		t.Fatalf("expected the image placement to use 4 columns and 2 rows, actual %d columns and %d rows", actualImage.columns, actualImage.rows)
	}
	if actualDocument.rowCount() != 2 {
		t.Fatalf("expected the rendered markdown to keep %d image rows, actual %d", 2, actualDocument.rowCount())
	}
	if strings.Contains(actual, "Architecture") {
		t.Fatalf("expected the rendered markdown to drop the fallback alt text once the image is displayed, actual %q", actual)
	}
	if strings.Contains(actual, "https://example.com/diagram.png") {
		t.Fatalf("expected the rendered markdown to drop the fallback URL once the image is displayed, actual %q", actual)
	}
}

func TestGlamourMarkdownRenderer_GivenAnUnloadedImage_WhenRendering_ThenItFallsBackToAnInlineLabelAndAnUnderlinedLink(t *testing.T) {
	renderer := glamourMarkdownRenderer{
		imageStore:       &fakeDetailImageStore{},
		imageProtocol:    kittyImageProtocol{support: fakeImageProtocolSupport{supported: true}},
		terminalCellSize: fixedTerminalCellSize{width: 10, height: 10},
	}

	actual, actualErr := renderer.Render("![Architecture](https://example.com/diagram.png)", 80)

	then_noError(t, actualErr)
	actualDocument := newDetailDocumentWithWrap(actual, 80, false)
	if len(actualDocument.images) != 0 {
		t.Fatalf("expected no tracked image placements without a loaded image, actual %d", len(actualDocument.images))
	}
	lineIndex, visibleLine := given_detailDocumentLineContaining(t, actualDocument, "https://example.com/diagram.png")
	expected := iconMarkdownImage + " Architecture https://example.com/diagram.png"
	if visibleLine != expected {
		t.Fatalf("expected the fallback line %q, actual %q", expected, visibleLine)
	}
	urlIndex := given_runeIndexInString(t, visibleLine, "https://example.com/diagram.png")
	if !strings.Contains(actualDocument.lineStylePrefixes[lineIndex][urlIndex], underlineEscape) {
		t.Fatalf("expected the fallback URL to be underlined, actual prefix %q", actualDocument.lineStylePrefixes[lineIndex][urlIndex])
	}
}

func TestRenderCommentBoxWithMetadata_GivenAKittyImageBody_WhenFormatting_ThenItPreservesTheImagePlacementInsideTheBoxPadding(t *testing.T) {
	renderer := glamourMarkdownRenderer{
		imageStore: &fakeDetailImageStore{
			imagesBySource: map[string]storedDetailImage{"https://example.com/diagram.png": {imageID: 42, pixelWidth: 40, pixelHeight: 20, pngData: []byte("png")}},
		},
		imageProtocol:    kittyImageProtocol{support: fakeImageProtocolSupport{supported: true}},
		terminalCellSize: fixedTerminalCellSize{width: 10, height: 10},
	}
	body, actualErr := renderer.Render("![Architecture](https://example.com/diagram.png)", 12)
	then_noError(t, actualErr)

	actual := renderCommentBoxWithMetadata(nil, "", nil, body, 18)
	actualDocument := newDetailDocumentWithWrap(actual, 18, false)

	if len(actualDocument.images) != 1 {
		t.Fatalf("expected one tracked image placement inside the comment box, actual %d", len(actualDocument.images))
	}
	actualImage := actualDocument.images[0]
	if actualImage.line != 2 {
		t.Fatalf("expected the image to start on the first boxed body line, actual line %d", actualImage.line)
	}
	if actualImage.column != 2 {
		t.Fatalf("expected the image to start after the border and padding, actual column %d", actualImage.column)
	}
}

func TestRenderDetailRow_GivenAnEmptyRowWithAKittyImagePlacement_WhenRendering_ThenItEmitsUnicodePlaceholders(t *testing.T) {
	document := detailDocument{
		images: []detailImagePlacement{{line: 0, column: 0, imageID: 42, columns: 2, rows: 2}},
		rows:   []detailWrappedRow{{line: 0, startColumn: 0, endColumn: 0, empty: true}},
	}

	actual := renderDetailRow(document, document.rows[0], nil, newDetailViewState())

	if !strings.Contains(actual, string(kittyImagePlaceholderRune)) {
		t.Fatalf("expected kitty unicode placeholders in the rendered row, actual %q", actual)
	}
}

func TestProtocolDetailImageManager_GivenCurrentImages_WhenSyncing_ThenItTransmitsNewImagesAndDeletesStaleOnes(t *testing.T) {
	store := &fakeDetailImageStore{imagesByID: map[uint32]storedDetailImage{
		42: {imageID: 42, pixelWidth: 40, pixelHeight: 20, pngData: []byte("first")},
		77: {imageID: 77, pixelWidth: 20, pixelHeight: 20, pngData: []byte("second")},
	}}
	terminal := &fakeGraphicsTerminal{}
	subject := protocolDetailImageManager{
		imageStore:    store,
		imageProtocol: kittyImageProtocol{support: fakeImageProtocolSupport{supported: true}},
		terminal:      terminal,
	}

	subject.Sync([]detailImagePlacement{{imageID: 42, columns: 4, rows: 2}, {imageID: 77, columns: 2, rows: 2}})
	subject.Sync([]detailImagePlacement{{imageID: 77, columns: 2, rows: 2}})

	actual := strings.Join(terminal.commands, "\n")
	for _, expected := range []string{"a=t", "i=42", "i=77", "U=1", "d=I"} {
		if !strings.Contains(actual, expected) {
			t.Fatalf("expected image sync commands to contain %q, actual %q", expected, actual)
		}
	}
}

func TestWrapGraphicsCommandForTmux_GivenAGraphicsCommand_WhenWrapping_ThenItUsesTmuxPassthrough(t *testing.T) {
	actual := wrapGraphicsCommandForTmux("\x1b_Ga=t,q=2,f=100,i=42,m=0;Zm9v\x1b\\")

	if !strings.HasPrefix(actual, "\x1bPtmux;") {
		t.Fatalf("expected tmux passthrough prefix, actual %q", actual)
	}
	if !strings.HasSuffix(actual, "\x1b\\") {
		t.Fatalf("expected tmux passthrough suffix, actual %q", actual)
	}
	if strings.Count(actual, "\x1b") < 4 {
		t.Fatalf("expected tmux passthrough to escape embedded ESC bytes, actual %q", actual)
	}
}

type fakeDetailImageStore struct {
	imagesBySource map[string]storedDetailImage
	imagesByID     map[uint32]storedDetailImage
}

func (store *fakeDetailImageStore) Store(source string, image loadedDetailImage) storedDetailImage {
	if store.imagesBySource == nil {
		store.imagesBySource = map[string]storedDetailImage{}
	}
	if store.imagesByID == nil {
		store.imagesByID = map[uint32]storedDetailImage{}
	}
	storedImage := storedDetailImage{imageID: image.imageID, pixelWidth: image.pixelWidth, pixelHeight: image.pixelHeight, pngData: image.pngData}
	store.imagesBySource[source] = storedImage
	store.imagesByID[storedImage.imageID] = storedImage
	return storedImage
}

func (store *fakeDetailImageStore) ImageBySource(source string) (storedDetailImage, bool) {
	image, ok := store.imagesBySource[source]
	return image, ok
}

func (store *fakeDetailImageStore) ImageByID(imageID uint32) (storedDetailImage, bool) {
	image, ok := store.imagesByID[imageID]
	return image, ok
}

type fakeImageProtocolSupport struct {
	supported bool
}

func (support fakeImageProtocolSupport) Supported() bool {
	return support.supported
}

type fixedTerminalCellSize struct {
	width  int
	height int
}

func (size fixedTerminalCellSize) CellSize() (int, int, bool) {
	return size.width, size.height, true
}

type fakeGraphicsTerminal struct {
	commands []string
}

func (terminal *fakeGraphicsTerminal) WriteGraphicsCommand(command string) error {
	terminal.commands = append(terminal.commands, command)
	return nil
}

func TestRenderInlineCommentBody_GivenAnImageWithALongURL_WhenRenderingNarrow_ThenItWrapsTheFallbackURL(t *testing.T) {
	const url = "https://github.com/doctolib/ai-autopilot/blob/main/docs/assets/autopilot-rounded.png?raw=true"
	markdown := "### <img src=\"" + url + "\" alt=\"✈️\" width=\"20\" height=\"20\" align=\"top\"> Autopilot\n"

	actual := ansi.Strip(renderInlineCommentBody(markdown, nil, 25))

	for _, line := range strings.Split(actual, "\n") {
		if ansi.StringWidth(line) > 25 {
			t.Fatalf("expected every line to fit width 25, actual %q", actual)
		}
	}
	if !strings.Contains(actual, "Autopilot") {
		t.Fatalf("expected the heading text to stay visible, actual %q", actual)
	}
	// Wrapping splits the URL across rows, so compare the rows joined back.
	joinedRows := strings.NewReplacer("\n", "", " ", "").Replace(actual)
	if !strings.Contains(joinedRows, url) {
		t.Fatalf("expected the wrapped URL to stay complete, actual %q", actual)
	}
}
func TestRenderMarkdownImageFallback_GivenALongURL_WhenRenderingNarrow_ThenEveryURLFragmentLinksTheFullTarget(t *testing.T) {
	const imageURL = "https://example.org/long/path/filename.png"

	for _, width := range []int{7, 10, 25} {
		actual := renderMarkdownImageFallback("alt text", imageURL, width)
		actualDocument := newDetailDocument(actual, width)

		if err := then_everyDocumentRowFitsWidth(actualDocument, width); err != nil {
			t.Fatalf("width %d: %s", width, err)
		}
		if err := then_documentLinkTargetsAreOnly(imageURL, actualDocument); err != nil {
			t.Fatalf("width %d: %s", width, err)
		}
		if !given_documentHasHyperlinkTarget(actualDocument, imageURL) {
			t.Fatalf("width %d: expected the fallback to keep hyperlink metadata, actual %q", width, actual)
		}
		if err := then_linkAtEveryURLFragmentReturnsTheFullURL(actualDocument, imageURL); err != nil {
			t.Fatalf("width %d: %s", width, err)
		}
	}
}

func TestRenderMarkdownImageFallback_GivenALongLabelAndURL_WhenRenderingNarrow_ThenTheURLStartsOnAFreshRow(t *testing.T) {
	const imageURL = "https://example.org/long/path/filename.png"

	actual := renderMarkdownImageFallback("A rather long label", imageURL, 10)
	actualDocument := newDetailDocument(actual, 10)

	if err := then_everyDocumentRowFitsWidth(actualDocument, 10); err != nil {
		t.Fatalf("%s", err)
	}
	labelLine, _ := given_detailDocumentLineContaining(t, actualDocument, "rather")
	firstURLLine := -1
	for line := 0; line < actualDocument.lineCount(); line++ {
		if given_lineHasHyperlinkTarget(actualDocument, line) {
			firstURLLine = line
			break
		}
	}
	if firstURLLine <= labelLine {
		t.Fatalf("expected the URL to start after the label rows, actual label line %d and URL line %d in %q", labelLine, firstURLLine, actual)
	}
	for _, row := range strings.Split(actual, "\n") {
		if strings.TrimSpace(ansi.Strip(row)) == "" {
			t.Fatalf("expected no empty fallback row, actual %q", actual)
		}
	}
}

func TestRenderMarkdownImageFallback_GivenNoURL_WhenRendering_ThenItShowsTheLabelWithoutAnEmptyRow(t *testing.T) {
	actual := renderMarkdownImageFallback("alt text", "", 25)
	expected := styleText(string(iconMarkdownImage)+" alt text", foregroundColorEscape(theme.InactiveTitleHex))

	if actual != expected {
		t.Fatalf("expected the styled label %q, actual %q", expected, actual)
	}
}

func TestRenderMarkdownImageLink_GivenANonWebTarget_WhenRendering_ThenItKeepsPlainStyledText(t *testing.T) {
	actual := renderMarkdownImageLink("mermaid:diagram", "mermaid:diagram")

	if strings.Contains(actual, "\x1b]8;;") {
		t.Fatalf("expected no OSC 8 sequence for a non-web target, actual %q", actual)
	}
	if !strings.Contains(actual, "mermaid:diagram") {
		t.Fatalf("expected the placeholder text to stay visible, actual %q", actual)
	}
}

func TestGlamourMarkdownRenderer_GivenAnImageWithATrailingHeading_WhenRenderingNarrow_ThenTheFallbackKeepsTheFullTarget(t *testing.T) {
	const imageURL = "https://example.org/long/path/filename.png"
	renderer := glamourMarkdownRenderer{imageStore: &fakeDetailImageStore{}, terminalCellSize: fixedTerminalCellSize{width: 8, height: 16}}

	actual, actualErr := renderer.Render("### ![alt text]("+imageURL+") Autopilot", 10)
	then_noError(t, actualErr)
	actualDocument := newDetailDocument(actual, 10)

	if err := then_everyDocumentRowFitsWidth(actualDocument, 10); err != nil {
		t.Fatalf("%s", err)
	}
	if !strings.Contains(actual, "Autopilot") {
		t.Fatalf("expected the heading text to stay visible, actual %q", actual)
	}
	if !given_documentHasHyperlinkTarget(actualDocument, imageURL) {
		t.Fatalf("expected the rendered document to keep hyperlink metadata, actual %q", actual)
	}
}

func TestGlamourMarkdownRenderer_GivenAdjacentImagesWithATrailingWord_WhenRenderingNarrow_ThenEveryRowFitsThePane(t *testing.T) {
	renderer := glamourMarkdownRenderer{imageStore: &fakeDetailImageStore{}, terminalCellSize: fixedTerminalCellSize{width: 8, height: 16}}
	markdown := "![one](https://example.org/one.png) ![two](https://example.org/two.png) tail"

	actual, actualErr := renderer.Render(markdown, 10)
	then_noError(t, actualErr)
	actualDocument := newDetailDocument(actual, 10)

	if err := then_everyDocumentRowFitsWidth(actualDocument, 10); err != nil {
		t.Fatalf("%s", err)
	}
	if !strings.Contains(actual, "tail") {
		t.Fatalf("expected the trailing word to stay visible, actual %q", actual)
	}
	if !given_documentHasHyperlinkTarget(actualDocument, "https://example.org/one.png") || !given_documentHasHyperlinkTarget(actualDocument, "https://example.org/two.png") {
		t.Fatalf("expected both image links to keep hyperlink metadata, actual %q", actual)
	}
}

func TestGlamourMarkdownRenderer_GivenAQuotedImage_WhenRenderingNarrow_ThenEveryRowFitsThePane(t *testing.T) {
	const imageURL = "https://example.org/long/path/filename.png"
	renderer := glamourMarkdownRenderer{imageStore: &fakeDetailImageStore{}, terminalCellSize: fixedTerminalCellSize{width: 8, height: 16}}

	actual, actualErr := renderer.Render("> quoted ![alt text]("+imageURL+")", 10)
	then_noError(t, actualErr)
	actualDocument := newDetailDocument(actual, 10)

	if err := then_everyDocumentRowFitsWidth(actualDocument, 10); err != nil {
		t.Fatalf("%s", err)
	}
	if !given_documentHasHyperlinkTarget(actualDocument, imageURL) {
		t.Fatalf("expected the quoted image to keep hyperlink metadata, actual %q", actual)
	}
}

func TestGlamourMarkdownRenderer_GivenATextFilledLine_WhenRenderingAnImage_ThenTheFallbackKeepsTheFullTarget(t *testing.T) {
	const imageURL = "https://example.org/long/path/filename.png"
	renderer := glamourMarkdownRenderer{imageStore: &fakeDetailImageStore{}, terminalCellSize: fixedTerminalCellSize{width: 8, height: 16}}

	actual, actualErr := renderer.Render(strings.Repeat("word ", 12)+"![alt text]("+imageURL+")", 25)
	then_noError(t, actualErr)
	actualDocument := newDetailDocument(actual, 25)

	if err := then_everyDocumentRowFitsWidth(actualDocument, 25); err != nil {
		t.Fatalf("%s", err)
	}
	if !given_documentHasHyperlinkTarget(actualDocument, imageURL) {
		t.Fatalf("expected the image to keep hyperlink metadata, actual %q", actual)
	}
}

func then_everyDocumentRowFitsWidth(document detailDocument, width int) error {
	for line := 0; line < document.lineCount(); line++ {
		if rowWidth := ansi.StringWidth(string(document.lines[line])); rowWidth > width {
			return fmt.Errorf("line %d: expected width %d, actual %d in %q", line, width, rowWidth, string(document.lines[line]))
		}
	}
	return nil
}

func then_linkAtEveryURLFragmentReturnsTheFullURL(document detailDocument, target string) error {
	checked := 0
	for line := 0; line < document.lineCount(); line++ {
		for column, actual := range document.lineHyperlinkTargets[line] {
			if actual == "" {
				continue
			}
			checked++
			opened, ok := document.linkAt(detailPosition{line: line, column: column})
			if !ok || opened != target {
				return fmt.Errorf("line %d column %d: expected link %q, actual %q (ok %v)", line, column, target, opened, ok)
			}
		}
	}
	if checked == 0 {
		return fmt.Errorf("expected at least one linked fragment")
	}
	return nil
}

func then_documentLinkTargetsAreOnly(target string, document detailDocument) error {
	for line := 0; line < document.lineCount(); line++ {
		for column, actual := range document.lineHyperlinkTargets[line] {
			if actual == "" {
				continue
			}
			if actual != target {
				return fmt.Errorf("line %d column %d: expected target %q, actual %q", line, column, target, actual)
			}
		}
	}
	return nil
}

func given_lineHasHyperlinkTarget(document detailDocument, line int) bool {
	for _, actual := range document.lineHyperlinkTargets[line] {
		if actual != "" {
			return true
		}
	}
	return false
}

func given_documentHasHyperlinkTarget(document detailDocument, target string) bool {
	for line := 0; line < document.lineCount(); line++ {
		for _, actual := range document.lineHyperlinkTargets[line] {
			if actual == target {
				return true
			}
		}
	}
	return false
}
