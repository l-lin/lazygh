package tui

import (
	"bytes"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/l-lin/lazygh/internal/theme"
)

const mermaidFlow = `flowchart TD
start[Receive request] --> B{Valid request?}
B -->|Yes| C[Process request]
B -->|No| D[Return validation error]
C --> E{Successful?}
E -->|Yes| F[Return response]
E -->|No| G[Retry processing]
G --> C
style F fill:#2ea043,color:#ffffff
style D fill:#da3633,color:#ffffff`

func TestMermaid_GivenInlineEdgeLabels_WhenRendered_ThenPreservesBranchAndNodeLabels(t *testing.T) {
	const source = `flowchart LR
    B{Baseline bucket has data?}
    B -- yes --> Y["current − 2 × baseline<br/>(× 1)"]
    B -- no --> N["0<br/>(× 0/0 = 0)"]
    Y --> S["sum(last_1d) > 50k"]
    N --> S`
	actual, err := renderMermaid(source, theme.DefaultPalette())
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"Baseline bucket has data?", "yes", "no", "current − 2 × baseline", "(× 1)", "0", "(× 0/0 = 0)", "sum(last_1d) > 50k"} {
		if !strings.Contains(actual.labels, expected) {
			t.Errorf("missing %q in %q", expected, actual.labels)
		}
	}
}

const mermaidSequence = `sequenceDiagram
participant Client
participant API
participant Database
Client->>API: Request pull request details
API->>Database: Find cached pull request
alt Cache hit
Database-->>API: Return cached details
else Cache miss
API->>Database: Store refreshed details
Database-->>API: Confirm storage
end
API-->>Client: Return pull request details`

func TestMermaid_GivenPRExamples_WhenRendered_ThenPNGPreservesLabelsAndTheme(t *testing.T) {
	for _, bg := range []string{"#141414", "#fafafa"} {
		p := theme.DefaultPalette()
		p.BackgroundHex = bg
		p.ActiveTextHex = bg
		p.SelectedLineBackgroundHex = bg
		for _, tc := range []struct {
			src      string
			expected []string
		}{
			{mermaidFlow, []string{"Receive request", "Retry processing", "Yes", "No", "Return response"}},
			{mermaidSequence, []string{"Client", "Cache hit", "Cache miss", "Return cached details", "Confirm storage"}},
			{"graph LR\nA[Début] --> B[End]", []string{"Début", "End"}},
		} {
			actual, err := renderMermaid(tc.src, p)
			if err != nil {
				t.Fatal(err)
			}
			for _, expected := range tc.expected {
				if !strings.Contains(actual.labels, expected) {
					t.Errorf("missing %q in %q", expected, actual.labels)
				}
			}
			if strings.Contains(actual.labels, "start") || strings.Contains(actual.labels, "fill:") {
				t.Fatal(actual.labels)
			}
			img, err := png.Decode(bytes.NewReader(actual.png))
			if err != nil {
				t.Fatal(err)
			}
			r, g, b, _ := parseHexColor(bg)
			expectedBackground := color.RGBA{uint8(r), uint8(g), uint8(b), 255}
			if actual := color.RGBAModel.Convert(img.At(2, 2)); actual != expectedBackground {
				t.Fatalf("background %v, expected %v", actual, expectedBackground)
			}
			counts := map[color.RGBA]int{}
			for y := range img.Bounds().Dy() {
				for x := range img.Bounds().Dx() {
					counts[color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)]++
				}
			}
			// Sample the retry path and branch divider away from text and boxes.
			switch tc.src {
			case mermaidFlow:
				if img.At(306, 365) == expectedBackground && img.At(305, 365) == expectedBackground {
					t.Fatal("missing retry path")
				}
				foundDarkText := false
				for y := 390; y < 414; y++ {
					for x := 30; x < 145; x++ {
						_, g, _, _ := img.At(x, y).RGBA()
						if g < 0x4000 {
							foundDarkText = true
						}
					}
				}
				if !foundDarkText {
					t.Fatal("low contrast on green highlight")
				}
			case mermaidSequence:
				for _, y := range []int{78, 204, 330} {
					ink := 0
					for x := 75; x < 145; x++ {
						if img.At(x, y) != expectedBackground {
							ink++
						}
					}
					if ink < 15 {
						t.Errorf("missing message or branch at y=%d", y)
					}
				}
			}
			if tc.src == mermaidFlow && (counts[color.RGBA{46, 160, 67, 255}] < 100 || counts[color.RGBA{218, 54, 51, 255}] < 100) {
				t.Fatal("lost author highlights")
			}
		}
	}
}

func TestMermaid_GivenExcessiveDimensions_WhenCheckingBounds_ThenRejectBeforeRasterization(t *testing.T) {
	for _, box := range []string{"0 0 4097 1", "0 0 1 4097", "0 0 2001 2001", "0 0 0 1"} {
		if _, actual := prepareMermaidCanvas([]byte(`<svg viewBox="` + box + `">`)); actual != errMermaidSize {
			t.Errorf("%s: %v", box, actual)
		}
	}
}

func TestMermaid_GivenMissingGlyph_WhenCheckingFonts_ThenUseInstalledOutlinesOrRequestSource(t *testing.T) {
	actual, err := renderMermaid("graph LR\nA[Début] --> B[中文]", theme.DefaultPalette())
	for _, face := range mermaidSystemFonts() {
		if mermaidFontCovers(face, "中文") {
			if err != nil || !strings.Contains(actual.labels, "中文") {
				t.Fatalf("missing system font label: %v", err)
			}
			return
		}
	}
	if err != errMermaidGlyph {
		t.Fatalf("expected font fallback, got %v", err)
	}
}

func TestMermaid_GivenUnsafeOrIncompleteDiagram_WhenRendered_ThenRequestSource(t *testing.T) {
	for _, src := range []string{
		"", "pie\n\"A\": 1", "graph TD\nA -->", "graph TD\nA --> B\ninvalid syntax",
		"graph LR\nA[\U0010ffff] --> B", "sequenceDiagram\nalt hit\nA->>B: request",
		"graph LR\nA[" + strings.Repeat("W", 2000) + "] --> B", strings.Repeat("a", 65537),
		"graph LR\n" + strings.Repeat("A --> B\n", 300),
	} {
		actual, err := renderMermaid(src, theme.DefaultPalette())
		if err == nil || len(actual.png) != 0 {
			t.Errorf("accepted %.60q", src)
		}
	}
}
