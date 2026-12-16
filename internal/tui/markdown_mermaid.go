package tui

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

func renderPullRequestMarkdown(markdown, renderedHTML string, renderer MarkdownRenderer, width int, emptyMessage string) string {
	if renderer == nil {
		renderer = glamourMarkdownRenderer{}
	}
	markdown = prepareMarkdownForImageRendering(markdown, renderedHTML)
	if r, ok := renderer.(glamourMarkdownRenderer); ok && !r.mermaidDisabled && (strings.Contains(markdown, "```") || strings.Contains(markdown, "~~~")) {
		store, _ := r.imageStore.(*memoryDetailImageStore)
		if !r.actualImageProtocol().Supported() {
			store = nil
		}
		markdown = prepareMermaidMarkdown(markdown, store)
	}
	return renderMarkdownWithFallback(markdown, renderer, width, emptyMessage)
}

func prepareMermaidMarkdown(markdown string, store *memoryDetailImageStore) string {
	source := []byte(markdown)
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))
	var out strings.Builder
	start := 0
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		block, ok := node.(*ast.FencedCodeBlock)
		if !entering || !ok || !bytes.EqualFold(block.Language(source), []byte("mermaid")) {
			return ast.WalkContinue, nil
		}
		reason := "terminal graphics unavailable"

		// Keep the list marker on the notice. Continue the fence at the same
		// indentation and keep any enclosing blockquote markers.
		info := block.Info.Segment.Start
		line := strings.LastIndexByte(markdown[:info], '\n') + 1
		fence := strings.IndexAny(markdown[line:info], "`~")
		if fence < 0 {
			return ast.WalkContinue, nil
		}
		prefix := markdown[line : line+fence]
		out.WriteString(markdown[start : line+fence])
		if store != nil {
			reason = mermaidFailureReason(errMermaidSyntax)
			if end, closed := mermaidFenceEnd(markdown, block, line+fence); closed {
				key, pending, err := store.requestMermaid(string(block.Lines().Value(source)))
				if err == nil {
					if pending {
						out.WriteString("Rendering Mermaid diagram…\n")
					} else {
						out.WriteString("![Mermaid](" + key + ")\n")
					}
					start = end
					return ast.WalkContinue, nil
				}
				reason = mermaidFailureReason(err)
			}
		}
		out.WriteString("Mermaid: " + reason + "\n")
		out.WriteString(strings.Map(func(r rune) rune {
			if r == '>' || r == '\t' {
				return r
			}
			return ' '
		}, prefix))
		start = line + len(prefix)
		return ast.WalkContinue, nil
	})
	if out.Len() == 0 {
		return markdown
	}
	out.WriteString(markdown[start:])
	return out.String()
}

// Goldmark excludes the closing fence from the content lines.
func mermaidFenceEnd(markdown string, block *ast.FencedCodeBlock, opening int) (int, bool) {
	lines := block.Lines()
	if lines.Len() == 0 {
		return 0, false
	}
	end := lines.At(lines.Len() - 1).Stop
	closing, _, _ := strings.Cut(markdown[end:], "\n")
	fence := strings.TrimSpace(markdown[opening:block.Info.Segment.Start])
	return end + len(closing), strings.HasPrefix(strings.TrimLeft(closing, " >\t"), fence)
}

func mermaidFailureReason(err error) string {
	switch err {
	case errMermaidType:
		return "unsupported diagram type"
	case errMermaidSyntax:
		return "invalid or unsupported syntax"
	case errMermaidGlyph:
		return "required font unavailable"
	case errMermaidSize:
		return "diagram exceeds rendering limits"
	default:
		return "rendering failed"
	}
}
