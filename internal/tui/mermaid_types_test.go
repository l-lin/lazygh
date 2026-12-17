package tui

import (
	"bytes"
	"image/png"
	"strings"
	"testing"

	githubdomain "github.com/l-lin/lazygh/internal/github"
	"github.com/l-lin/lazygh/internal/theme"
)

const mermaidClass = `classDiagram
namespace Core {
 class Box~T~ {
 <<interface>>
 -T item
 +get() T
 }
 class Item
}
Box "1" *-- "many" Item : contains`

const mermaidER = `erDiagram
USER ||--o{ ORDER : places
USER {
 int id PK
 string name UK "public name"
}
ORDER {
 int user_id FK
}`

const mermaidState = `stateDiagram-v2
[*] --> Waiting
state "In progress" as Busy
Waiting --> Busy : start
Busy --> [*]
note right of Busy : processing`

func TestMermaid_GivenStructuredDiagrams_WhenRendered_ThenPNGAndSearchPreserveContent(t *testing.T) {
	for _, tt := range []struct {
		name, source string
		expected     []string
	}{
		{"class", mermaidClass, []string{"Core", "Box~T~", "«interface»", "-T item", "+get() T", "1", "many", "Item", "contains"}},
		{"class relations", "classDiagram\nA <|-- B\nB ..|> C\nC o-- D\nD --> E\nE ..> F\nF : +run()", []string{"A", "F", "+run()"}},
		{"ER", mermaidER, []string{"USER", "ORDER", "places", "int id PK", `string name UK "public name"`, "int user_id FK", "1", "0..N"}},
		{"ER dashed", "erDiagram\nA |o..|{ B : links", []string{"0..1", "1..N", "links"}},
		{"state", mermaidState, []string{"Waiting", "In progress", "start", "processing"}},
		{"multiline note", "stateDiagram-v2\nA --> B\nnote left of A\nFirst line\nsecond line\nend note", []string{"First line second line"}},
		{"legacy state", "stateDiagram\nIdle --> Running : go", []string{"Idle", "Running", "go"}},
		{"composite state", "stateDiagram-v2\nstate Active {\n[*] --> Ready\nReady --> [*]\n}", []string{"Active", "Ready"}},
		{"nested state", "stateDiagram-v2\nstate Active {\nstate Inner {\nIdle --> Done\n}\n}", []string{"Active", "Inner", "Idle", "Done"}},
		{"state description", "stateDiagram\nA : Available\nA --> B", []string{"Available", "B"}},
		{"state branches", "stateDiagram-v2\nstate Split <<fork>>\nstate Merge <<join>>\nstate Decide <<choice>>\nDecide --> Split : yes\nSplit --> A\nSplit --> B\nA --> Merge\nB --> Merge\nMerge --> Done", []string{"yes", "A", "B", "Done"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := renderMermaid(tt.source, theme.DefaultPalette())
			if err != nil {
				t.Fatal(err)
			}
			if _, err := png.Decode(bytes.NewReader(actual.png)); err != nil {
				t.Fatal(err)
			}
			for _, expected := range tt.expected {
				if !strings.Contains("\n"+actual.labels+"\n", "\n"+expected+"\n") {
					t.Errorf("missing %q in %q", expected, actual.labels)
				}
			}
		})
	}
}

func TestMermaid_GivenQuotedDiagrams_WhenWrapDisabled_ThenImagesFitAndLabelsMatchOnce(t *testing.T) {
	for _, tt := range []struct{ source, label string }{{mermaidClass, "item"}, {mermaidER, "name"}, {mermaidState, "processing"}} {
		store := newMemoryDetailImageStore()
		renderer := glamourMarkdownRenderer{imageStore: store, imageProtocol: kittyImageProtocol{support: fakeImageProtocolSupport{supported: true}}, terminalCellSize: fixedTerminalCellSize{8, 16}}
		body := "> ```mermaid\n> " + strings.ReplaceAll(tt.source, "\n", "\n> ") + "\n> ```"
		render := func() detailDocument {
			return newDetailDocument(renderPullRequestDescriptionWithWordWrap(githubdomain.PullRequest{}, githubdomain.PullRequestDetail{Body: body}, renderer, 16, false), 16)
		}
		render()
		job := store.nextMermaid()
		if job == nil {
			t.Fatal(body)
		}
		store.finishMermaid(job.render())
		actual := render()
		if len(actual.images) != 1 || actual.images[0].column+actual.images[0].columns > 16 || len(actual.searchMatches(tt.label)) != 1 {
			t.Fatalf("%s: %+v", tt.label, actual.images)
		}
	}
}

func TestMermaid_GivenDarkStateDiagram_WhenRenderingNote_ThenUseStateFill(t *testing.T) {
	diagram, err := renderMermaid(mermaidState, theme.ResolvePaletteWithPreset(theme.DarkPresetName, theme.Palette{}))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(diagram.png))
	if err != nil {
		t.Fatal(err)
	}
	// Sample the inside margins of the last state and its right-hand note.
	bounds := img.Bounds()
	y := bounds.Dy() * 2 / 3
	expected := img.At(20, y)
	actual := img.At(bounds.Dx()-20, y)
	if actual != expected {
		t.Fatalf("note fill %v, expected %v", actual, expected)
	}
}

func TestMermaid_GivenVerticalRelationship_WhenRendered_ThenLineDoesNotCrossLabel(t *testing.T) {
	actual, err := renderMermaid("erDiagram\nA ||--o{ B : i   i", theme.DefaultPalette())
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(actual.png))
	if err != nil {
		t.Fatal(err)
	}
	center := img.Bounds().Max.Div(2)
	expected := img.At(0, 0)
	if img.At(center.X, center.Y-6) != expected {
		t.Error("relationship line crosses label")
	}
}

func TestMermaid_GivenLossySyntax_WhenRendered_ThenRejectImage(t *testing.T) {
	for _, source := range []string{
		"classDiagram\nclass A {\n+run()",
		"classDiagram\nclass A\nstyle A fill:#ffffff",
		"classDiagram\nA:::hot",
		`erDiagram
"Sales Order" ||--o{ ITEM : contains`,
		"erDiagram\nA[Alias]",
		"erDiagram\nA xx--xx B : invalid",
		"stateDiagram\nstate S {\nA\n--\nB\n}",
		"stateDiagram-v2\nA --> B\nclassDef hot fill:red",
		"stateDiagram\nstate S {\nA",
		"stateDiagram\nA:::hot",
		"stateDiagram\nstate S {\nS --> A\n}",
		"stateDiagram\nA --> A",
		"stateDiagram\nA : Available\nA : Offline",
		"stateDiagram\n__start__ --> A",
	} {
		if _, actual := renderMermaid(source, theme.DefaultPalette()); actual != errMermaidSyntax {
			t.Errorf("%q: got %v", source, actual)
		}
	}
}
