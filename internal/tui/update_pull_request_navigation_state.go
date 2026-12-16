package tui

import (
	"strings"
	"time"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

type openedPullRequestNormalization struct {
	pullRequests              []githubdomain.PullRequest
	matchedOpenedSummary      githubdomain.PullRequest
	matchedOpenedSummaryKnown bool
}

func (program *Program) pinOpenedPullRequestSummary(tab PullRequestTab, summary githubdomain.PullRequest) {
	program.pinOpenedPullRequestSummaryState(tab, summary)
}

func (program *Program) openedPullRequestSummaryForTab(tab PullRequestTab) (githubdomain.PullRequest, bool) {
	if program.navigationState.openedPullRequestSummary == nil || program.navigationState.openedPullRequestTab != tab {
		return githubdomain.PullRequest{}, false
	}
	return *program.navigationState.openedPullRequestSummary, true
}

func (program *Program) applyLoadedPullRequestRows(tab PullRequestTab, pullRequests []githubdomain.PullRequest) {
	program.applyLoadedPullRequestRowsWithSeenPolicy(tab, pullRequests, true)
}

func (program *Program) applyLoadedPullRequestRowsWithoutMarkingSeen(tab PullRequestTab, pullRequests []githubdomain.PullRequest) {
	program.applyLoadedPullRequestRowsWithSeenPolicy(tab, pullRequests, false)
}

func (program *Program) applyLoadedPullRequestRowsWithSeenPolicy(tab PullRequestTab, pullRequests []githubdomain.PullRequest, markCurrentSeen bool) {
	selectedKey := program.selectedPullRequestKey(tab)
	normalized := program.normalizeLoadedPullRequests(tab, pullRequests)
	normalized.pullRequests = sortPullRequests(normalized.pullRequests)
	if normalized.matchedOpenedSummaryKnown {
		program.pinOpenedPullRequestSummary(tab, normalized.matchedOpenedSummary)
	}

	program.updatePullRequestListStore(func(store pullRequestListStore) pullRequestListStore {
		store = store.withPullRequestFreshnessTrackingEnabled()
		store = store.withPullRequestTabMembership(tab, normalized.pullRequests)
		return store.withoutPullRequestFreshnessAbsentFromTabs(configuredPullRequestTabs(program.model))
	})
	rows := pullRequestStateRowsWithRepositoryStyle(program.runtimeConfig.displayConfig.RepositoryStyle, program.pullRequestListState(tab), normalized.pullRequests, nil)
	rows = program.decoratePullRequestRows(rows)
	program.setPullRequestsCount(tab, pullRequestSummaryRowCount(rows), true)
	program.model.SetPullRequestRows(tab, rows)
	program.selectPullRequestKeyOrFirst(tab, selectedKey)
	if markCurrentSeen {
		program.markCurrentPullRequestSeen()
	}
}

func (program *Program) pullRequestsNeedingScheduledRefresh(pullRequests []githubdomain.PullRequest) []githubdomain.PullRequest {
	return program.scheduledRefreshSnapshot().check(pullRequests).targets
}

type scheduledRefreshCheck struct {
	targets   []githubdomain.PullRequest
	hydration []Msg
	revision  uint64
}

type scheduledRefreshSnapshot struct {
	details  map[string]pullRequestDetailResult
	diffs    map[string]pullRequestDiffResult
	cache    persistentPullRequestCache
	writer   *persistentCacheWriter
	revision uint64
	owners   bool
	now      time.Time
}

// The stores replace their maps on update. Workers must not read live Program state.
func (program *Program) scheduledRefreshSnapshot() scheduledRefreshSnapshot {
	return scheduledRefreshSnapshot{
		details:  program.pullRequestDetailCache,
		diffs:    program.pullRequestDiffCache,
		cache:    program.pullRequestCache,
		writer:   program.cacheWriter,
		revision: program.cacheRevision,
		owners:   program.shouldLoadPullRequestDiffTeamOwners(),
		now:      program.currentTime(),
	}
}

func (snapshot scheduledRefreshSnapshot) check(pullRequests []githubdomain.PullRequest) scheduledRefreshCheck {
	result := scheduledRefreshCheck{revision: snapshot.revision}
	seen := make(map[string]struct{}, len(pullRequests))
	for _, pullRequest := range pullRequests {
		key := pullRequestDetailKey(pullRequest.Repository, pullRequest.Number)
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		detail, detailKnown := snapshot.details[key]
		loadDetail := !detailKnown
		if !detailKnown {
			detail, detailKnown = readCachedDetail(snapshot.cache, snapshot.writer, pullRequest)
		}
		diff, diffKnown := snapshot.diffs[key]
		loadDiff := !diffKnown
		if !diffKnown {
			diff, diffKnown = readCachedDiff(snapshot.cache, snapshot.writer, pullRequest)
		}
		now := snapshot.now
		if (detail.retry.ready(now) && pullRequestDetailNeedsRefresh(pullRequest, detail, detailKnown)) || (diff.retry.ready(now) && pullRequestDiffNeedsRefresh(pullRequest, diff, diffKnown, snapshot.owners)) {
			result.targets = append(result.targets, pullRequest)
			if loadDetail && detailKnown {
				result.hydration = append(result.hydration, MsgPullRequestDetailCacheHydrated{Summary: pullRequest, Result: detail})
			}
			if loadDiff && diffKnown {
				result.hydration = append(result.hydration, MsgPullRequestDiffCacheHydrated{Summary: pullRequest, Result: diff})
			}
		}
	}
	return result
}

func (program *Program) selectedPullRequestKey(tab PullRequestTab) string {
	if program == nil || program.model == nil {
		return ""
	}
	rows := program.model.PullRequestRows(tab)
	index := program.model.SelectedPullRequestIndex(tab)
	if index < 0 || index >= len(rows) || rows[index].Summary == nil {
		return ""
	}
	return pullRequestDetailKey(rows[index].Summary.Repository, rows[index].Summary.Number)
}

func (program *Program) refreshPullRequestUnreadMarkers() {
	if program == nil || program.model == nil {
		return
	}
	for _, tab := range program.model.PullRequestTabs() {
		program.model.SetPullRequestRows(tab, program.decoratePullRequestRows(program.model.PullRequestRows(tab)))
	}
}

func (program *Program) selectPullRequestKeyOrFirst(tab PullRequestTab, key string) {
	rows := program.model.PullRequestRows(tab)
	if strings.TrimSpace(key) != "" {
		for index, row := range rows {
			if row.Summary == nil {
				continue
			}
			actualKey := pullRequestDetailKey(row.Summary.Repository, row.Summary.Number)
			if actualKey == key {
				program.model.SelectPullRequestIndex(tab, index)
				return
			}
		}
	}
	program.model.SelectPullRequestIndex(tab, 0)
}

func (program *Program) normalizeLoadedPullRequests(tab PullRequestTab, pullRequests []githubdomain.PullRequest) openedPullRequestNormalization {
	openedSummary, ok := program.openedPullRequestSummaryForTab(tab)
	return normalizePullRequestsWithOpenedSummary(pullRequests, openedSummary, ok)
}

func normalizePullRequestsWithOpenedSummary(pullRequests []githubdomain.PullRequest, openedSummary githubdomain.PullRequest, hasOpenedSummary bool) openedPullRequestNormalization {
	if !hasOpenedSummary {
		return openedPullRequestNormalization{pullRequests: pullRequests}
	}

	updatedPullRequests := append([]githubdomain.PullRequest(nil), pullRequests...)
	for _, pullRequest := range updatedPullRequests {
		if !samePullRequestIdentity(pullRequest, openedSummary) {
			continue
		}
		return openedPullRequestNormalization{
			pullRequests:              updatedPullRequests,
			matchedOpenedSummary:      pullRequest,
			matchedOpenedSummaryKnown: true,
		}
	}

	return openedPullRequestNormalization{pullRequests: append([]githubdomain.PullRequest{openedSummary}, updatedPullRequests...)}
}
