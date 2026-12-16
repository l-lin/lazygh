package tui

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

type mermaidSpan struct {
	X    float64 `xml:"x,attr"`
	Y    float64 `xml:"y,attr"`
	DY   float64 `xml:"dy,attr"`
	Text string  `xml:",chardata"`
}

var (
	mermaidRegular, _ = sfnt.Parse(goregular.TTF)
	mermaidBold, _    = sfnt.Parse(gobold.TTF)
)

func mermaidGoFont(bold bool) *sfnt.Font {
	if bold {
		return mermaidBold
	}
	return mermaidRegular
}

func mermaidFontCovers(face *sfnt.Font, label string) bool {
	if face == nil {
		return false
	}
	var buf sfnt.Buffer
	for _, r := range label {
		index, err := face.GlyphIndex(&buf, r)
		if err != nil || index == 0 {
			return false
		}
	}
	return true
}

// Only load known system fonts. Diagram text must never select a file path.
var mermaidSystemFonts = sync.OnceValue(func() []*sfnt.Font {
	var fonts []*sfnt.Font
	for _, path := range []string{"/System/Library/Fonts/Hiragino Sans GB.ttc", "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc", "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", `C:\Windows\Fonts\msyh.ttc`} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		collection, err := sfnt.ParseCollection(data)
		if err != nil {
			continue
		}
		face, err := collection.Font(0)
		if err == nil {
			fonts = append(fonts, face)
		}
	}
	return fonts
})

// The PNG renderer always uses Go fonts for <text>. Keep the original SVG
// coordinates and replace only unsupported labels with system glyph outlines.
func mermaidFallbackPath(s mermaidSpan, anchor, fill string) (string, error) {
	for _, face := range mermaidSystemFonts() {
		if mermaidFontCovers(face, s.Text) {
			return mermaidOutline(face, s, anchor, fill)
		}
	}
	return "", errMermaidGlyph
}

func mermaidOutline(face *sfnt.Font, s mermaidSpan, anchor, fill string) (string, error) {
	const size = fixed.Int26_6(14 << 6)
	var buf sfnt.Buffer
	var d strings.Builder
	var width fixed.Int26_6
	for _, r := range s.Text {
		index, err := face.GlyphIndex(&buf, r)
		if err != nil || index == 0 {
			return "", errMermaidGlyph
		}
		segments, err := face.LoadGlyph(&buf, index, size, nil)
		if err != nil {
			return "", errMermaidGlyph
		}
		for _, seg := range segments {
			d.WriteByte("MLQC"[seg.Op])
			for _, pt := range seg.Args[:[...]int{1, 1, 2, 3}[seg.Op]] {
				fmt.Fprintf(&d, "%.2f %.2f ", float64(pt.X+width)/64, float64(pt.Y)/64)
			}
		}
		advance, err := face.GlyphAdvance(&buf, index, size, font.HintingNone)
		if err != nil {
			return "", errMermaidGlyph
		}
		width += advance
	}
	if anchor == "middle" {
		s.X -= float64(width) / 128
	}
	return fmt.Sprintf(`<path transform="translate(%.2f,%.2f)" fill="%s" d="%s"/>`, s.X, s.Y+s.DY, fill, d.String()), nil
}
