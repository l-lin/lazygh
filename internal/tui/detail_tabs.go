package tui

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/gocui"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

func (program *Program) nextDetailTab(gui *gocui.Gui, view *gocui.View) error {
	if !program.detailTabNavigationAllowed() {
		return nil
	}

	return program.dispatch(gui, MsgAdvanceDetailTab{Delta: 1})
}

func (program *Program) previousDetailTab(gui *gocui.Gui, view *gocui.View) error {
	if !program.detailTabNavigationAllowed() {
		return nil
	}

	return program.dispatch(gui, MsgAdvanceDetailTab{Delta: -1})
}

// detailTabNavigationAllowed gates the previous_tab/next_tab keys. Browser
// mode requires the detail tab bar. Review modes show the review tab bar
// except on the review description, which replaces the tab area.
func (program *Program) detailTabNavigationAllowed() bool {
	if program.overlayState.helpVisible || program.model.SearchActive() {
		return false
	}
	if program.modeDescriptor().Mode() != ScreenModeBrowser {
		return !program.reviewSessionShowsDescription()
	}
	return program.shouldShowPullRequestDetailTabs()
}

func (program *Program) shouldShowPullRequestDetailTabs() bool {
	if program.modeDescriptor().Mode() != ScreenModeBrowser {
		return false
	}
	return program.mainViewResolver().ContentKind == MainContentKindPullRequestDetail
}

var browserDetailTabs = []detailTabID{fixedDetailTab(DescriptionDetailTab), fixedDetailTab(CommentsDetailTab), fixedDetailTab(CommitsDetailTab), fixedDetailTab(ChangesDetailTab)}

func (program *Program) visibleDetailTabs() []detailTabID {
	visibleTabs := append([]detailTabID(nil), browserDetailTabs...)
	pullRequestKey, ok := program.currentPullRequestDetailKeyForVisibleTabs()
	if !ok {
		return visibleTabs
	}
	if program.detailState.commitDiffTab.visibleForPullRequestKey(pullRequestKey) {
		visibleTabs = append(visibleTabs, fixedDetailTab(CommitChangesDetailTab))
	}
	if program.detailState.rawFileTabs.visibleForPullRequestKey(pullRequestKey) {
		for _, tab := range program.detailState.rawFileTabs.tabs {
			visibleTabs = append(visibleTabs, rawFileDetailTab(tab.filePath))
		}
	}
	return visibleTabs
}

// reviewVisibleDetailTabs builds the always-on review tab bar: the first
// Changes tab, plus one raw tab per open raw file of the review pull request.
func (program *Program) reviewVisibleDetailTabs() []detailTabID {
	visibleTabs := []detailTabID{fixedDetailTab(ChangesDetailTab)}
	key, ok := program.reviewPullRequestDetailKey()
	if !ok {
		return visibleTabs
	}
	if program.detailState.rawFileTabs.visibleForPullRequestKey(key) {
		for _, tab := range program.detailState.rawFileTabs.tabs {
			visibleTabs = append(visibleTabs, rawFileDetailTab(tab.filePath))
		}
	}
	return visibleTabs
}

func (program *Program) reviewPullRequestDetailKey() (string, bool) {
	state := program.navigationState.reviewSession
	if !state.active {
		return "", false
	}
	key := pullRequestDetailKey(state.summary.Repository, state.summary.Number)
	return key, key != ""
}

// visibleDetailTabIDs returns the tab list of the current mode, so tab
// navigation and tab index work in browser and review modes alike.
func (program *Program) visibleDetailTabIDs() []detailTabID {
	if program.modeDescriptor().Mode() != ScreenModeBrowser {
		return program.reviewVisibleDetailTabs()
	}
	return program.visibleDetailTabs()
}

func (program *Program) currentPullRequestSummaryForVisibleTabs() (githubdomain.PullRequest, bool) {
	if program == nil || program.model == nil || program.modeDescriptor().Mode() != ScreenModeBrowser {
		return githubdomain.PullRequest{}, false
	}

	switch program.model.ScreenState().MainViewResolver().SourceView.Focus {
	case FocusPullRequestsView:
		summary, ok := program.model.SelectedPullRequestSummary()
		if !ok {
			return githubdomain.PullRequest{}, false
		}
		return summary, pullRequestDetailKey(summary.Repository, summary.Number) != ""
	case FocusNotificationsView:
		notification, ok := program.model.SelectedNotification()
		if !ok {
			return githubdomain.PullRequest{}, false
		}
		summary, ok := notification.PullRequestSummary()
		if !ok {
			return githubdomain.PullRequest{}, false
		}
		return summary, pullRequestDetailKey(summary.Repository, summary.Number) != ""
	default:
		return githubdomain.PullRequest{}, false
	}
}

func (program *Program) currentPullRequestDetailKeyForVisibleTabs() (string, bool) {
	summary, ok := program.currentPullRequestSummaryForVisibleTabs()
	if !ok {
		return "", false
	}
	key := pullRequestDetailKey(summary.Repository, summary.Number)
	return key, key != ""
}

func (program *Program) activeDetailTabIndex() int {
	return detailTabIndex(program.visibleDetailTabIDs(), program.detailState.activeTab)
}

func (program *Program) detailTabLabels() []string {
	visibleTabs := program.visibleDetailTabIDs()
	labels := make([]string, 0, len(visibleTabs))
	for _, tab := range visibleTabs {
		labels = append(labels, program.detailTabLabel(tab))
	}
	return labels
}

func (program *Program) detailTabLabel(tab detailTabID) string {
	if tab.isRawFile() {
		return rawFileTabLabel(tab.rawFilePath)
	}
	label := tab.tab.Label()

	switch tab.tab {
	case CommentsDetailTab:
		activityCount, ok := program.selectedPullRequestDetailActivityCount()
		if !ok {
			return label
		}
		return fmt.Sprintf("%s (%d)", label, activityCount)
	case CommitsDetailTab:
		commitCount, ok := program.selectedPullRequestDetailCommitCount()
		if !ok {
			return label
		}
		return fmt.Sprintf("%s (%d)", label, commitCount)
	case CommitChangesDetailTab:
		if actual := strings.TrimSpace(program.detailState.commitDiffTab.shortLabel); actual != "" {
			return detailChangesIcon + " " + actual
		}
		if actual := shortPullRequestCommitOID(program.detailState.commitDiffTab.commitOID); actual != "" {
			return detailChangesIcon + " " + actual
		}
		return label
	default:
		return label
	}
}

func (program *Program) selectedPullRequestDetailActivityCount() (int, bool) {
	detail, ok := program.selectedPullRequestDetailForTabs()
	if !ok {
		return 0, false
	}
	return pullRequestDetailActivityCount(detail), true
}

func (program *Program) selectedPullRequestDetailCommitCount() (int, bool) {
	detail, ok := program.selectedPullRequestDetailForTabs()
	if !ok {
		return 0, false
	}
	return len(detail.Commits), true
}

func (program *Program) selectedPullRequestDetailForTabs() (githubdomain.PullRequestDetail, bool) {
	if program.modeDescriptor().Mode() != ScreenModeBrowser {
		return githubdomain.PullRequestDetail{}, false
	}
	summary, ok := program.currentPullRequestSummaryForVisibleTabs()
	if !ok {
		return githubdomain.PullRequestDetail{}, false
	}
	result, ok := program.pullRequestDetailForSummary(summary)
	if !ok || result.err != nil {
		return githubdomain.PullRequestDetail{}, false
	}
	return result.detail, true
}
