package tui

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	glamouransi "charm.land/glamour/v2/ansi"
	"github.com/charmbracelet/x/ansi"

	"github.com/l-lin/lazygh/internal/theme"
)

const (
	glamourImageAltTokenPrefix = "⟪a:"
	glamourImageURLTokenPrefix = "⟪u:"
	glamourImageTokenSuffix    = "⟫"
)

type markdownImageToken struct {
	altText  string
	imageURL string
}

type markdownImageOccurrence struct {
	start    int
	end      int
	altText  string
	imageURL string
}

func (renderer glamourMarkdownRenderer) actualImageStore() detailImageStore {
	if renderer.imageStore != nil {
		return renderer.imageStore
	}
	return defaultDetailImageStore
}

func (renderer glamourMarkdownRenderer) actualImageProtocol() detailImageProtocol {
	if renderer.imageProtocol != nil {
		return renderer.imageProtocol
	}
	return kittyImageProtocol{}
}

func (renderer glamourMarkdownRenderer) actualTerminalCellSize() terminalCellSizeProvider {
	if renderer.terminalCellSize != nil {
		return renderer.terminalCellSize
	}
	return screenTerminalCellSize{}
}

// Turning off text wrap must not remove the width limit for graphics.
func withMarkdownImageWidth(renderer MarkdownRenderer, width int) MarkdownRenderer {
	if renderer == nil {
		renderer = glamourMarkdownRenderer{}
	}
	if r, ok := renderer.(glamourMarkdownRenderer); ok {
		r.imageWidth = width
		return r
	}
	return renderer
}

func renderMarkdownWithImageMarkers(markdown string, width, imageWidth int, imageStore detailImageStore, imageProtocol detailImageProtocol, terminalCellSize terminalCellSizeProvider) (string, error) {
	tokenizedMarkdown, tokens := tokenizeMarkdownImages(markdown)
	rendered, err := renderMarkdownWithGlamourStyle(tokenizedMarkdown, width, prettyMarkdownImageStyle())
	if err != nil {
		return "", err
	}

	return replaceRenderedMarkdownImages(rendered, imageWidth, imageStore, imageProtocol, terminalCellSize, tokens), nil
}

func prettyMarkdownImageStyle() glamouransi.StyleConfig {
	style := prettyMarkdownStyle()
	style.ImageText.Format = glamourImageAltTokenPrefix + "{{.text}}" + glamourImageTokenSuffix
	style.ImageText.Color = nil
	style.ImageText.Bold = nil
	style.ImageText.Underline = nil
	style.ImageText.Prefix = ""
	style.Image.Format = glamourImageURLTokenPrefix + "{{.text}}" + glamourImageTokenSuffix
	style.Image.Color = nil
	style.Image.Bold = nil
	style.Image.Underline = nil
	return style
}

func tokenizeMarkdownImages(markdown string) (string, map[string]markdownImageToken) {
	occurrences := collectMarkdownImageOccurrences(markdown)
	if len(occurrences) == 0 {
		return markdown, nil
	}

	tokens := make(map[string]markdownImageToken, len(occurrences))
	var builder strings.Builder
	currentIndex := 0
	for occurrenceIndex, occurrence := range occurrences {
		if occurrence.start < currentIndex {
			continue
		}
		builder.WriteString(markdown[currentIndex:occurrence.start])
		tokenID := fmt.Sprintf("%d", occurrenceIndex+1)
		tokens[tokenID] = markdownImageToken{altText: strings.TrimSpace(occurrence.altText), imageURL: strings.TrimSpace(occurrence.imageURL)}
		builder.WriteString("![")
		builder.WriteString(tokenID)
		builder.WriteString("](")
		builder.WriteString(tokenID)
		builder.WriteString(")")
		currentIndex = occurrence.end
	}
	builder.WriteString(markdown[currentIndex:])
	return builder.String(), tokens
}

