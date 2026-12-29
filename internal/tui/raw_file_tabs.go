package tui

import (
	"path"
	"strings"
)

type rawFileTabStatus int

const (
	rawFileTabLoading rawFileTabStatus = iota
	rawFileTabReady
	rawFileTabFailed
)

type rawFileTab struct {
	pullRequestKey string
	filePath       string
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
// already open. It is a no-op for other pull request keys.
func (state rawFileTabsState) withOpened(key, filePath string) rawFileTabsState {
	trimmedPath := strings.TrimSpace(filePath)
	if trimmedPath == "" {
		return state
	}
	if state.pullRequestKey != key {
		return rawFileTabsState{pullRequestKey: key, tabs: []rawFileTab{{pullRequestKey: key, filePath: trimmedPath, status: rawFileTabLoading}}}
	}
	for _, tab := range state.tabs {
		if tab.filePath == trimmedPath {
			return state
		}
	}
	state.tabs = append(state.tabs, rawFileTab{pullRequestKey: key, filePath: trimmedPath, status: rawFileTabLoading})
	return state
}

func (state rawFileTabsState) withStatus(key, filePath string, status rawFileTabStatus, content, errorMessage string) rawFileTabsState {
	if state.pullRequestKey != key {
		return state
	}
	for index := range state.tabs {
		if state.tabs[index].filePath == filePath {
			state.tabs[index].status = status
			state.tabs[index].content = content
			state.tabs[index].errorMessage = errorMessage
			break
		}
	}
	return state
}

func (state rawFileTabsState) closed(filePath string) rawFileTabsState {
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
	// TrimSpace keeps the label a plain basename while iconRawFileTab is empty.
	return strings.TrimSpace(iconRawFileTab + " " + path.Base(filePath))
}

// rawFileBinaryPlaceholderMessage replaces decoded content that contains a
// NUL byte, so binary payloads never reach the document renderer.
const rawFileBinaryPlaceholderMessage = "Binary file content is not displayed."

func (state detailStateModel) withRawFileTabStatus(key, filePath string, status rawFileTabStatus, content, errorMessage string) detailStateModel {
	state.rawFileTabs = state.rawFileTabs.withStatus(key, filePath, status, content, errorMessage)
	return state
}

func (state detailStateModel) withRawFileTabOpened(key, filePath string) detailStateModel {
	state.rawFileTabs = state.rawFileTabs.withOpened(key, filePath)
	state.activeTab = rawFileDetailTab(strings.TrimSpace(filePath))
	return state
}

// withRawFileTabClosed removes the tab. When the closed tab was active,
// focus falls back to the first fixed tab.
func (state detailStateModel) withRawFileTabClosed(key, filePath string) detailStateModel {
	state.rawFileTabs = state.rawFileTabs.closed(filePath)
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
