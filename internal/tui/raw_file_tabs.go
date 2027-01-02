package tui

import (
	"path"
	"slices"
	"strings"
)

type rawFileTabStatus int

const (
	rawFileTabLoading rawFileTabStatus = iota
	rawFileTabReady
	rawFileTabFailed
)

// rawFileLoadID identifies one raw file load request. A tab takes the next
// ID when it is created, and a completion carries the ID of the request that
// produced it. A PR key and a path identify a tab, not a request: after a
// close and reopen, a late completion of the old request must not replace
// the content of the new one.
type rawFileLoadID uint64

type rawFileTab struct {
	pullRequestKey string
	filePath       string
	loadID         rawFileLoadID
	status         rawFileTabStatus
	content        string // valid when status == rawFileTabReady
	errorMessage   string // valid when status == rawFileTabFailed
}

// rawFileTabsState holds raw file tabs for one pull request key. Opening a tab
// for another key replaces the whole list, matching PR-scoped visibility.
type rawFileTabsState struct {
	pullRequestKey string
	tabs           []rawFileTab
}

func (state rawFileTabsState) visibleForPullRequestKey(key string) bool {
	return state.pullRequestKey == key && len(state.tabs) > 0
}

// withOpened adds a loading tab, or keeps the existing tab when the file is
// already open. The caller allocates the load ID, so a refocus never consumes
// one. Opening a file for another key replaces the whole list. A value copy
// shares the backing array, so a same-key append clones first.
func (state rawFileTabsState) withOpened(key, filePath string, id rawFileLoadID) rawFileTabsState {
	trimmedPath := strings.TrimSpace(filePath)
	if trimmedPath == "" {
		return state
	}
	if state.pullRequestKey != key {
		return rawFileTabsState{pullRequestKey: key, tabs: []rawFileTab{{pullRequestKey: key, filePath: trimmedPath, loadID: id, status: rawFileTabLoading}}}
	}
	for _, tab := range state.tabs {
		if tab.filePath == trimmedPath {
			return state
		}
	}
	state.tabs = append(slices.Clone(state.tabs), rawFileTab{pullRequestKey: key, filePath: trimmedPath, loadID: id, status: rawFileTabLoading})
	return state
}

// withLoaded settles the loading tab that carries the message load ID. It
// returns false for a stale completion: another key, a zero ID, a different
// file, a different request, or a tab that already left the loading state.
func (state rawFileTabsState) withLoaded(message MsgRawFileLoaded) (rawFileTabsState, bool) {
	if message.PullRequestKey != state.pullRequestKey || message.LoadID == 0 {
		return state, false
	}
	for index, tab := range state.tabs {
		if tab.filePath != message.FilePath || tab.loadID != message.LoadID || tab.status != rawFileTabLoading {
			continue
		}
		tab.status, tab.content, tab.errorMessage = rawFileTabReady, message.Content, ""
		if message.Err != nil {
			tab.status, tab.content, tab.errorMessage = rawFileTabFailed, "", message.Err.Error()
		} else if strings.ContainsRune(tab.content, 0) {
			tab.content = rawFileBinaryPlaceholderMessage
		}
		state.tabs = slices.Clone(state.tabs)
		state.tabs[index] = tab
		return state, true
	}
	return state, false
}

func (state rawFileTabsState) closed(key, filePath string) rawFileTabsState {
	if state.pullRequestKey != key {
		return state
	}
	kept := make([]rawFileTab, 0, len(state.tabs))
	for _, tab := range state.tabs {
		if tab.filePath != filePath {
			kept = append(kept, tab)
		}
	}
	state.tabs = kept
	return state
}

func (state rawFileTabsState) cleared() rawFileTabsState {
	return rawFileTabsState{}
}

func (state rawFileTabsState) tabFor(filePath string) (rawFileTab, bool) {
	for _, tab := range state.tabs {
		if tab.filePath == filePath {
			return tab, true
		}
	}
	return rawFileTab{}, false
}

func rawFileTabLabel(filePath string) string {
	// TrimSpace drops the padding left when the icon prefix is empty.
	return strings.TrimSpace(iconRawFileTab + " " + path.Base(filePath))
}

// rawFileBinaryPlaceholderMessage replaces decoded content that contains a
// NUL byte, so binary payloads never reach the document renderer.
const rawFileBinaryPlaceholderMessage = "Binary file content is not displayed."

// withRawFileTabOpened opens or refocuses a raw file tab. A new tab consumes
// the next load ID. Refocusing keeps the ID of the running or settled load.
// The counter never resets: close, PR replacement, and review exit keep it.
func (state detailStateModel) withRawFileTabOpened(key, filePath string) detailStateModel {
	trimmedPath := strings.TrimSpace(filePath)
	if trimmedPath == "" {
		return state
	}
	_, alreadyOpen := state.rawFileTabs.tabFor(trimmedPath)
	if state.rawFileTabs.pullRequestKey == key && alreadyOpen {
		state.activeTab = rawFileDetailTab(trimmedPath)
		return state
	}
	state.lastRawFileLoadID++
	state.rawFileTabs = state.rawFileTabs.withOpened(key, trimmedPath, state.lastRawFileLoadID)
	state.activeTab = rawFileDetailTab(trimmedPath)
	return state
}

// withRawFileTabClosed removes the tab. When the closed tab was active,
// focus falls back to the first fixed tab.
func (state detailStateModel) withRawFileTabClosed(key, filePath string) detailStateModel {
	state.rawFileTabs = state.rawFileTabs.closed(key, filePath)
	if state.activeTab.isRawFile() && state.activeTab.rawFilePath == filePath {
		state.activeTab = fixedDetailTab(DescriptionDetailTab)
	}
	return state
}

func (state detailStateModel) withRawFileTabsCleared() detailStateModel {
	state.rawFileTabs = state.rawFileTabs.cleared()
	if state.activeTab.isRawFile() {
		state.activeTab = fixedDetailTab(DescriptionDetailTab)
	}
	return state
}