func collectMarkdownImageOccurrences(markdown string) []markdownImageOccurrence {
	occurrences := make([]markdownImageOccurrence, 0)
	for index := 0; index < len(markdown); {
		startIndex := strings.Index(markdown[index:], "![")
		if startIndex < 0 {
			break
		}
		startIndex += index
		altEndIndex := strings.Index(markdown[startIndex+2:], "](")
		if altEndIndex < 0 {
			index = startIndex + 2
			continue
		}
		altEndIndex += startIndex + 2
		urlEndIndex := strings.Index(markdown[altEndIndex+2:], ")")
		if urlEndIndex < 0 {
			index = altEndIndex + 2
			continue
		}
		urlEndIndex += altEndIndex + 2
		imageURL := strings.TrimSpace(markdown[altEndIndex+2 : urlEndIndex])
		if fields := strings.Fields(imageURL); len(fields) > 0 {
			imageURL = fields[0]
		}
		occurrences = append(occurrences, markdownImageOccurrence{start: startIndex, end: urlEndIndex + 1, altText: markdown[startIndex+2 : altEndIndex], imageURL: imageURL})
		index = urlEndIndex + 1
	}
	return occurrences
}

func replaceRenderedMarkdownImages(rendered string, width int, imageStore detailImageStore, imageProtocol detailImageProtocol, terminalCellSize terminalCellSizeProvider, tokens map[string]markdownImageToken) string {
	if rendered == "" || len(tokens) == 0 {
		return rendered
	}

	var builder strings.Builder
	for index := 0; index < len(rendered); {
		altTokenID, nextIndex, ok := consumeGlamourImageToken(rendered, index, glamourImageAltTokenPrefix)
		if !ok {
			character, size := utf8.DecodeRuneInString(rendered[index:])
			builder.WriteRune(character)
			index += size
			continue
		}

		urlTokenID, afterURLIndex, urlFound := consumeFollowingGlamourImageURLToken(rendered, nextIndex)
		if !urlFound {
			builder.WriteString(rendered[index:nextIndex])
			index = nextIndex
			continue
		}

		imageToken, tokenFound := tokens[strings.TrimSpace(altTokenID)]
		if !tokenFound {
			builder.WriteString(rendered[index:afterURLIndex])
			index = afterURLIndex
			continue
		}
		if strings.TrimLeft(strings.TrimSpace(urlTokenID), "/") != strings.TrimSpace(altTokenID) {
			builder.WriteString(rendered[index:afterURLIndex])
			index = afterURLIndex
			continue
		}

		// Glamour wrapped the text before the token existed, so measure the space
		// left on the built output, not on `rendered`: earlier tokens on the same
		// line already became wider blocks here.
		//
		//   built:  "Text before [block]"
		//   source: "Text before ⟪a:1⟫⟪u:1⟫"
		//
		// When the prefix leaves less than the preferred minimum, the block
		// moves to a fresh row instead of overflowing the pane. The floor of 8
		// stays a preference: it never makes the block wider than the pane.
		lineWidth := currentOutputLineWidth(&builder)
		indent, available := 0, width
		switch {
		case width < 1:
			// Unknown width: keep the narrow fallback the only safe choice.
			available = minimumInlineImageWidth
		case lineWidth == 0:
			available = width
		case width-lineWidth >= minimumInlineImageWidth:
			indent, available = lineWidth, width-lineWidth
		default:
			builder.WriteString("\n")
			available = width
		}
		block := renderRenderedMarkdownImageBlock(imageToken.altText, imageToken.imageURL, available, imageStore, imageProtocol, terminalCellSize)
		if indent > 0 {
			block = strings.ReplaceAll(block, "\n", "\n"+strings.Repeat(" ", indent))
		}
		builder.WriteString(block)
		index = afterURLIndex

		// Text after a multiline block cannot fit the last block row. Start it
		// on a fresh row when it does not fit; keep any following newline as is.
		if strings.ContainsRune(block, '\n') {
			if trailing, ok := trailingTextOnRenderedLine(rendered, index); ok {
				lastRow := block[strings.LastIndexByte(block, '\n')+1:]
				if ansi.StringWidth(lastRow)+ansi.StringWidth(trailing) > width {
					builder.WriteString("\n")
				}
			}
		}
	}

	return builder.String()
}

