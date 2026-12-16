package tui

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image/png"
	"slices"
	"strings"

	"github.com/jesseduffield/gocui"
	"github.com/l-lin/lazygh/internal/theme"
)

const mermaidCacheLimit = 32

type renderMermaidCmd struct {
	key, source string
	palette     theme.Palette
}

type msgMermaidRendered struct {
	key   string
	image loadedDetailImage
	err   error
}

func (msgMermaidRendered) isMsg() {}

type mermaidEntry struct {
	key  string
	job  *renderMermaidCmd
	err  error
	used bool
}

// Only the UI accesses the queue. Workers receive a copy of the source and colors.
func (store *memoryDetailImageStore) requestMermaid(source string) (key string, pending bool, err error) {
	if len(source) > mermaidSourceLimit {
		return "", false, errMermaidSize
	}
	p := theme.Palette{
		BackgroundHex:             theme.BackgroundHex,
		ActiveTextHex:             theme.ActiveTextHex,
		ActiveBorderHex:           theme.ActiveBorderHex,
		SelectedLineBackgroundHex: theme.SelectedLineBackgroundHex,
		SyntaxPropertyHex:         theme.SyntaxPropertyHex,
	}
	inputs := []string{p.BackgroundHex, p.ActiveTextHex, p.ActiveBorderHex, p.SelectedLineBackgroundHex, p.SyntaxPropertyHex, source}
	key = fmt.Sprintf("mermaid:%x", sha256.Sum256([]byte(strings.Join(inputs, "\x00"))))
	for i, entry := range store.mermaids {
		if entry.key == key {
			store.mermaids[i].used = true
			return key, entry.job != nil, entry.err
		}
	}
	if len(store.mermaids) >= mermaidCacheLimit {
		// Never evict an image from the same frame. That would trigger a render loop.
		i := slices.IndexFunc(store.mermaids, func(e mermaidEntry) bool { return !e.used && e.job == nil })
		if i < 0 {
			return "", false, errMermaidSize
		}
		old := store.mermaids[i].key
		store.mu.Lock()
		delete(store.imagesByID, store.imagesBySource[old].imageID)
		delete(store.imagesBySource, old)
		store.mu.Unlock()
		store.mermaids = slices.Delete(store.mermaids, i, i+1)
	}
	job := &renderMermaidCmd{key: key, source: source, palette: p}
	store.mermaids = append(store.mermaids, mermaidEntry{key: key, job: job, used: true})
	return key, true, nil
}

func (store *memoryDetailImageStore) nextMermaid() *renderMermaidCmd {
	var next *renderMermaidCmd
	for i, e := range store.mermaids {
		store.mermaids[i].used = false
		if !store.renderingMermaid && e.job != nil {
			next = e.job
			store.renderingMermaid = true
		}
	}
	return next
}

func (cmd renderMermaidCmd) execute(program *Program, gui *gocui.Gui) {
	runtime := newWorkflowShellRuntime(program, gui)
	runWorkflowCommandAsync(runtime.runAsync, func() { runtime.dispatchAsyncMessage(cmd.render()) })
}

func (cmd renderMermaidCmd) render() msgMermaidRendered {
	diagram, err := renderMermaid(cmd.source, cmd.palette)
	if err != nil {
		return msgMermaidRendered{key: cmd.key, err: err}
	}
	size, err := png.DecodeConfig(bytes.NewReader(diagram.png))
	return msgMermaidRendered{key: cmd.key, err: err, image: loadedDetailImage{pixelWidth: size.Width, pixelHeight: size.Height, pngData: diagram.png, labels: diagram.labels}}
}

func (store *memoryDetailImageStore) finishMermaid(msg msgMermaidRendered) {
	store.renderingMermaid = false
	for i, e := range store.mermaids {
		if e.key == msg.key {
			store.mermaids[i].job = nil
			store.mermaids[i].err = msg.err
			if msg.err == nil {
				store.Store(msg.key, msg.image)
			}
			return
		}
	}
}

func (program *Program) applyMermaidRendered(msg msgMermaidRendered) {
	store, ok := program.detailImageStore.(*memoryDetailImageStore)
	if !ok {
		return
	}
	before := program.currentDetailDocument(nil)
	store.finishMermaid(msg)
	program.invalidateReviewDiffRenderCache()
	program.invalidatePullRequestDetailDocumentCache()
	after := program.currentDetailDocument(nil)
	program.updateDetailState(func(state detailStateModel) detailStateModel {
		state.viewState.restoreMermaidPosition(before, after)
		return state
	})
}

func (state *detailViewState) restoreMermaidPosition(before, after detailDocument) {
	delta := len(after.lines) - len(before.lines)
	if delta == 0 {
		return
	}
	// An unchanged suffix can move by many rows when a placeholder expands.
	first := len(before.lines)
	for first > 0 && first+delta > 0 && slices.Equal(before.lines[first-1], after.lines[first+delta-1]) {
		first--
	}
	// A repeated diagram can also move text between two replacements.
	move := func(line int) int {
		if line < 0 || line >= len(before.lines) {
			return line
		}
		if line >= first {
			return line + delta
		}
		if len(before.lines[line]) == 0 {
			return line
		}
		for i := line; i <= line+delta; i++ {
			if slices.Equal(before.lines[line], after.lines[i]) {
				return i
			}
		}
		return line
	}
	state.cursor.line = move(state.cursor.line)
	state.visualAnchor.line = move(state.visualAnchor.line)
	if state.originRow >= 0 && state.originRow < len(before.rows) {
		line := before.rows[state.originRow].line
		state.originRow += after.lineStartRows[move(line)] - before.lineStartRows[line]
	}
}
