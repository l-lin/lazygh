package tui

import (
	"strings"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

func (program *Program) pullRequestDetailFromPersistentCache(summary githubdomain.PullRequest) (pullRequestDetailResult, bool) {
	return readCachedDetail(program.pullRequestCache, program.cacheWriter, summary)
}

func readCachedDetail(cache persistentPullRequestCache, writer *persistentCacheWriter, summary githubdomain.PullRequest) (pullRequestDetailResult, bool) {
	if cache == nil {
		return pullRequestDetailResult{}, false
	}

	key := pullRequestDetailKey(summary.Repository, summary.Number)
	if key == "" {
		return pullRequestDetailResult{}, false
	}

	if writer.invalidating(key) {
		return pullRequestDetailResult{}, false
	}
	cached, ok, actualErr := cache.PullRequestDetail(pullRequestRepositoryName(summary.Repository), summary.Number)
	if actualErr != nil || !ok {
		return pullRequestDetailResult{}, false
	}

	clonedDetail := clonePullRequestDetail(cached.Detail)
	return pullRequestDetailResult{
		detail:          clonedDetail,
		sourceUpdatedAt: strings.TrimSpace(cached.SourceUpdatedAt),
		needsRefresh:    cachedPullRequestNeedsRefresh(summary, cached.SourceUpdatedAt) || pullRequestDetailMissingBrowserTabData(clonedDetail),
	}, true
}

func pullRequestDetailNeedsRefresh(summary githubdomain.PullRequest, result pullRequestDetailResult, ok bool) bool {
	if !ok || result.err != nil {
		return true
	}

	currentVersion := pullRequestSummaryVersion(summary)
	if currentVersion == "" {
		return result.needsRefresh
	}

	return result.needsRefresh || strings.TrimSpace(result.sourceUpdatedAt) != currentVersion
}

func (program *Program) canKeepPullRequestDetailOnRefreshError(key string) bool {
	result, ok := program.pullRequestDetailCache[key]
	return ok && result.err == nil
}

func (program *Program) cachePullRequestDetail(summary githubdomain.PullRequest, detail githubdomain.PullRequestDetail) {
	program.queuePersistentCacheShellAction(savePullRequestDetailPersistentCacheAction{summary: summary, detail: clonePullRequestDetail(detail)})
}

func (program *Program) pullRequestDiffFromPersistentCache(summary githubdomain.PullRequest) (pullRequestDiffResult, bool) {
	return readCachedDiff(program.pullRequestCache, program.cacheWriter, summary)
}

func readCachedDiff(cache persistentPullRequestCache, writer *persistentCacheWriter, summary githubdomain.PullRequest) (pullRequestDiffResult, bool) {
	if cache == nil {
		return pullRequestDiffResult{}, false
	}

	key := pullRequestDetailKey(summary.Repository, summary.Number)
	if key == "" {
		return pullRequestDiffResult{}, false
	}

	if writer.invalidating(key) {
		return pullRequestDiffResult{}, false
	}
	cached, ok, actualErr := cache.PullRequestDiff(pullRequestRepositoryName(summary.Repository), summary.Number)
	if actualErr != nil || !ok {
		return pullRequestDiffResult{}, false
	}

	return pullRequestDiffResult{
		data:                    buildReviewDiffData(cached.Diff),
		sourceUpdatedAt:         strings.TrimSpace(cached.SourceUpdatedAt),
		needsRefresh:            cachedPullRequestNeedsRefresh(summary, cached.SourceUpdatedAt),
		fileTeamOwnersAttempted: cached.Diff.FileTeamOwnersAttempted,
	}, true
}

func pullRequestDiffNeedsRefresh(summary githubdomain.PullRequest, result pullRequestDiffResult, ok bool, shouldLoadTeamOwners bool) bool {
	if !ok || result.err != nil {
		return true
	}

	if shouldLoadTeamOwners && !result.fileTeamOwnersAttempted {
		return true
	}

	currentVersion := pullRequestSummaryVersion(summary)
	if currentVersion == "" {
		return result.needsRefresh
	}

	return result.needsRefresh || strings.TrimSpace(result.sourceUpdatedAt) != currentVersion
}

func (program *Program) canKeepPullRequestDiffOnRefreshError(key string) bool {
	result, ok := program.pullRequestDiffCache[key]
	return ok && result.err == nil
}

func (program *Program) cachePullRequestDiff(summary githubdomain.PullRequest, diff githubdomain.PullRequestDiff) {
	program.queuePersistentCacheShellAction(savePullRequestDiffPersistentCacheAction{summary: summary, diff: clonePersistentCachePullRequestDiff(diff)})
}

func (program *Program) invalidatePersistentPullRequest(repository string, number int) {
	if pullRequestKeyFromIdentity(repository, number) == "" {
		return
	}
	program.cacheRevision++
	program.queuePersistentCacheShellAction(invalidatePullRequestPersistentCacheAction{repository: repository, number: number})
}

func pullRequestSummaryVersion(summary any) string {
	summaryValue, ok := toDomainPullRequestSummary(summary)
	if !ok {
		return ""
	}
	return strings.TrimSpace(summaryValue.UpdatedAt)
}

func cachedPullRequestNeedsRefresh(summary any, cachedSourceUpdatedAt string) bool {
	currentVersion := pullRequestSummaryVersion(summary)
	if currentVersion == "" {
		return true
	}

	return strings.TrimSpace(cachedSourceUpdatedAt) != currentVersion
}

func pullRequestDetailMissingBrowserTabData(detail any) bool {
	detailValue, ok := toDomainPullRequestDetail(detail)
	if !ok {
		return true
	}
	if len(detailValue.Commits) == 0 {
		return true
	}

	for _, check := range detailValue.StatusCheckRollup {
		if pullRequestOverviewStatusForCheck(check) == pullRequestOverviewStatusPending {
			continue
		}
		if strings.TrimSpace(check.Link) == "" {
			return true
		}
	}
	return false
}
