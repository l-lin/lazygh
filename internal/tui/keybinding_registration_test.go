package tui

import (
	"testing"

	"github.com/jesseduffield/gocui"
	appconfig "github.com/l-lin/lazygh/internal/config"
)

func TestRegistration_GivenResolvedCatalog_WhenRefreshingUnchangedGUI_ThenSkipsSpecAllocations(t *testing.T) {
	subject, gui := given_reviewDescriptionBenchmarkProgram(t)
	defer gui.Close()
	subject.withRefreshReadCache(func() {
		then_noError(t, subject.setKeybindings(gui))
		actual := testing.AllocsPerRun(5, func() {
			if err := subject.reloadRegisteredKeybindings(gui); err != nil {
				t.Fatal(err)
			}
		})
		if actual != 0 {
			t.Fatalf("expected no allocations, actual %v", actual)
		}
	})
}

func TestRegistration_GivenNewGUI_WhenOverridingQuit_ThenRegistersBothKeymaps(t *testing.T) {
	subject := NewProgramWithModel(defaultProgramModel())
	first := given_headlessGui(t)
	then_noError(t, subject.setKeybindings(first))
	first.Close()
	gui := given_headlessGui(t)
	defer gui.Close()
	then_noError(t, subject.setKeybindings(gui))
	then_noError(t, gui.DeleteKeybinding("", gocui.KeyCtrlC, gocui.ModNone))
	subject.ApplyKeymapOverrides(appconfig.KeymapOverrides{"global": {"quit": {"Q"}}})
	then_noError(t, subject.reloadRegisteredKeybindings(gui))
	then_noError(t, gui.DeleteKeybinding("", 'Q', gocui.ModNone))
}

func TestRegistration_GivenPartialFailure_WhenRestoringPreviousMode_ThenRepairsGUI(t *testing.T) {
	subject := NewProgramWithModel(defaultProgramModel())
	gui := given_headlessGui(t)
	defer gui.Close()
	then_noError(t, subject.setKeybindings(gui))
	expected := given_guiKeybindingCount(t, gui)
	then_noError(t, gui.BlacklistKeybinding(gocui.KeyEsc))
	subject.detailState.viewState.mode = detailVisualMode
	if actual := subject.reloadRegisteredKeybindings(gui); actual != gocui.ErrBlacklisted {
		t.Fatalf("expected blacklisted key error, actual %v", actual)
	}
	then_noError(t, gui.WhitelistKeybinding(gocui.KeyEsc))
	subject.detailState.viewState = detailViewState{}
	then_noError(t, subject.reloadRegisteredKeybindings(gui))
	if actual := given_guiKeybindingCount(t, gui); actual != expected {
		t.Fatalf("expected %d bindings, actual %d", expected, actual)
	}
}

func TestRegistration_GivenTemporaryBindings_WhenEnteringAndLeavingModes_ThenGUITracksSpecs(t *testing.T) {
	subject := NewProgramWithModel(defaultProgramModel())
	gui := given_headlessGui(t)
	defer gui.Close()
	subject.pullRequestBuildRunPopup = &pullRequestBuildRunPopupState{}
	then_registered := func() {
		t.Helper()
		then_noError(t, subject.reloadRegisteredKeybindings(gui))
		expected := len(subject.registeredKeybindingSpecs())
		if actual := given_guiKeybindingCount(t, gui); actual != expected {
			t.Fatalf("expected %d bindings, actual %d", expected, actual)
		}
	}
	then_registered()
	for _, state := range []*detailViewState{&subject.detailState.viewState, &subject.pullRequestBuildRunPopup.viewState} {
		state.mode = detailVisualMode
		then_registered()
		state.armCharacterMotion(detailCharacterMotionDirectionForward, detailCharacterMotionMatch)
		then_registered()
		state.pendingCharacterMotion = detailPendingCharacterMotion{}
		then_registered()
		*state = detailViewState{}
		then_registered()
		state.hasLastCharacterMotion = true
		then_registered()
		state.hasLastCharacterMotion = false
		then_registered()
	}
	subject.pullRequestBuildRunPopup = nil
	Update(subject, MsgOpenCommandMode{})
	if !subject.commandModeActive() {
		t.Fatal("expected command mode")
	}
	then_registered()
	then_noError(t, gui.DeleteKeybinding(viewSearchName, gocui.KeyCtrlJ, gocui.ModNone))
	subject.overlayState.modalEditor = newModalEditorState("Comment", "draft")
	then_registered()
	subject.overlayState.modalEditor = newLineModalEditorState("Prompt", "draft")
	then_registered()
}
