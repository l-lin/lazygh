package tui

import (
	"testing"
	"time"
)

func TestCacheWriter_GivenQueuedInvalidation_WhenReadingDiff_ThenSkipOldDiskData(t *testing.T) {
	subject := NewProgram()
	cache := &countingRefreshCache{}
	subject.pullRequestCache = cache
	subject.cacheWriter = &persistentCacheWriter{}
	block := blockedCacheAction{make(chan struct{}), make(chan struct{})}
	defer subject.cacheWriter.wait()
	defer close(block.release)
	subject.queuePersistentCacheShellAction(block)
	subject.invalidatePersistentPullRequest("acme/widgets", 42)
	subject.syncPersistentCacheShellState()

	subject.pullRequestDiffFromPersistentCache(given_refreshSummary())

	if actual, expected := cache.reads, 0; actual != expected {
		t.Fatalf("expected no disk reads, actual %d", actual)
	}
}

type blockedCacheAction struct {
	started chan struct{}
	release chan struct{}
}

func (action blockedCacheAction) sync(persistentPullRequestCache) {
	close(action.started)
	<-action.release
}

func TestDispatch_GivenBlockedCacheWrite_WhenMovingSelection_ThenNavigationCompletesBeforeDiskWrite(t *testing.T) {
	subject := NewProgramWithModel(given_model())
	subject.model.FocusPullRequestsView()
	subject.pullRequestCache = &fakePersistentPullRequestCache{}
	subject.cacheWriter = &persistentCacheWriter{}
	first := blockedCacheAction{make(chan struct{}), make(chan struct{})}
	second := blockedCacheAction{make(chan struct{}), make(chan struct{})}
	defer func() {
		subject.cacheWriter.wait()
		select {
		case <-second.started:
		default:
			t.Error("second write did not finish")
		}
	}()
	defer close(second.release)
	defer close(first.release)
	subject.queuePersistentCacheShellAction(first)
	done := make(chan error, 1)
	go func() {
		subject.syncPersistentCacheShellState()
		<-first.started
		subject.queuePersistentCacheShellAction(second)
		done <- subject.dispatch(nil, MsgMoveSideSelection{Delta: 1})
	}()

	select {
	case err := <-done:
		then_noError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("navigation waited for the disk write")
	}
	actual, _ := subject.model.SelectedPullRequestRow()
	if expected := "my-pr-2"; actual.Item.Title != expected {
		t.Fatalf("expected %s, actual %s", expected, actual.Item.Title)
	}
	select {
	case <-second.started:
		t.Fatal("second write ran before the first finished")
	default:
	}
}
