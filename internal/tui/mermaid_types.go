package tui

import (
	"regexp"
	"strings"
)

var (
	mermaidDirection   = regexp.MustCompile(`^direction (TB|BT|LR|RL)$`)
	mermaidNamespace   = regexp.MustCompile(`^namespace (\w+)\s*\{$`)
	mermaidClassDecl   = regexp.MustCompile(`^class (\w+)(~[\w, ]+~)?\s*(\{)?$`)
	mermaidClassMember = regexp.MustCompile(`^(\w+)\s*:\s*(.+)$`)
	mermaidAnnotation  = regexp.MustCompile(`^<<(\w+)>>$`)
	mermaidClassEdge   = regexp.MustCompile(`^(\w+?)\s*(?:"([^"]+)"\s*)?(<\|--|--\|>|<\|\.\.|\.\.\|>|\*--|--\*|o--|--o|-->|<--|\.\.>|<\.\.|--|\.\.)\s*(?:"([^"]+)"\s*)?(\w+)(?:\s*:\s*(.+))?$`)
	mermaidEntity      = regexp.MustCompile(`^([\w-]+)\s*(\{)?$`)
	mermaidAttribute   = regexp.MustCompile(`^[\w()\[\]-]+\s+\*?[\w-]+(?:\s+(?:PK|FK|UK)(?:,\s*(?:PK|FK|UK))*)?(?:\s+"[^"]*")?$`)
	mermaidEREdge      = regexp.MustCompile(`^([\w-]+)\s+(\|\||\|o|\}\||\}o)(--|\.\.)(\|\||o\||\|\{|o\{)\s+([\w-]+)(?:\s*:\s*(.+))?$`)
)

func (in *mermaidInput) require(labels ...string) {
	for _, label := range labels {
		if label != "" {
			in.required = append(in.required, label)
		}
	}
}

func prepareMermaidRelations(lines []string) (mermaidInput, error) {
	var in mermaidInput
	er := lines[0] == "erDiagram"
	names := map[string]string{}
	var block, namespace bool
	direction := "TB"
	for _, line := range lines[1:] {
		if strings.Contains(line, ":::") {
			return in, errMermaidSyntax
		}
		if line == "}" {
			if block {
				block = false
			} else if namespace {
				namespace = false
			} else {
				return in, errMermaidSyntax
			}
			continue
		}
		if block {
			if strings.ContainsAny(line, "{}") || (er && !mermaidAttribute.MatchString(line)) {
				return in, errMermaidSyntax
			}
			if !er {
				line = mermaidAnnotation.ReplaceAllString(line, "«$1»")
			}
			in.require(line)
			continue
		}
		if er {
			if m := mermaidEntity.FindStringSubmatch(line); m != nil {
				names[m[1]] = m[1]
				block = m[2] != ""
				continue
			}
			m := mermaidEREdge.FindStringSubmatch(line)
			if m == nil {
				return in, errMermaidSyntax
			}
			names[m[1]], names[m[5]] = m[1], m[5]
			// The ER renderer offsets the first cardinality to the right and the second to the left.
			in.cardAnchors = append(in.cardAnchors, "start", "end")
			in.require(m[6])
			in.edges++
			continue
		}
		if mermaidDirection.MatchString(line) && !namespace && in.edges == 0 {
			direction = strings.TrimPrefix(line, "direction ")
			continue
		}
		if m := mermaidNamespace.FindStringSubmatch(line); m != nil && !namespace {
			namespace = true
			in.require(m[1])
			continue
		}
		if m := mermaidClassDecl.FindStringSubmatch(line); m != nil {
			names[m[1]] = m[1] + m[2]
			block = m[3] != ""
			continue
		}
		if m := mermaidClassMember.FindStringSubmatch(line); m != nil {
			if names[m[1]] == "" {
				names[m[1]] = m[1]
			}
			in.require(mermaidAnnotation.ReplaceAllString(m[2], "«$1»"))
			continue
		}
		m := mermaidClassEdge.FindStringSubmatch(line)
		if m == nil {
			return in, errMermaidSyntax
		}
		for _, id := range []string{m[1], m[5]} {
			if names[id] == "" {
				names[id] = id
			}
		}
		// Class multiplicities use the opposite offsets from ER cardinalities.
		left, right := "end", "start"
		switch direction {
		case "BT":
			left, right = right, left
		case "LR", "RL":
			left, right = "middle", "middle"
		}
		if m[2] != "" {
			in.cardAnchors = append(in.cardAnchors, left)
		}
		if m[4] != "" {
			in.cardAnchors = append(in.cardAnchors, right)
		}
		in.require(m[2], m[4], m[6])
		in.edges++
	}
	if block || namespace || len(names) == 0 {
		return in, errMermaidSyntax
	}
	for _, name := range names {
		in.require(name)
	}
	in.source = strings.Join(lines, "\n")
	return in, nil
}

