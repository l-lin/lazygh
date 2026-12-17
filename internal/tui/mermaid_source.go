package tui

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const mermaidSourceLimit = 32 << 10

// Reject syntax that the renderer can silently discard. Keep a count of directed
// edges and check the labels against the generated SVG before rasterization.
type mermaidInput struct {
	source      string
	edges       int
	required    []string
	cardAnchors []string
}

var (
	mermaidFlowHeader  = regexp.MustCompile(`^(graph|flowchart)\s+(TD|TB|LR|RL|BT)$`)
	mermaidNode        = regexp.MustCompile(`^([\w-]+)(?:\[([^\[\]]+)\]|\{([^{}]+)\}|\(([^()]+)\))?(\s+--\s+([^|\s][^|]*))?$`)
	mermaidStyle       = regexp.MustCompile(`^style\s+([\w-]+)\s+fill:(#[a-fA-F0-9]{6})(?:,\s*color:(#[a-fA-F0-9]{6}))?$`)
	mermaidMessage     = regexp.MustCompile(`^([\w-]+?)\s*--?>>\s*([\w-]+)\s*:\s*(.+)$`)
	mermaidParticipant = regexp.MustCompile(`^participant\s+([\w-]+)(?:\s+as\s+(.+))?$`)
)

func normalizeMermaidBreaks(label string) string {
	return strings.NewReplacer("<br/>", "\n", "<br />", "\n", "<br>", "\n", "\\n", "\n").Replace(label)
}

func wrapMermaidLabel(label string) string {
	var lines []string
	for _, line := range strings.Split(normalizeMermaidBreaks(label), "\n") {
		current := ""
		for _, word := range strings.Fields(line) {
			if current == "" {
				current = word
				continue
			}
			if utf8.RuneCountInString(current)+1+utf8.RuneCountInString(word) > 32 {
				lines = append(lines, current)
				current = word
			} else {
				current += " " + word
			}
		}
		lines = append(lines, current)
	}
	return strings.Join(lines, "<br>")
}

func prepareMermaid(source string, textColor string) (mermaidInput, error) {
	var input mermaidInput
	if len(source) > mermaidSourceLimit {
		return input, errMermaidSize
	}
	if !utf8.ValidString(source) {
		return input, errMermaidSyntax
	}
	lines := strings.FieldsFunc(source, func(r rune) bool { return r == '\n' || r == ';' })
	if len(lines) > 128 {
		return input, errMermaidSize
	}
	var statements []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		if len(line) > 1024 {
			return input, errMermaidSize
		}
		statements = append(statements, line)
	}
	if len(statements) == 0 {
		return input, errMermaidSyntax
	}
	switch statements[0] {
	case "classDiagram", "erDiagram":
		return prepareMermaidRelations(statements)
	case "stateDiagram", "stateDiagram-v2":
		return prepareMermaidStates(statements)
	}
	sequence := statements[0] == "sequenceDiagram"
	if !sequence && !mermaidFlowHeader.MatchString(statements[0]) {
		switch strings.Fields(statements[0])[0] {
		case "graph", "flowchart":
			return input, errMermaidSyntax
		default:
			return input, errMermaidType
		}
	}
	names := map[string]string{}
	var depth int
	for i, line := range statements[1:] {
		if sequence {
			switch {
			case mermaidParticipant.MatchString(line):
				m := mermaidParticipant.FindStringSubmatch(line)
				names[m[1]] = m[2]
			case mermaidMessage.MatchString(line):
				m := mermaidMessage.FindStringSubmatch(line)
				for _, id := range m[1:3] {
					if _, ok := names[id]; !ok {
						names[id] = id
					}
				}
				// The sequence renderer shares a row between a branch title and its first message.
				// Reserve rows with arrowless lines. Remove the lines before rasterization.
				parts := strings.Split(wrapMermaidLabel(m[3]), "<br>")
				var rows []string
				spacer := m[1] + "->" + m[2] + ": "
				if strings.HasPrefix(statements[i], "alt ") || strings.HasPrefix(statements[i], "else ") {
					rows = append(rows, spacer)
				}
				for _, part := range parts[:len(parts)-1] {
					rows = append(rows, spacer+part)
				}
				rows = append(rows, strings.TrimSuffix(line, m[3])+parts[len(parts)-1])
				statements[i+1] = strings.Join(rows, "\n")
				input.required = append(input.required, parts...)
				input.edges++
			case strings.HasPrefix(line, "alt "), strings.HasPrefix(line, "else "):
				keyword, label, _ := strings.Cut(line, " ")
				if keyword == "alt" {
					depth++
				} else if depth == 0 {
					return input, errMermaidSyntax
				}
				input.required = append(input.required, "["+strings.TrimSpace(label)+"]")
			case line == "end" && depth > 0:
				depth--
			default:
				return input, errMermaidSyntax
			}
			continue
		}
		if m := mermaidStyle.FindStringSubmatch(line); m != nil {
			if _, ok := names[m[1]]; !ok {
				return input, errMermaidSyntax
			}
			foreground := readableForegroundHexForBackgroundWithMinimum(m[3], m[2], 4.5, textColor)
			statements[i+1] = "style " + m[1] + " fill:" + m[2] + ",color:" + foreground
			continue
		}
		nodes := strings.Split(line, "-->")
		input.edges += len(nodes) - 1
		if input.edges > 128 {
			return input, errMermaidSize
		}
		for j, node := range nodes {
			node = strings.TrimSpace(node)
			if j > 0 && strings.HasPrefix(node, "|") {
				label, rest, ok := strings.Cut(node[1:], "|")
				if !ok {
					return input, errMermaidSyntax
				}
				wrapped := wrapMermaidLabel(label)
				nodes[j] = strings.Replace(nodes[j], "|"+label+"|", "|"+wrapped+"|", 1)
				input.required = append(input.required, wrapped)
				node = strings.TrimSpace(rest)
			}
			m := mermaidNode.FindStringSubmatch(node)
			if m == nil {
				return input, errMermaidSyntax
			}
			// Convert A -- label --> B to A -->|label| B for the renderer.
			if m[5] != "" {
				if j+1 == len(nodes) || strings.HasPrefix(strings.TrimSpace(nodes[j+1]), "|") {
					return input, errMermaidSyntax
				}
				node = strings.TrimSuffix(node, m[5])
				nodes[j] = strings.TrimSuffix(strings.TrimSpace(nodes[j]), m[5]) + " "
				nodes[j+1] = "|" + m[6] + "| " + strings.TrimSpace(nodes[j+1])
			}
			id, label := m[1], strings.Trim(strings.Join(m[2:5], ""), `"`)
			if label != "" {
				wrapped := wrapMermaidLabel(label)
				prefix := strings.TrimSuffix(strings.TrimSpace(nodes[j]), node)
				nodes[j] = prefix + id + strings.Replace(node[len(id):], label, wrapped, 1)
				label = wrapped
			}
			if _, ok := names[id]; !ok || label != "" {
				names[id] = label
			}
		}
		statements[i+1] = strings.Join(nodes, "-->")
	}
	if depth != 0 || len(names) == 0 {
		return input, errMermaidSyntax
	}
	for id, label := range names {
		if label == "" {
			label = id
		}
		input.required = append(input.required, label)
	}
	input.source = strings.Join(statements, "\n")
	if len(input.source) > mermaidSourceLimit || strings.Count(input.source, "\n") >= 128 {
		return mermaidInput{}, errMermaidSize
	}
	return input, nil
}
