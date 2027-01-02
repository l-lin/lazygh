package tui

import (
	"errors"
	"strings"

	"github.com/jesseduffield/gocui"
)

type rawFileWorkflowRuntime struct {
	workflowShellRuntime
	getPullRequestFileContent func(repository string, number int, filePath string) (string, error)
}

type loadRawFileCmd struct {
	PullRequestKey string
	Repository     string
	Number         int
	FilePath       string
	LoadID         rawFileLoadID
}

// errRawFileContentQueryUnavailable settles a load when the query port is
// missing. Without a completion the tab would stay in the loading state.
var errRawFileContentQueryUnavailable = errors.New("raw file content query is unavailable")

func newRawFileWorkflowRuntime(program *Program, gui *gocui.Gui) rawFileWorkflowRuntime {
	runtime := rawFileWorkflowRuntime{workflowShellRuntime: newWorkflowShellRuntime(program, gui)}
	if program == nil || program.detailQueries == nil {
		return runtime
	}

	runtime.getPullRequestFileContent = program.detailQueries.GetPullRequestFileContent
	return runtime
}

func (command loadRawFileCmd) execute(program *Program, gui *gocui.Gui) {
	runtime := newRawFileWorkflowRuntime(program, gui)
	if runtime.dispatchAsyncMessage == nil {
		return
	}

	pullRequestKey := strings.TrimSpace(command.PullRequestKey)
	repository := strings.TrimSpace(command.Repository)
	filePath := strings.TrimSpace(command.FilePath)
	if pullRequestKey == "" || repository == "" || filePath == "" || command.Number <= 0 {
		return
	}

	if runtime.getPullRequestFileContent == nil {
		runtime.dispatchAsyncMessage(MsgRawFileLoaded{PullRequestKey: pullRequestKey, FilePath: filePath, LoadID: command.LoadID, Err: errRawFileContentQueryUnavailable})
		return
	}

	runWorkflowCommandAsync(runtime.runAsync, func() {
		content, err := runtime.getPullRequestFileContent(repository, command.Number, filePath)
		runtime.dispatchAsyncMessage(MsgRawFileLoaded{PullRequestKey: pullRequestKey, FilePath: filePath, LoadID: command.LoadID, Content: content, Err: err})
	})
}
