package tui

import (
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/l-lin/lazygh/internal/theme"

	tree_sitter_kotlin "github.com/tree-sitter-grammars/tree-sitter-kotlin/bindings/go"
	tree_sitter_lua "github.com/tree-sitter-grammars/tree-sitter-lua/bindings/go"
	tree_sitter_make "github.com/tree-sitter-grammars/tree-sitter-make/bindings/go"
	tree_sitter_toml "github.com/tree-sitter-grammars/tree-sitter-toml/bindings/go"
	tree_sitter_xml "github.com/tree-sitter-grammars/tree-sitter-xml/bindings/go"
	tree_sitter_yaml "github.com/tree-sitter-grammars/tree-sitter-yaml/bindings/go"
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_bash "github.com/tree-sitter/tree-sitter-bash/bindings/go"
	tree_sitter_go "github.com/tree-sitter/tree-sitter-go/bindings/go"
	tree_sitter_html "github.com/tree-sitter/tree-sitter-html/bindings/go"
	tree_sitter_java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	tree_sitter_javascript "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	tree_sitter_json "github.com/tree-sitter/tree-sitter-json/bindings/go"
	tree_sitter_python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	tree_sitter_ruby "github.com/tree-sitter/tree-sitter-ruby/bindings/go"
	tree_sitter_typescript "github.com/tree-sitter/tree-sitter-typescript/bindings/go"
)

type styledRuneRange struct {
	start  int
	end    int
	prefix string
}

type treeSitterCaptureStyle struct {
	prefix   string
	priority int
}

type capturedStyleRange struct {
	styledRuneRange
	priority int
}

type treeSitterLanguageRuntime struct {
	language             *tree_sitter.Language
	highlightQuerySource string
	queryOnce            sync.Once
	query                *tree_sitter.Query
	queryErr             *tree_sitter.QueryError
	parserPool           sync.Pool
	cursorPool           sync.Pool
	syntaxRangeCache     *syntaxRangeCache
}

const defaultSyntaxRangeCacheCapacity = 1024

func newTreeSitterLanguageRuntime(language *tree_sitter.Language, highlightQuerySource string) *treeSitterLanguageRuntime {
	runtime := &treeSitterLanguageRuntime{
		language:             language,
		highlightQuerySource: highlightQuerySource,
		syntaxRangeCache:     newSyntaxRangeCache(defaultSyntaxRangeCacheCapacity),
	}
	runtime.parserPool.New = func() any {
		return runtime.newParser()
	}
	runtime.cursorPool.New = func() any {
		return tree_sitter.NewQueryCursor()
	}
	return runtime
}

var (
	treeSitterBashRuntime       = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_bash.Language()), treeSitterBashHighlightsQuery)
	treeSitterGoRuntime         = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_go.Language()), treeSitterGoHighlightsQuery)
	treeSitterHTMLRuntime       = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_html.Language()), treeSitterHTMLHighlightsQuery)
	treeSitterJavaRuntime       = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_java.Language()), treeSitterJavaHighlightsQuery)
	treeSitterJavaScriptRuntime = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_javascript.Language()), treeSitterJavaScriptHighlightsQuery)
	treeSitterJSONRuntime       = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_json.Language()), treeSitterJSONHighlightsQuery)
	treeSitterKotlinRuntime     = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_kotlin.Language()), treeSitterKotlinHighlightsQuery)
	treeSitterLuaRuntime        = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_lua.Language()), treeSitterLuaHighlightsQuery)
	treeSitterMakeRuntime       = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_make.Language()), treeSitterMakeHighlightsQuery)
	treeSitterPythonRuntime     = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_python.Language()), treeSitterPythonHighlightsQuery)
	treeSitterRubyRuntime       = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_ruby.Language()), treeSitterRubyHighlightsQuery)
	treeSitterTOMLRuntime       = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_toml.Language()), treeSitterTOMLHighlightsQuery)
	treeSitterTSXRuntime        = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_typescript.LanguageTSX()), treeSitterTypeScriptHighlightsQuery)
	treeSitterTypeScriptRuntime = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_typescript.LanguageTypescript()), treeSitterTypeScriptHighlightsQuery)
	treeSitterXMLRuntime        = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_xml.LanguageXML()), treeSitterXMLHighlightsQuery)
	treeSitterYAMLRuntime       = newTreeSitterLanguageRuntime(tree_sitter.NewLanguage(tree_sitter_yaml.Language()), treeSitterYAMLHighlightsQuery)
)

