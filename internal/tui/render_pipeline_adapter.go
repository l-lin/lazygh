package tui

import (
	"github.com/jesseduffield/gocui"
)

func (program *Program) screenLayoutForSize(maxX int, maxY int) ScreenLayout {
	return buildScreenLayout(program.screenLayoutInput(maxY), maxX, maxY)
}

func (program *Program) screenCompositionForSize(maxX int, maxY int) screenComposition {
	if program == nil {
		return screenComposition{}
	}

	input := program.screenLayoutInput(maxY)
	layout := buildScreenLayout(input, maxX, maxY)
	return screenComposition{Layout: layout, Renderers: program.screenRenderers(layout)}
}

func (program *Program) screenLayoutInput(maxY int) screenLayoutInput {
	if program == nil {
		return screenLayoutInput{}
	}

	modalEditor := modalEditorLayoutState{visible: program.modalEditorVisible(), totalHeight: modalEditorTotalHeight}
	if modalEditor.visible {
		modalEditor.totalHeight = program.overlayState.modalEditor.Height()
	}

	buildPopup := pullRequestBuildRunPopupLayoutState{}
	if popup := program.pullRequestBuildRunPopup; popup != nil {
		buildPopup = pullRequestBuildRunPopupLayoutState{
			visible:       true,
			body:          popup.body,
			widthPercent:  popup.widthPercent,
			heightPercent: popup.heightPercent,
		}
	}

	paneLayoutSize := PaneLayoutDefault
	fullscreenPane := FocusPullRequestsView
	if program.model != nil {
		paneLayoutSize = program.model.PaneLayoutSize()
		fullscreenPane = program.model.FullscreenPane()
	}

	footer := program.footerPresenter()
	input := screenLayoutInput{
		screenState:          footer.screenState,
		contentMaxY:          program.layoutContentHeight(maxY),
		paneLayoutSize:       paneLayoutSize,
		fullscreenPane:       fullscreenPane,
		sidebarTopPaneHeight: program.sidebarTopPaneHeight(),
		footer:               footer,
		helpVisible:          program.overlayState.helpVisible,
		searchPromptVisible:  program.searchPromptVisible(),
		modalEditor:          modalEditor,
		buildPopup:           buildPopup,
		transientErrorPopup:  transientErrorPopupLayoutState{message: program.overlayState.transientErrorPopup.message},
		actionsPopupVisible:  program.model != nil && program.model.ActionsPopupVisible(),
	}
	if input.helpVisible {
		input.help = program.helpPresenter()
	}
	if input.actionsPopupVisible {
		input.actionsPopup = program.actionsPopupPresenter()
		input.actionsPopupSearchVisible = program.model.ActionsPopupSearchActive()
	}
	return input
}

func (program *Program) screenRenderers(layout ScreenLayout) map[string]ViewRenderer {
	if program == nil {
		return nil
	}

	renderers := map[string]ViewRenderer{
		viewDetailName:               viewRendererFuncs{configure: program.configureDetailView, render: program.renderDetailView},
		viewUserName:                 viewRendererFuncs{configure: program.configureUserView, render: program.renderUserView},
		viewPullRequestsName:         viewRendererFuncs{configure: program.configurePullRequestsView, render: program.renderPullRequestsView},
		viewNotificationsName:        viewRendererFuncs{configure: program.configureNotificationsView, render: program.renderNotificationsView},
		viewHelpName:                 viewRendererFuncs{configure: program.configureHelpView, render: program.renderHelpView},
		viewSearchName:               viewRendererFuncs{configure: program.configureSearchView, render: program.renderSearchView},
		viewModalEditorName:          viewRendererFuncs{configure: program.configureModalEditorView, render: program.renderModalEditorView},
		viewPullRequestBuildInfoName: viewRendererFuncs{configure: program.configurePullRequestBuildRunPopupView, render: program.renderPullRequestBuildRunPopupView},
		viewTransientErrorPopupName:  viewRendererFuncs{configure: program.configureTransientErrorPopupView, render: program.renderTransientErrorPopupView},
		viewActionsPopupChromeName:   viewRendererFuncs{configure: program.configureActionsPopupChromeView, render: program.renderActionsPopupChromeView},
		viewActionsPopupName:         viewRendererFuncs{configure: program.configureActionsPopupView, render: program.renderActionsPopupView},
		viewActionsPopupSearchName:   viewRendererFuncs{configure: program.configureActionsPopupSearchView, render: program.renderActionsPopupSearchView},
		viewStatusLineName:           viewRendererFuncs{configure: program.configureStatusLineView, render: program.renderStatusLineView},
	}

	for _, frame := range layout.FooterFrames {
		if !frame.Visible {
			continue
		}
		renderers[frame.ViewName] = viewRendererFuncs{
			configure: program.configurePaneFooterView,
			render: func(view *gocui.View) {
				program.renderPaneFooterView(view, frame.Text)
			},
		}
	}

	if frame := layout.StatusLineKeyHints; frame.Visible {
		renderers[viewStatusLineKeyHintsName] = viewRendererFuncs{
			configure: program.configureStatusLineKeyHintsView,
			render: func(view *gocui.View) {
				program.renderStatusLineKeyHintsView(view, frame.Text)
			},
		}
	}

	return renderers
}