func consumeGlamourImageToken(rendered string, startIndex int, prefix string) (string, int, bool) {
	if !strings.HasPrefix(rendered[startIndex:], prefix) {
		return "", startIndex, false
	}

	var builder strings.Builder
	for index := startIndex + len(prefix); index < len(rendered); {
		if strings.HasPrefix(rendered[index:], glamourImageTokenSuffix) {
			return builder.String(), index + len(glamourImageTokenSuffix), true
		}
		if rendered[index] == '\x1b' {
			if sequence, nextIndex, ok := consumeCSISequence(rendered, index); ok {
				if strings.HasSuffix(sequence, "m") {
					index = nextIndex
					continue
				}
			}
			if _, nextIndex, ok := consumeOSCSequence(rendered, index); ok {
				index = nextIndex
				continue
			}
		}

		character, size := utf8.DecodeRuneInString(rendered[index:])
		builder.WriteRune(character)
		index += size
	}

	return "", startIndex, false
}

func consumeFollowingGlamourImageURLToken(rendered string, startIndex int) (string, int, bool) {
	for index := startIndex; index < len(rendered); {
		if strings.HasPrefix(rendered[index:], glamourImageURLTokenPrefix) {
			return consumeGlamourImageToken(rendered, index, glamourImageURLTokenPrefix)
		}
		if rendered[index] == '\x1b' {
			if sequence, nextIndex, ok := consumeCSISequence(rendered, index); ok {
				if strings.HasSuffix(sequence, "m") {
					index = nextIndex
					continue
				}
			}
			if _, nextIndex, ok := parseDetailImageMarkerSequence(rendered, index); ok {
				index = nextIndex
				continue
			}
			if _, nextIndex, ok := consumeOSCSequence(rendered, index); ok {
				index = nextIndex
				continue
			}
		}

		character, size := utf8.DecodeRuneInString(rendered[index:])
		if unicode.IsSpace(character) {
			index += size
			continue
		}
		break
	}

	return "", startIndex, false
}

// minimumInlineImageWidth is the narrowest fallback width worth wrapping to:
// below it the text breaks into one column per row.
const minimumInlineImageWidth = 8

func currentOutputLineWidth(builder *strings.Builder) int {
	built := builder.String()
	return ansi.StringWidth(built[strings.LastIndexByte(built, '\n')+1:])
}

func renderRenderedMarkdownImageBlock(altText string, imageURL string, width int, imageStore detailImageStore, imageProtocol detailImageProtocol, terminalCellSize terminalCellSizeProvider) string {
	fallback := renderMarkdownImageFallback(altText, imageURL, width)
	if imageStore == nil || strings.TrimSpace(imageURL) == "" || imageProtocol == nil || !imageProtocol.Supported() {
		return fallback
	}

	storedImage, ok := imageStore.ImageBySource(imageURL)
	if !ok {
		return fallback
	}

	cellWidth, cellHeight, cellSizeKnown := 0, 0, false
	if terminalCellSize != nil {
		cellWidth, cellHeight, cellSizeKnown = terminalCellSize.CellSize()
	}
	if !cellSizeKnown {
		cellWidth = 8
		cellHeight = 16
	}
	// Keep the search color outside the opaque Kitty pixels.
	gutter := ""
	if storedImage.labels != "" && width > 1 {
		gutter = "⠀"
		width--
	}
	imageColumns, imageRows := imageProtocol.Bounds(width, storedImage.pixelWidth, storedImage.pixelHeight, cellWidth, cellHeight)
	if imageColumns < 1 || imageRows < 1 {
		return fallback
	}

	lines := make([]string, 0, imageRows)
	lines = append(lines, gutter+encodeDetailImageMarker(detailImageSpec{labels: storedImage.labels, imageID: storedImage.imageID, columns: imageColumns, rows: imageRows}))
	for row := 1; row < imageRows; row++ {
		lines = append(lines, gutter+ansiReset)
	}
	return strings.Join(lines, "\n")
}