func renderSyntaxHighlightedCode(path string, text string, basePrefix string, leadingRanges []styledRuneRange) string {
	syntaxRanges := treeSitterSyntaxRanges(path, text)
	if basePrefix == "" && len(leadingRanges) == 0 && len(syntaxRanges) == 0 {
		return text
	}

	combinedRanges := make([]styledRuneRange, 0, len(leadingRanges)+len(syntaxRanges))
	combinedRanges = append(combinedRanges, syntaxRanges...)
	// Diff backgrounds must override syntax backgrounds, but not intraline backgrounds.
	for _, backgroundHex := range []string{theme.DiffAdditionBackgroundHex, theme.DiffDeletionBackgroundHex} {
		if len(syntaxRanges) > 0 && stylePrefixHasBackgroundHex(basePrefix, backgroundHex) {
			combinedRanges = append(combinedRanges, styledRuneRange{start: 0, end: utf8.RuneCountInString(text), prefix: backgroundColorEscape(backgroundHex)})
		}
	}
	combinedRanges = append(combinedRanges, leadingRanges...)
	return renderTextWithStyleRanges(text, basePrefix, combinedRanges)
}

func renderTextWithStyleRanges(text string, basePrefix string, ranges []styledRuneRange) string {
	if text == "" {
		return ""
	}
	if basePrefix == "" && len(ranges) == 0 {
		return text
	}

	type boundary struct{ offset, index int }
	boundaries := make([]boundary, 0, 2*len(ranges))
	for index, style := range ranges {
		start := max(0, style.start)
		if start >= style.end || strings.TrimSpace(style.prefix) == "" {
			continue
		}
		boundaries = append(boundaries, boundary{start, index}, boundary{style.end, index})
	}
	slices.SortFunc(boundaries, func(a, b boundary) int { return a.offset - b.offset })

	if !utf8.ValidString(text) {
		text = string([]rune(text))
	}
	if len(boundaries) == 0 {
		return applyPrefix(text, basePrefix)
	}

	var output strings.Builder
	output.Grow(len(text) + len(basePrefix) + len(ansiReset))
	var active []int
	current := ""
	start, offset := 0, -1
	for i := range text {
		offset++
		if offset != 0 && (len(boundaries) == 0 || boundaries[0].offset != offset) {
			continue
		}
		// Input order determines which background wins when styles overlap.
		for len(boundaries) > 0 && boundaries[0].offset == offset {
			index := boundaries[0].index
			boundaries = boundaries[1:]
			pos, found := slices.BinarySearch(active, index)
			if found {
				active = slices.Delete(active, pos, pos+1)
			} else {
				active = slices.Insert(active, pos, index)
			}
		}
		prefix := basePrefix
		for _, index := range active {
			prefix += ranges[index].prefix
		}
		if prefix != current {
			output.WriteString(text[start:i])
			start = i
			if current != "" {
				output.WriteString(ansiReset)
			}
			output.WriteString(prefix)
			current = prefix
		}
		if len(boundaries) == 0 {
			break
		}
	}
	output.WriteString(text[start:])
	if current != "" {
		output.WriteString(ansiReset)
	}
	return output.String()
}

func treeSitterSyntaxRanges(path string, text string) []styledRuneRange {
	runtime, ok := treeSitterRuntimeForPath(path)
	if !ok {
		return nil
	}
	return runtime.syntaxRanges(text)
}

