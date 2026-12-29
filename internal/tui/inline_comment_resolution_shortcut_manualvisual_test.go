//go:build manualvisual

package tui

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jesseduffield/gocui"

	"github.com/l-lin/lazygh/internal/githubcli"
)

const (
	inlineCommentResolutionShortcutReadyTokenEnv   = "LAZYGH_TMUX_READY_TOKEN"
	inlineCommentResolutionShortcutLoadingTokenEnv = "LAZYGH_TMUX_LOADING_TOKEN"
	inlineCommentResolutionShortcutDoneTokenEnv    = "LAZYGH_TMUX_DONE_TOKEN"
)

func TestManualVisual_BrowserChangesInlineCommentResolutionShortcut(t *testing.T) {
	readyToken := strings.TrimSpace(os.Getenv(inlineCommentResolutionShortcutReadyTokenEnv))
	loadingToken := strings.TrimSpace(os.Getenv(inlineCommentResolutionShortcutLoadingTokenEnv))
	doneToken := strings.TrimSpace(os.Getenv(inlineCommentResolutionShortcutDoneTokenEnv))
	if readyToken == "" || doneToken == "" {
		t.Skip("manualvisual inline-comment resolution shortcut check needs tmux wait-for tokens")
	}

	loader := &fakePullRequestDetailLoader{
		details: map[string]githubcli.PullRequestDetail{"acme/widgets#42": given_pullRequestDetailWithOwnedInlineThreadForChangesEditTests()},
		diffs:   map[string]githubcli.PullRequestDiff{"acme/widgets#42": given_pullRequestDiffWithOwnedInlineThreadForChangesEditTests()},
	}
	subject := given_pullRequestCommentProgram(given_pullRequestCommentModel(), loader)
	subject.markdownRenderer = &fakeMarkdownRenderer{outputs: map[string]string{"Original inline body": "Rendered original inline body"}}

	gui, actualErr := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputTrue})
	if actualErr != nil {
		t.Fatalf("expected no error, actual %v", actualErr)
	}
	defer gui.Close()

	subject.configureGUI(gui)
	gui.SetManagerFunc(subject.layout)
	if actualErr = subject.layout(gui); actualErr != nil {
		t.Fatalf("expected no error, actual %v", actualErr)
	}
	if actualErr = subject.setKeybindings(gui); actualErr != nil {
		t.Fatalf("expected no error, actual %v", actualErr)
	}
	if actualErr = subject.openDetail(gui, nil); actualErr != nil {
		t.Fatalf("expected no error, actual %v", actualErr)
	}
	subject.detailState.activeTab = fixedDetailTab(ChangesDetailTab)
	if actualErr = subject.afterStateChange(gui); actualErr != nil {
		t.Fatalf("expected no error, actual %v", actualErr)
	}
	if actualErr = subject.focusDetailView(gui, nil); actualErr != nil {
		t.Fatalf("expected no error, actual %v", actualErr)
	}
	given_reviewModeDetailCursorOnLineContaining(t, gui, subject, "Rendered original inline body")
	subject.asyncRunner = &capturingAsyncRunner{}
	subject.uiUpdater = immediateUIUpdater{}
	if actualErr = subject.setKeybindings(gui); actualErr != nil {
		t.Fatalf("expected no error, actual %v", actualErr)
	}

	stopPolling := make(chan struct{})
	pollingStopped := make(chan struct{})
	go func() {
		defer close(pollingStopped)
		if actualErr := signalTmuxWaitTokenWhenCondition(gui, readyToken, stopPolling, func(gui *gocui.Gui) bool {
			keyHintsView, hintsErr := gui.View(viewStatusLineKeyHintsName)
			return hintsErr == nil && strings.Contains(keyHintsView.Buffer(), "Ctrl+R: resolve")
		}); actualErr != nil {
			return
		}
		if loadingToken != "" {
			if actualErr := signalTmuxWaitTokenWhenCondition(gui, loadingToken, stopPolling, func(gui *gocui.Gui) bool {
				statusLineView, statusErr := gui.View(viewStatusLineName)
				return statusErr == nil && strings.Contains(statusLineView.Buffer(), "gh api graphql")
			}); actualErr != nil {
				return
			}
		}
		if actualErr := waitForTmuxToken(doneToken); actualErr != nil {
			return
		}
		gui.Update(func(*gocui.Gui) error {
			return gocui.ErrQuit
		})
	}()

	actualErr = gui.MainLoop()
	close(stopPolling)
	<-pollingStopped
	if actualErr != nil && !errors.Is(actualErr, gocui.ErrQuit) {
		t.Fatalf("expected no error, actual %v", actualErr)
	}
}
