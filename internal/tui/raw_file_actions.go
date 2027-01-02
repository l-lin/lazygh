package tui

import (
	"strings"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

const viewRawFileActionTitle = "View raw file"
const closeRawFileTabActionTitle = "Close raw file tab"

type rawFileActionTarget struct {
	summary  githubdomain.PullRequest
	filePath string
}

// currentRawFileActionTarget resolves the file the "view raw file" action
// targets. Review modes target the selected file-tree row (file rows only).
// Browser mode targets the file under the cursor on the Changes tab.
func (program *Program) currentRawFileActionTarget() (rawFileActionTarget, bool) {
	if program == nil || program.model == nil {
		return rawFileActionTarget{}, false
	}

	if program.reviewModeActive() {
		return program.reviewModeRawFileActionTarget()
	}
	return program.browserRawFileActionTarget()
}

func (program *Program) reviewModeRawFileActionTarget() (rawFileActionTarget, bool) {
	state := program.navigationState.reviewSession
	if !state.active {
		return rawFileActionTarget{}, false
	}
	diffData, ok := program.reviewSessionDiffData()
	if !ok {
		return rawFileActionTarget{}, false
	}
	row, _, files, ok := reviewSessionSelectedTreeRow(state, diffData)
	if !ok || row.Kind != reviewDiffTreeRowKindFile {
		return rawFileActionTarget{}, false
	}
	if row.FileIndex < 0 || row.FileIndex >= len(files) {
		return rawFileActionTarget{}, false
	}
	filePath := strings.TrimSpace(files[row.FileIndex].Path)
	if filePath == "" {
		return rawFileActionTarget{}, false
	}
	return rawFileActionTarget{summary: state.summary, filePath: filePath}, true
}

func (program *Program) browserRawFileActionTarget() (rawFileActionTarget, bool) {
	if !program.shouldShowPullRequestDetailTabs() || !program.detailState.activeTab.isFixed(ChangesDetailTab) {
		return rawFileActionTarget{}, false
	}
	summary, ok := program.selectedPullRequestSummaryForDetail()
	if !ok {
		return rawFileActionTarget{}, false
	}
	model, ok := program.currentBrowserChangesReadModel(summary, program.currentDetailDocument(nil))
	if !ok {
		return rawFileActionTarget{}, false
	}
	filePath, ok := model.filePathAtCursor()
	if !ok {
		return rawFileActionTarget{}, false
	}
	return rawFileActionTarget{summary: summary, filePath: filePath}, true
}

func (program *Program) currentViewRawFileAction() (actionsPopupAction, bool) {
	if _, ok := program.currentRawFileActionTarget(); !ok {
		return actionsPopupAction{}, false
	}
	return actionsPopupAction{
		id:        "view-raw-file",
		title:     viewRawFileActionTitle,
		icon:      actionsPopupViewRawFileIcon,
		requested: MsgViewRawFileRequested{},
	}, true
}

// activeRawFileTab returns the raw tab that owns the detail pane. A raw tab
// owns the pane only when it belongs to the pull request on screen and the
// review description does not replace the tab area. Callers use this selector
// so a hidden raw tab never owns an action or a read model.
//
// It must not call currentDetailPullRequestKey: actionContext uses this
// selector, and currentDetailPullRequestKey reaches actionContext in browser
// mode. That chain would recurse forever.
func (program *Program) activeRawFileTab() (rawFileTab, bool) {
	if program == nil || program.model == nil || !program.detailState.activeTab.isRawFile() ||
		program.reviewSessionShowsDescription() {
		return rawFileTab{}, false
	}
	return program.rawFileTabFor(program.currentRawFileTabsPullRequestKey(), program.detailState.activeTab.rawFilePath)
}

// currentRawFileTabsPullRequestKey returns the pull request key that owns the
// raw tab list shown in the tab bar, without building an action context.
func (program *Program) currentRawFileTabsPullRequestKey() string {
	if program.reviewModeActive() {
		key, _ := program.reviewPullRequestDetailKey()
		return key
	}
	summary, ok := program.currentPullRequestSummaryForVisibleTabs()
	if !ok {
		return ""
	}
	return pullRequestDetailKey(summary.Repository, summary.Number)
}

func (program *Program) currentCloseRawFileTabAction() (actionsPopupAction, bool) {
	if _, ok := program.activeRawFileTab(); !ok {
		return actionsPopupAction{}, false
	}
	return actionsPopupAction{
		id:        "close-raw-file-tab",
		title:     closeRawFileTabActionTitle,
		icon:      actionsPopupCloseRawFileTabIcon,
		requested: MsgCloseRawFileTabRequested{},
	}, true
}

func (program *Program) applyViewRawFileRequested(_ MsgViewRawFileRequested) []Cmd {
	if program == nil {
		return nil
	}

	program.clearDetailPendingPrefix()
	target, ok := program.currentRawFileActionTarget()
	if !ok {
		return nil
	}
	program.closeActionsPopupForAcceptedRequest()

	pullRequestKey := pullRequestDetailKey(target.summary.Repository, target.summary.Number)
	// Both target resolutions return a trimmed, non-empty file path.
	filePath := target.filePath
	repository := strings.TrimSpace(pullRequestRepositoryName(target.summary.Repository))
	// Validate the full load target before opening the tab. A tab that cannot
	// load would stay in the loading state forever with no load command.
	if pullRequestKey == "" || repository == "" || repository == "-" || target.summary.Number <= 0 {
		return nil
	}

	// withRawFileTabOpened is idempotent: an open tab is refocused, not duplicated.
	_, alreadyOpen := program.rawFileTabFor(pullRequestKey, filePath)
	program.updateDetailState(func(state detailStateModel) detailStateModel {
		return state.withRawFileTabOpened(pullRequestKey, filePath)
	})
	if alreadyOpen {
		return nil
	}

	// The opened tab carries the load ID. The completion echoes it, so a
	// stale request cannot settle a reopened tab.
	tab, ok := program.rawFileTabFor(pullRequestKey, filePath)
	if !ok || tab.loadID == 0 {
		return nil
	}
	return []Cmd{loadRawFileCmd{PullRequestKey: pullRequestKey, Repository: repository, Number: target.summary.Number, FilePath: filePath, LoadID: tab.loadID}}
}

func (program *Program) applyCloseRawFileTabRequested(_ MsgCloseRawFileTabRequested) []Cmd {
	if program == nil {
		return nil
	}
	tab, ok := program.activeRawFileTab()
	if !ok {
		return nil
	}

	program.clearDetailPendingPrefix()
	program.closeActionsPopupForAcceptedRequest()

	pullRequestKey := program.detailState.rawFileTabs.pullRequestKey
	filePath := tab.filePath
	program.updateDetailState(func(state detailStateModel) detailStateModel {
		return state.withRawFileTabClosed(pullRequestKey, filePath)
	})
	// Focus lands on the first tab of the current mode: Changes in review,
	// Description in browser.
	program.setDetailActiveTab(program.firstVisibleDetailTab())
	program.invalidatePullRequestDetailDocumentCache()
	return nil
}

func (program *Program) firstVisibleDetailTab() detailTabID {
	visibleTabs := program.visibleDetailTabIDs()
	if len(visibleTabs) == 0 {
		return fixedDetailTab(DescriptionDetailTab)
	}
	return visibleTabs[0]
}

// clearRawFileTabsState drops every raw tab of the session. Raw tabs survive
// detail close and browser re-entry; only review exit clears them.
func (program *Program) clearRawFileTabsState() {
	if program == nil {
		return
	}
	program.updateDetailState(func(state detailStateModel) detailStateModel {
		return state.withRawFileTabsCleared()
	})
	program.invalidatePullRequestDetailDocumentCache()
}

// currentDetailPullRequestKey returns the key of the pull request the detail
// pane shows, in browser and review modes alike.
func (program *Program) currentDetailPullRequestKey() string {
	if program == nil || program.model == nil {
		return ""
	}
	if program.reviewModeActive() {
		key, _ := program.reviewPullRequestDetailKey()
		return key
	}
	if summary, ok := program.selectedPullRequestSummaryForDetail(); ok {
		return pullRequestDetailKey(summary.Repository, summary.Number)
	}
	return ""
}

func (program *Program) rawFileTabFor(pullRequestKey, filePath string) (rawFileTab, bool) {
	if program == nil || program.detailState.rawFileTabs.pullRequestKey != pullRequestKey {
		return rawFileTab{}, false
	}
	return program.detailState.rawFileTabs.tabFor(filePath)
}
