package tui

import "strings"

func (program *Program) footerPresenter() footerPresenter {
	if program == nil {
		return footerPresenter{}
	}
	if program.refreshReadCache.enabled && program.refreshReadCache.footerPresenterSet {
		return program.refreshReadCache.footerPresenter
	}

	submitAction := modalEditorSubmitAction
	submitFallback := "Alt+Enter"
	if program.modalEditorVisible() {
		submitAction = program.overlayState.modalEditor.submitAction()
		submitFallback = program.overlayState.modalEditor.submitHintFallback()
	}

	screen := program.screenState()
	catalog := program.currentKeybindingCatalog()
	presenter := footerPresenter{
		model:                        program.model,
		screenState:                  screen,
		keyResolver:                  catalog.labels,
		helpVisible:                  program.overlayState.helpVisible,
		modalEditorVisible:           program.modalEditorVisible(),
		searchPromptVisible:          program.searchPromptVisible(),
		commandMode:                  program.commandModeActive(),
		pullRequestBuildPopupVisible: program.pullRequestBuildRunPopupVisible(),
		assigneePickerVisible:        program.assigneePickerVisible(),
		modalEditorSubmitAction:      submitAction,
		modalEditorSubmitFallback:    submitFallback,
		paneSearchSummaries:          program.paneSearchSummaries(screen),
	}
	switch presenter.screenState.KeyHintContext() {
	case KeyHintContextBuildInfo:
		presenter.pullRequestBrowserAvailable = program.pullRequestBrowserShortcutAvailable()
	case KeyHintContextMainPanel, KeyHintContextSidePanel:
		focus := presenter.screenState.ActiveView().Focus
		if focus == FocusNotificationsView {
			_, presenter.notificationSelectionVisible = program.selectedNotificationActionTarget()
		}
		if focus == FocusDetailView && catalog.context.resolveThread {
			presenter.inlineCommentResolutionHintLabel = program.inlineCommentResolutionShortcutHintLabel()
		}
		if focus == FocusPullRequestsView || focus == FocusDetailView {
			hint := presenter.paneFooterOverriddenKeyHint("comment", keybindingActionID{scope: keymapScopePullRequests, action: "comment_on_pull_request"})
			if hint != "" && program.paneFooterCommentShortcutAvailable(focus) {
				presenter.commentHint = hint
			}
		}
	}
	program.cacheFooterPresenter(presenter)
	return presenter
}

func (program *Program) paneFooterCommentShortcutAvailable(focus Focus) bool {
	if program == nil || program.model == nil {
		return false
	}

	switch focus {
	case FocusPullRequestsView:
		if program.actionContext().IsReviewContext() {
			return false
		}
		_, ok := program.selectedPullRequestCommentTarget()
		return ok
	case FocusDetailView:
		switch program.inputContext().DetailInputMode {
		case DetailInputModePullRequestComment:
			_, ok := program.selectedPullRequestCommentTarget()
			return ok
		case DetailInputModeBrowserChangesInlineComment:
			_, err := program.selectedBrowserChangesInlineCommentSelection()
			return err == nil
		case DetailInputModeReviewInlineComment:
			_, err := program.selectedReviewInlineCommentSelection()
			return err == nil
		default:
			return false
		}
	default:
		return false
	}
}

func (program *Program) paneSearchSummaries(screen ScreenState) map[Focus]string {
	if program == nil || program.model == nil {
		return nil
	}

	var summaries map[Focus]string
	add := func(focus Focus, query string, count func() int) {
		if strings.TrimSpace(query) == "" {
			return
		}
		if summaries == nil {
			summaries = make(map[Focus]string)
		}
		summaries[focus] = searchSummaryText(query, count())
	}

	model := program.model
	detailQuery := model.appliedSearchQuery(SearchTargetDetail, MyPullRequestsTab)
	add(FocusDetailView, detailQuery, func() int {
		return len(program.currentDetailDocument(nil).searchMatches(detailQuery))
	})
	if isReviewScreenMode(screen.Mode) {
		query := program.reviewFileTreeSearchQuery()
		add(FocusPullRequestsView, query, func() int { return program.reviewFileTreeSearchMatchCount(query) })
		return summaries
	}

	add(FocusUserView, model.appliedSearchQuery(SearchTargetUser, MyPullRequestsTab), func() int { return len(model.visibleUserIndexes()) })
	if projection := projectScreenStateApplication(screen); projection.hasPullRequestTab {
		tab := projection.activePullRequestTab
		add(FocusPullRequestsView, model.appliedSearchQuery(SearchTargetPullRequests, tab), func() int { return len(model.visiblePullRequestIndexes(tab)) })
	}
	add(FocusNotificationsView, model.appliedSearchQuery(SearchTargetNotifications, MyPullRequestsTab), func() int { return len(model.visibleNotificationIndexes()) })
	return summaries
}
