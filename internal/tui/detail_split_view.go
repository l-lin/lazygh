package tui

import "github.com/jesseduffield/gocui"

const (
	enableDiffSplitViewActionTitle  = "Enable split diff view"
	disableDiffSplitViewActionTitle = "Disable split diff view"
	diffSplitViewHelpLabel          = "Toggle split diff view"
	diffSplitViewEnabledMessage     = "Split diff view enabled"
	diffSplitViewDisabledMessage    = "Split diff view disabled"
)

func diffSplitViewActionTitle(enabled bool) string {
	if enabled {
		return disableDiffSplitViewActionTitle
	}
	return enableDiffSplitViewActionTitle
}

func diffSplitViewFeedbackMessage(enabled bool) string {
	if enabled {
		return diffSplitViewEnabledMessage
	}
	return diffSplitViewDisabledMessage
}

func (program *Program) toggleDetailDiffSplitView(gui *gocui.Gui, _ *gocui.View) error {
	return program.dispatch(gui, MsgToggleDetailDiffSplitViewRequested{})
}

func (program *Program) currentDetailDiffSplitViewAction() (actionsPopupAction, bool) {
	if program == nil || program.model == nil || program.model.Focus() != FocusDetailView {
		return actionsPopupAction{}, false
	}
	return actionsPopupAction{
		id:        "toggle-diff-split-view",
		title:     diffSplitViewActionTitle(program.detailDiffSplitViewEnabled()),
		icon:      actionsPopupSplitDiffViewIcon,
		keywords:  []string{"split", "side by side", "unified", "diff view"},
		requested: MsgToggleDetailDiffSplitViewRequested{},
	}, true
}
