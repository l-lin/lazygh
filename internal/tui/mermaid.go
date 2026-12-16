package tui

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/l-lin/lazygh/internal/theme"
	mermaid "github.com/zkrebbekx/go-mermaid"
	"github.com/zkrebbekx/go-mermaid/raster"
)

type mermaidDiagram struct {
	png    []byte
	labels string
}

var (
	errMermaidSize   = errors.New("Mermaid diagram exceeds rendering limits")
	errMermaidType   = errors.New("unsupported Mermaid diagram type")
	errMermaidSyntax = errors.New("invalid or unsupported Mermaid syntax")
	errMermaidGlyph  = errors.New("required Mermaid font unavailable")
	mermaidThemeLock sync.Mutex
)

func renderMermaid(source string, p theme.Palette) (mermaidDiagram, error) {
	bg := p.BackgroundHex
	if bg == "" {
		bg = readableMarkdownForegroundHex(p.ActiveTextHex)
	}
	text := readableForegroundHexForBackgroundWithMinimum(p.ActiveTextHex, bg, 4.5)
	fill := p.SelectedLineBackgroundHex
	r, g, b, validFill := parseHexColor(fill)
	ar, ag, ab, validAccent := parseHexColor(p.SyntaxPropertyHex)
	if validFill && validAccent {
		fill = fmt.Sprintf("#%02x%02x%02x", (7*r+ar)/8, (7*g+ag)/8, (7*b+ab)/8)
	}
	if foregroundContrastRatio(text, fill) < 4.5 {
		fill = bg
	}
	accent := readableForegroundHexForBackgroundWithMinimum(p.ActiveBorderHex, bg, 3, text)
	palette := mermaid.Palette{Background: bg, NodeFill: fill, NodeStroke: accent, Text: text, Edge: accent}
	input, err := prepareMermaid(source, palette.Text)
	if err != nil {
		return mermaidDiagram{}, err
	}
	svg, err := renderMermaidSVG(input.source, palette)
	if err != nil {
		return mermaidDiagram{}, errMermaidSyntax
	}
	if strings.HasPrefix(input.source, "sequenceDiagram") {
		svg = mermaidSpacer.ReplaceAll(svg, nil)
		svg = bytes.ReplaceAll(svg, []byte(`stroke-dasharray="3,3"`), []byte(`stroke-opacity="0.35" stroke-dasharray="3,3"`))
		svg = bytes.ReplaceAll(svg, []byte(`stroke-dasharray="2,2"`), []byte(`stroke-width="2" stroke-dasharray="6,3"`))
	}
	svg = bytes.ReplaceAll(svg, []byte(`stroke="`+accent+`"/>`), []byte(`stroke="`+accent+`" stroke-width="2"/>`))
	svg, err = prepareMermaidCanvas(svg)
	if err != nil {
		return mermaidDiagram{}, err
	}
	if bytes.Count(svg, []byte(`marker-end=`)) != input.edges {
		return mermaidDiagram{}, errMermaidSyntax
	}
	svg, labels, err := mermaidLabels(svg)
	if err != nil {
		return mermaidDiagram{}, err
	}
	counts := make(map[string]int)
	for _, label := range labels {
		counts[label]++
	}
	for _, label := range input.required {
		for _, part := range strings.Split(normalizeMermaidBreaks(label), "\n") {
			counts[part]--
			if counts[part] < 0 {
				return mermaidDiagram{}, errMermaidSyntax
			}
		}
	}
	data, err := raster.RasterizeSVG(svg, 1)
	if err != nil {
		return mermaidDiagram{}, fmt.Errorf("cannot draw Mermaid diagram: %w", err)
	}
	return mermaidDiagram{png: data, labels: strings.Join(labels, "\n")}, nil
}

func renderMermaidSVG(source string, palette mermaid.Palette) ([]byte, error) {
	// Registration and lookup use a shared process-wide theme name.
	mermaidThemeLock.Lock()
	defer mermaidThemeLock.Unlock()
	return mermaid.Render(source, mermaid.WithCustomTheme("lazygh", palette), mermaid.WithCurvedEdges(true))
}

func prepareMermaidCanvas(svg []byte) ([]byte, error) {
	var w, h float64
	_, box, ok := bytes.Cut(svg, []byte(`viewBox="0 0 `))
	if !ok {
		return nil, errMermaidSyntax
	}
	if _, err := fmt.Fscan(bytes.NewReader(box), &w, &h); err != nil {
		return nil, errMermaidSyntax
	}
	// The rasterizer allocates a full RGBA buffer and a scanline mask.
	if !(w >= 1 && h >= 1 && w <= 4096 && h <= 4096 && w*h <= 4_000_000) {
		return nil, errMermaidSize
	}
	// oksvg leaves percentage-sized backgrounds transparent.
	size := fmt.Appendf(nil, `width="%g" height="%g"`, w, h)
	svg = bytes.ReplaceAll(svg, []byte(`stroke-width="1.5"`), []byte(`stroke-width="2"`))
	return bytes.Replace(svg, []byte(`width="100%" height="100%"`), size, 1), nil
}

// Only the layout spacers have a plain stroke without a dash or arrow marker.
var mermaidSpacer = regexp.MustCompile(`<(?:line|path) [^>]* stroke="[^"]*"/>`)

var mermaidText = regexp.MustCompile(`(?s)<text\b[^>]*>.*?</text>`)

func mermaidLabels(svg []byte) ([]byte, []string, error) {
	var labels []string
	var out bytes.Buffer
	start := 0
	for _, loc := range mermaidText.FindAllIndex(svg, -1) {
		var label struct {
			mermaidSpan
			Fill   string        `xml:"fill,attr"`
			Anchor string        `xml:"text-anchor,attr"`
			Bold   string        `xml:"font-weight,attr"`
			Spans  []mermaidSpan `xml:"tspan"`
		}
		if err := xml.Unmarshal(svg[loc[0]:loc[1]], &label); err != nil {
			return nil, nil, errMermaidSyntax
		}
		spans := label.Spans
		if len(spans) == 0 {
			spans = []mermaidSpan{label.mermaidSpan}
		}
		for _, s := range spans {
			labels = append(labels, s.Text)
			if mermaidFontCovers(mermaidGoFont(label.Bold == "bold"), s.Text) {
				continue
			}
			if len(spans) != 1 {
				return nil, nil, errMermaidGlyph
			}
			path, err := mermaidFallbackPath(s, label.Anchor, label.Fill)
			if err != nil {
				return nil, nil, err
			}
			out.Write(svg[start:loc[0]])
			out.WriteString(path)
			start = loc[1]
		}
	}
	if start == 0 {
		return svg, labels, nil
	}
	out.Write(svg[start:])
	return out.Bytes(), labels, nil
}