func treeSitterRuntimeForPath(path string) (*treeSitterLanguageRuntime, bool) {
	normalizedPath := strings.ToLower(strings.TrimSpace(path))
	if normalizedPath == "" {
		return nil, false
	}

	switch strings.ToLower(filepath.Ext(normalizedPath)) {
	case ".go":
		return treeSitterGoRuntime, true
	case ".html", ".htm":
		return treeSitterHTMLRuntime, true
	case ".java":
		return treeSitterJavaRuntime, true
	case ".js", ".cjs", ".mjs":
		return treeSitterJavaScriptRuntime, true
	case ".json":
		return treeSitterJSONRuntime, true
	case ".kt", ".kts":
		return treeSitterKotlinRuntime, true
	case ".lua":
		return treeSitterLuaRuntime, true
	case ".mk":
		return treeSitterMakeRuntime, true
	case ".py":
		return treeSitterPythonRuntime, true
	case ".rb":
		return treeSitterRubyRuntime, true
	case ".toml":
		return treeSitterTOMLRuntime, true
	case ".ts", ".cts", ".mts":
		return treeSitterTypeScriptRuntime, true
	case ".tsx":
		return treeSitterTSXRuntime, true
	case ".xml":
		return treeSitterXMLRuntime, true
	case ".yaml", ".yml":
		return treeSitterYAMLRuntime, true
	case ".bash", ".sh", ".zsh":
		return treeSitterBashRuntime, true
	}

	switch filepath.Base(normalizedPath) {
	case ".bash_profile", ".bashrc", ".profile", ".zshrc":
		return treeSitterBashRuntime, true
	case "makefile", "gnumakefile":
		return treeSitterMakeRuntime, true
	case "gemfile", "rakefile":
		return treeSitterRubyRuntime, true
	}

	return nil, false
}

func (runtime *treeSitterLanguageRuntime) highlightQuery() (*tree_sitter.Query, bool) {
	runtime.queryOnce.Do(func() {
		runtime.query, runtime.queryErr = tree_sitter.NewQuery(runtime.language, runtime.highlightQuerySource)
	})
	return runtime.query, runtime.queryErr == nil && runtime.query != nil
}

func (runtime *treeSitterLanguageRuntime) newParser() *tree_sitter.Parser {
	parser := tree_sitter.NewParser()
	if parser == nil {
		return nil
	}
	if err := parser.SetLanguage(runtime.language); err != nil {
		parser.Close()
		return nil
	}
	return parser
}

func (runtime *treeSitterLanguageRuntime) borrowParser() *tree_sitter.Parser {
	parser, _ := runtime.parserPool.Get().(*tree_sitter.Parser)
	if parser != nil {
		return parser
	}
	return runtime.newParser()
}

func (runtime *treeSitterLanguageRuntime) releaseParser(parser *tree_sitter.Parser) {
	if parser == nil {
		return
	}
	parser.Reset()
	runtime.parserPool.Put(parser)
}

func (runtime *treeSitterLanguageRuntime) borrowQueryCursor() *tree_sitter.QueryCursor {
	cursor, _ := runtime.cursorPool.Get().(*tree_sitter.QueryCursor)
	if cursor != nil {
		return cursor
	}
	return tree_sitter.NewQueryCursor()
}

func (runtime *treeSitterLanguageRuntime) releaseQueryCursor(cursor *tree_sitter.QueryCursor) {
	if cursor == nil {
		return
	}
	runtime.cursorPool.Put(cursor)
}

