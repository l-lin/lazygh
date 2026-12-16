package tui

import (
	"bytes"
	"strings"

	"github.com/l-lin/lazygh/internal/theme"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

func renderPullRequestMarkdown(markdown, renderedHTML string, renderer MarkdownRenderer, width int, emptyMessage string) string {
	if renderer == nil {
		renderer = glamourMarkdownRenderer{}
	}
	if r, ok := renderer.(glamourMarkdownRenderer); ok && !r.mermaidDisabled && (strings.Contains(markdown, "```") || strings.Contains(markdown, "~~~")) {
		markdown = prepareMermaidMarkdown(markdown, r.actualImageProtocol().Supported())
	}
	return renderMarkdownWithFallback(prepareMarkdownForImageRendering(markdown, renderedHTML), renderer, width, emptyMessage)
}

func prepareMermaidMarkdown(markdown string, graphics bool) string {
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
		if graphics {
			_, err := prepareMermaid(string(block.Lines().Value(source)), theme.ActiveTextHex)
			if err == nil {
				return ast.WalkContinue, nil
			}
			reason = mermaidFailureReason(err)
		}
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
