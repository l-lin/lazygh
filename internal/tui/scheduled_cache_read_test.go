package tui

import (
	"testing"

	"github.com/jesseduffield/gocui"
	persistcache "github.com/l-lin/lazygh/internal/cache"
	githubdomain "github.com/l-lin/lazygh/internal/github"
)

type deferredRefreshUI struct{ updates []func(*gocui.Gui) error }

func (ui *deferredRefreshUI) Apply(_ *gocui.Gui, update func(*gocui.Gui) error) {
	ui.updates = append(ui.updates, update)
}

type countingRefreshCache struct {
	fakePersistentPullRequestCache
	reads int
}

func (cache *countingRefreshCache) PullRequestDiff(repository string, number int) (persistcache.CachedPullRequestDiff, bool, error) {
	cache.reads++
	return cache.fakePersistentPullRequestCache.PullRequestDiff(repository, number)
}

func TestScheduledRefresh_GivenReplacedCache_WhenOldCheckArrives_ThenSkipOldContent(t *testing.T) {
	subject := given_programWithTestGitHubDeps(given_model(), &fakePullRequestDetailLoader{})
	subject.asyncRunner = &capturingAsyncRunner{}
	subject.pullRequestCache = &fakePersistentPullRequestCache{diffs: map[string]persistcache.CachedPullRequestDiff{"acme/widgets#42": {SourceUpdatedAt: "old"}}}
	checked := subject.scheduledRefreshSnapshot().check([]githubdomain.PullRequest{given_refreshSummary()})
	subject.cacheRevision++

	(scheduledPullRequestRefreshCmd{checked: &checked, diffSummaries: checked.targets}).execute(subject, nil)

	if _, actual := subject.pullRequestDiffCache["acme/widgets#42"]; actual {
		t.Fatal("restored a diff from the previous cache")
	}
}

func TestScheduledRefresh_GivenColdCache_WhenListWorkerFinishes_ThenUIReusesDiskCheck(t *testing.T) {
	subject := given_programWithTestGitHubDeps(given_model(), &fakePullRequestDetailLoader{})
	gui := given_headlessGui(t)
	defer gui.Close()
	ui := &deferredRefreshUI{}
	runner := &capturingAsyncRunner{}
	cache := &countingRefreshCache{}
	cache.diffs = map[string]persistcache.CachedPullRequestDiff{"acme/widgets#42": {SourceUpdatedAt: "previous"}}
	subject.pullRequestCache = cache
	subject.uiUpdater = ui
	subject.asyncRunner = runner
	subject.pullRequestListQueries = &fakePullRequestListQueries{pullRequests: []githubdomain.PullRequest{given_refreshSummary()}}

	(loadPullRequestsCmd{Source: pullRequestLoadSourceScheduled}).execute(subject, gui)
	runner.runs[0]()

	if actual, expected := cache.reads, 1; actual != expected {
		t.Fatalf("expected %d worker reads, actual %d", expected, actual)
	}
	for _, update := range ui.updates {
		then_noError(t, update(gui))
	}
	if actual := subject.pullRequestDiffCache["acme/widgets#42"].sourceUpdatedAt; actual != "previous" {
		t.Fatalf("expected cached diff, actual version %q", actual)
	}
	if actual, expected := cache.reads, 1; actual != expected {
		t.Fatalf("expected %d total reads, actual %d", expected, actual)
	}
}