func (runtime *treeSitterLanguageRuntime) syntaxRanges(text string) []styledRuneRange {
	trimmedText := strings.TrimSpace(text)
	if trimmedText == "" {
		return nil
	}
	cacheKey := treeSitterSyntaxThemeKey() + "\x00" + text
	if cachedRanges, ok := runtime.syntaxRangeCache.Get(cacheKey); ok {
		return cachedRanges
	}

	query, ok := runtime.highlightQuery()
	if !ok {
		return nil
	}

	source := []byte(text)
	parser := runtime.borrowParser()
	if parser == nil {
		return nil
	}
	defer runtime.releaseParser(parser)

	tree := parser.Parse(source, nil)
	if tree == nil {
		return nil
	}
	defer tree.Close()

	cursor := runtime.borrowQueryCursor()
	if cursor == nil {
		return nil
	}
	defer runtime.releaseQueryCursor(cursor)

	captureNames := query.CaptureNames()
	captures := cursor.Captures(query, tree.RootNode(), source)

	rangesBySpan := make(map[[2]int]capturedStyleRange)
	for match, captureIndex := captures.Next(); match != nil; match, captureIndex = captures.Next() {
		if int(captureIndex) >= len(match.Captures) {
			continue
		}

		capture := match.Captures[captureIndex]
		if int(capture.Index) >= len(captureNames) {
			continue
		}

		captureStyle, ok := treeSitterCaptureStyleForName(captureNames[capture.Index])
		if !ok {
			continue
		}

		start, end, ok := runeRangeForByteRange(text, int(capture.Node.StartByte()), int(capture.Node.EndByte()))
		if !ok || start >= end {
			continue
		}

		span := [2]int{start, end}
		existingRange, exists := rangesBySpan[span]
		if exists && existingRange.priority >= captureStyle.priority {
			continue
		}

		rangesBySpan[span] = capturedStyleRange{
			styledRuneRange: styledRuneRange{start: start, end: end, prefix: captureStyle.prefix},
			priority:        captureStyle.priority,
		}
	}

	if len(rangesBySpan) == 0 {
		runtime.syntaxRangeCache.Put(cacheKey, nil)
		return nil
	}

	ranges := make([]capturedStyleRange, 0, len(rangesBySpan))
	for _, styleRange := range rangesBySpan {
		ranges = append(ranges, styleRange)
	}
	sort.SliceStable(ranges, func(left int, right int) bool {
		if ranges[left].start != ranges[right].start {
			return ranges[left].start < ranges[right].start
		}
		leftWidth := ranges[left].end - ranges[left].start
		rightWidth := ranges[right].end - ranges[right].start
		if leftWidth != rightWidth {
			return leftWidth > rightWidth
		}
		return ranges[left].priority < ranges[right].priority
	})

	result := make([]styledRuneRange, 0, len(ranges))
	for _, styleRange := range ranges {
		result = append(result, styleRange.styledRuneRange)
	}
	runtime.syntaxRangeCache.Put(cacheKey, result)
	return result
}

func treeSitterSyntaxThemeKey() string {
	return strings.Join([]string{
		theme.SyntaxKeywordHex, strings.Join(theme.SyntaxKeywordStyle, ","),
		theme.SyntaxFunctionHex, strings.Join(theme.SyntaxFunctionStyle, ","),
		theme.SyntaxDecoratorHex,
		theme.SyntaxFunctionDefinitionHex, theme.SyntaxFunctionDefinitionBackgroundHex,
		theme.SyntaxTypeHex, strings.Join(theme.SyntaxTypeStyle, ","),
		theme.SyntaxPropertyHex, strings.Join(theme.SyntaxPropertyStyle, ","),
		theme.SyntaxStringHex, strings.Join(theme.SyntaxStringStyle, ","),
		theme.SyntaxNumberHex, strings.Join(theme.SyntaxNumberStyle, ","), theme.SyntaxNumberBackgroundHex,
		theme.SyntaxCommentHex, strings.Join(theme.SyntaxCommentStyle, ","),
		theme.MarkdownHeadingHex,
	}, "\x00")
}