// The fallback substitutes image tokens after Glamour wrapped the text, so
// long URLs would otherwise hard-wrap at the pane edge. Wrap the label and
// the URL on separate rows: sharing rows pushes one of them into a single
// column. A URL has no spaces, so a hardwrap is the only fit.
func renderMarkdownImageFallback(altText string, imageURL string, width int) string {
	label := renderMarkdownImageLabel(altText)
	trimmedImageURL := strings.TrimSpace(imageURL)
	fallback := strings.Join(filterEmptyStrings([]string{label, renderMarkdownImageLink(trimmedImageURL, trimmedImageURL)}), " ")
	if width < 1 || ansi.StringWidth(fallback) <= width {
		return fallback
	}

	// Hardwrap drops the styles, so wrap the plain text and style each row.
	rows := make([]string, 0, 4)
	for _, row := range strings.Split(ansi.Hardwrap(markdownImageFallbackLabel(altText), width, false), "\n") {
		if row != "" {
			rows = append(rows, styleText(row, foregroundColorEscape(theme.InactiveTitleHex)))
		}
	}
	for _, row := range strings.Split(ansi.Hardwrap(trimmedImageURL, width, false), "\n") {
		if row != "" {
			// Keep the full target on every fragment so the link opener and
			// linkAt read the whole URL, not the wrapped piece.
			rows = append(rows, renderMarkdownImageLink(trimmedImageURL, row))
		}
	}
	return strings.Join(rows, "\n")
}

func markdownImageFallbackLabel(altText string) string {
	trimmedAltText := strings.TrimSpace(altText)
	if trimmedAltText == "" {
		trimmedAltText = "Image"
	}
	return iconMarkdownImage + " " + trimmedAltText
}

func renderMarkdownImageLabel(altText string) string {
	return styleText(markdownImageFallbackLabel(altText), foregroundColorEscape(theme.InactiveTitleHex))
}

func renderMarkdownImageLink(target string, fragment string) string {
	trimmedFragment := strings.TrimSpace(fragment)
	if trimmedFragment == "" {
		return ""
	}
	trimmedTarget := strings.TrimSpace(target)
	if isWebHyperlinkTarget(trimmedTarget) {
		return hyperlinkText(trimmedTarget, styleText(trimmedFragment, foregroundColorEscape(theme.MarkdownLinkHex), underlineEscape))
	}
	// Non-web placeholders such as Mermaid keep plain styled text.
	return styleText(trimmedFragment, foregroundColorEscape(theme.MarkdownLinkHex), underlineEscape)
}

// isWebHyperlinkTarget reports whether target is safe to embed in an OSC 8
// sequence: an HTTP or HTTPS URL without control characters.
func isWebHyperlinkTarget(target string) bool {
	if target == "" {
		return false
	}
	lowered := strings.ToLower(target)
	if !strings.HasPrefix(lowered, "http://") && !strings.HasPrefix(lowered, "https://") {
		return false
	}
	for _, character := range target {
		if unicode.IsControl(character) {
			return false
		}
	}
	return true
}

// trailingTextOnRenderedLine returns the plain text between the current index
// and the next newline, when the line carries a visible token or text after
// the block. ok=false when the line ends or only whitespace follows.
func trailingTextOnRenderedLine(rendered string, index int) (string, bool) {
	rest := rendered[index:]
	if newlineIndex := strings.IndexByte(rest, '\n'); newlineIndex >= 0 {
		rest = rest[:newlineIndex]
	}
	if strings.TrimSpace(rest) == "" {
		return "", false
	}
	plain := ansi.Strip(rest)
	if strings.TrimSpace(plain) == "" {
		return "", false
	}
	return plain, true
}
