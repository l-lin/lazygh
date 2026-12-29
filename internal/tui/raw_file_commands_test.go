package tui

import (
	"errors"
	"testing"
)

func given_programWithRawTabLoading(key, filePath string) *Program {
	subject := NewProgram()
	subject.updateDetailState(func(state detailStateModel) detailStateModel {
		return state.withRawFileTabOpened(key, filePath)
	})
	return subject
}

func TestUpdate_GivenRawFileLoaded_WhenApplied_ThenTheRawTabBecomesReady(t *testing.T) {
	// GIVEN
	subject := given_programWithRawTabLoading("acme/widgets#42", "src/a.go")
	// WHEN
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "src/a.go", Content: "package main\n"})
	// THEN
	tab, ok := subject.detailState.rawFileTabs.tabFor("src/a.go")
	if !ok {
		t.Fatalf("expected raw tab present, actual missing")
	}
	expected := rawFileTab{pullRequestKey: "acme/widgets#42", filePath: "src/a.go", status: rawFileTabReady, content: "package main\n"}
	if tab != expected {
		t.Fatalf("expected %+v, actual %+v", expected, tab)
	}
}

func TestUpdate_GivenRawFileLoadError_WhenApplied_ThenTheRawTabStoresTheFailure(t *testing.T) {
	// GIVEN
	subject := given_programWithRawTabLoading("acme/widgets#42", "src/a.go")
	loadErr := errors.New("boom")
	// WHEN
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "src/a.go", Err: loadErr})
	// THEN
	tab, ok := subject.detailState.rawFileTabs.tabFor("src/a.go")
	if !ok {
		t.Fatalf("expected raw tab present, actual missing")
	}
	expected := rawFileTab{pullRequestKey: "acme/widgets#42", filePath: "src/a.go", status: rawFileTabFailed, errorMessage: "boom"}
	if tab != expected {
		t.Fatalf("expected %+v, actual %+v", expected, tab)
	}
}

func TestUpdate_GivenBinaryRawFileContent_WhenApplied_ThenTheRawTabStoresTheBinaryPlaceholder(t *testing.T) {
	// GIVEN
	subject := given_programWithRawTabLoading("acme/widgets#42", "logo.png")
	// WHEN
	Update(subject, MsgRawFileLoaded{PullRequestKey: "acme/widgets#42", FilePath: "logo.png", Content: "\x00\x01binary"})
	// THEN
	tab, ok := subject.detailState.rawFileTabs.tabFor("logo.png")
	if !ok {
		t.Fatalf("expected raw tab present, actual missing")
	}
	expected := rawFileTab{pullRequestKey: "acme/widgets#42", filePath: "logo.png", status: rawFileTabReady, content: rawFileBinaryPlaceholderMessage}
	if tab != expected {
		t.Fatalf("expected %+v, actual %+v", expected, tab)
	}
}

func TestUpdate_GivenRawFileLoadedForAnotherPullRequest_WhenApplied_ThenTheOpenTabStaysUnchanged(t *testing.T) {
	// GIVEN
	subject := given_programWithRawTabLoading("acme/widgets#42", "src/a.go")

	// WHEN
	Update(subject, MsgRawFileLoaded{PullRequestKey: "other/widgets#7", FilePath: "src/a.go", Content: "stale content"})

	// THEN
	tab, ok := subject.detailState.rawFileTabs.tabFor("src/a.go")
	if !ok {
		t.Fatalf("expected raw tab present, actual missing")
	}
	if tab.status != rawFileTabLoading {
		t.Fatalf("expected the tab to stay loading, actual %+v", tab)
	}
	if tab.content != "" {
		t.Fatalf("expected no stale content stored, actual %q", tab.content)
	}
}

func TestLoadRawFileCmd_GivenAvailableFile_WhenExecuted_ThenItLoadsTheContentIntoTheRawTab(t *testing.T) {
	// GIVEN
	subject := given_programWithRawTabLoading("acme/widgets#42", "src/a.go")
	loader := &fakePullRequestDetailLoader{fileContents: map[string]string{"acme/widgets#42\x00src/a.go": "content"}}
	subject.detailQueries = loader
	subject.uiUpdater = immediateUIUpdater{}
	asyncRunner := &capturingAsyncRunner{}
	subject.asyncRunner = asyncRunner
	gui := given_headlessGui(t)
	defer gui.Close()
	// WHEN
	loadRawFileCmd{PullRequestKey: "acme/widgets#42", Repository: "acme/widgets", Number: 42, FilePath: "src/a.go"}.execute(subject, gui)
	if len(asyncRunner.runs) != 1 {
		t.Fatalf("expected one queued load, actual %d", len(asyncRunner.runs))
	}
	asyncRunner.runs[0]()
	// THEN
	if len(loader.fileContentCalls) != 1 {
		t.Fatalf("expected one file content call, actual %d", len(loader.fileContentCalls))
	}
	tab, ok := subject.detailState.rawFileTabs.tabFor("src/a.go")
	if !ok {
		t.Fatalf("expected raw tab present, actual missing")
	}
	if tab.status != rawFileTabReady || tab.content != "content" {
		t.Fatalf("expected ready tab with content, actual %+v", tab)
	}
}

func TestLoadRawFileCmd_GivenMissingTarget_WhenExecuted_ThenItDoesNotQueueAWork(t *testing.T) {
	// GIVEN
	subject := NewProgram()
	subject.detailQueries = &fakePullRequestDetailLoader{}
	asyncRunner := &capturingAsyncRunner{}
	subject.asyncRunner = asyncRunner
	gui := given_headlessGui(t)
	defer gui.Close()
	// WHEN
	loadRawFileCmd{PullRequestKey: "", Repository: "acme/widgets", Number: 42, FilePath: "src/a.go"}.execute(subject, gui)
	// THEN
	if len(asyncRunner.runs) != 0 {
		t.Fatalf("expected no queued load, actual %d", len(asyncRunner.runs))
	}
}