func runeRangeForByteRange(text string, startByte int, endByte int) (int, int, bool) {
	if startByte < 0 || endByte < startByte || endByte > len(text) {
		return 0, 0, false
	}
	if !utf8.ValidString(text[:startByte]) || !utf8.ValidString(text[:endByte]) {
		return 0, 0, false
	}
	return utf8.RuneCountInString(text[:startByte]), utf8.RuneCountInString(text[:endByte]), true
}

func treeSitterCaptureStyleForName(name string) (treeSitterCaptureStyle, bool) {
	trimmedName := strings.TrimSpace(name)
	switch trimmedName {
	case "decorator", "decorator.marker":
		if theme.SyntaxDecoratorHex != "" {
			return newTreeSitterCaptureStyle(theme.SyntaxDecoratorHex, nil, 95), true
		}
		if trimmedName == "decorator.marker" {
			return newTreeSitterCaptureStyle(theme.SyntaxKeywordHex, theme.SyntaxKeywordStyle, 95), true
		}
		return newTreeSitterCaptureStyle(theme.SyntaxTypeHex, theme.SyntaxTypeStyle, 95), true
	case "function.definition":
		hexColor := theme.SyntaxFunctionDefinitionHex
		if hexColor == "" {
			hexColor = theme.SyntaxFunctionHex
		}
		style := newTreeSitterCaptureStyle(hexColor, theme.SyntaxFunctionStyle, 100)
		style.prefix += backgroundColorEscape(theme.SyntaxFunctionDefinitionBackgroundHex)
		return style, true
	case "number":
		style := newTreeSitterCaptureStyle(theme.SyntaxNumberHex, theme.SyntaxNumberStyle, 70)
		style.prefix += backgroundColorEscape(theme.SyntaxNumberBackgroundHex)
		return style, true
	case "string.special.key":
		return newTreeSitterCaptureStyle(theme.SyntaxPropertyHex, theme.SyntaxPropertyStyle, 95), true
	case "markup.heading", "text.title":
		return newTreeSitterCaptureStyle(theme.MarkdownHeadingHex, nil, 80), true
	case "markup.link", "markup.raw", "text.literal", "text.reference", "text.uri":
		return newTreeSitterCaptureStyle(theme.SyntaxStringHex, theme.SyntaxStringStyle, 60), true
	}

	primaryName := trimmedName
	if before, _, ok := strings.Cut(trimmedName, "."); ok {
		primaryName = before
	}

	switch primaryName {
	case "attribute", "label", "tag", "type":
		return newTreeSitterCaptureStyle(theme.SyntaxTypeHex, theme.SyntaxTypeStyle, 80), true
	case "boolean", "constant", "number":
		return newTreeSitterCaptureStyle(theme.SyntaxNumberHex, theme.SyntaxNumberStyle, 70), true
	case "comment":
		return newTreeSitterCaptureStyle(theme.SyntaxCommentHex, theme.SyntaxCommentStyle, 20), true
	case "conditional", "exception", "include", "keyword", "operator", "preproc", "repeat":
		return newTreeSitterCaptureStyle(theme.SyntaxKeywordHex, theme.SyntaxKeywordStyle, 85), true
	case "constructor", "function", "method":
		return newTreeSitterCaptureStyle(theme.SyntaxFunctionHex, theme.SyntaxFunctionStyle, 90), true
	case "escape", "string":
		return newTreeSitterCaptureStyle(theme.SyntaxStringHex, theme.SyntaxStringStyle, 75), true
	case "field", "parameter", "property":
		return newTreeSitterCaptureStyle(theme.SyntaxPropertyHex, theme.SyntaxPropertyStyle, 80), true
	}

	return treeSitterCaptureStyle{}, false
}

func newTreeSitterCaptureStyle(hexColor string, styles []string, priority int) treeSitterCaptureStyle {
	return treeSitterCaptureStyle{prefix: syntaxColorAndStylePrefix(hexColor, styles), priority: priority}
}