var (
	mermaidStateDecl = regexp.MustCompile(`^state (?:"([^"]+)" as )?([\w-]+)(?:\s*(\{)|\s+<<(choice|fork|join)>>)?$`)
	mermaidStateEdge = regexp.MustCompile(`^([\w-]+|\[\*\])\s*-->\s*([\w-]+|\[\*\])(?:\s*:\s*(.+))?$`)
	mermaidStateName = regexp.MustCompile(`^(\w[\w-]*)(?:\s*:\s*(.+))?$`)
	mermaidStateNote = regexp.MustCompile(`^note (?:left|right) of [\w-]+(?:\s*:\s*(.+))?$`)
)

func prepareMermaidStates(lines []string) (mermaidInput, error) {
	var in mermaidInput
	// A state must belong to one scope. The renderer visits composite members recursively.
	parents := map[string]string{}
	labels := map[string]string{}
	composites := map[string]bool{}
	parent := ""
	register := func(id string) bool {
		if id == "[*]" {
			return true
		}
		if strings.HasPrefix(id, "__start__") || strings.HasPrefix(id, "__end__") {
			return false
		}
		if p, ok := parents[id]; ok {
			return p == parent
		}
		parents[id] = parent
		labels[id] = id
		return true
	}
	for i := 1; i < len(lines); i++ {
		line := lines[i]
		if strings.Contains(line, ":::") || strings.Contains(line, "%%") {
			return in, errMermaidSyntax
		}
		if line == "}" && parent != "" {
			parent = parents[parent]
			continue
		}
		if mermaidDirection.MatchString(line) && parent == "" {
			continue
		}
		if m := mermaidStateNote.FindStringSubmatch(line); m != nil {
			body := m[1]
			if body == "" {
				start := i + 1
				for i++; i < len(lines) && lines[i] != "end note"; i++ {
				}
				if i == len(lines) || i == start {
					return in, errMermaidSyntax
				}
				body = strings.Join(lines[start:i], " ")
			}
			in.require(body)
			continue
		}
		if m := mermaidStateEdge.FindStringSubmatch(line); m != nil {
			if !register(m[1]) || !register(m[2]) {
				return in, errMermaidSyntax
			}
			in.edges++
			in.require(m[3])
			continue
		}
		if m := mermaidStateDecl.FindStringSubmatch(line); m != nil {
			id := m[2]
			if !register(id) || composites[id] || labels[id] != id || strings.Contains(m[1], " as ") || strings.Contains(m[1], "-->") {
				return in, errMermaidSyntax
			}
			if m[1] != "" {
				labels[id] = m[1]
			}
			if m[4] != "" {
				labels[id] = ""
			}
			if m[3] != "" {
				composites[id] = true
				parent = id
			}
			continue
		}
		m := mermaidStateName.FindStringSubmatch(line)
		if m == nil || !register(m[1]) {
			return in, errMermaidSyntax
		}
		if m[2] != "" {
			if labels[m[1]] != m[1] || composites[m[1]] {
				return in, errMermaidSyntax
			}
			labels[m[1]] = m[2]
		}
	}
	if parent != "" || len(labels) == 0 {
		return in, errMermaidSyntax
	}
	for _, label := range labels {
		in.require(label)
	}
	in.source = strings.Join(lines, "\n")
	return in, nil
}
