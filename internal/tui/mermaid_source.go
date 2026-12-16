package tui

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Reject syntax that the renderer can silently discard. Keep a count of directed
// edges and check the labels against the generated SVG before rasterization.
type mermaidInput struct {
	source   string
	edges    int
	required []string
}

var (
	mermaidFlowHeader  = regexp.MustCompile(`^(graph|flowchart)\s+(TD|TB|LR|RL|BT)$`)
	mermaidNode        = regexp.MustCompile(`^([\w-]+)(?:\[([^\[\]]+)\]|\{([^{}]+)\}|\(([^()]+)\))?$`)
	mermaidStyle       = regexp.MustCompile(`^style\s+([\w-]+)\s+fill:(#[a-fA-F0-9]{6})(?:,\s*color:(#[a-fA-F0-9]{6}))?$`)
	mermaidMessage     = regexp.MustCompile(`^([\w-]+?)\s*--?>>\s*([\w-]+)\s*:\s*(.+)$`)
	mermaidParticipant = regexp.MustCompile(`^participant\s+([\w-]+)(?:\s+as\s+(.+))?$`)
)

func prepareMermaid(source string, textColor string) (mermaidInput, error) {
	var input mermaidInput
	if len(source) > 32<<10 {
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
				input.required = append(input.required, m[3])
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
				input.required = append(input.required, label)
				node = strings.TrimSpace(rest)
			}
			m := mermaidNode.FindStringSubmatch(node)
			if m == nil {
				return input, errMermaidSyntax
			}
			id, label := m[1], strings.Trim(strings.Join(m[2:], ""), `"`)
			if _, ok := names[id]; !ok || label != "" {
				names[id] = label
			}
		}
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
	return input, nil
}
