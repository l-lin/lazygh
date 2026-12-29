package tui

import (
	"strings"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

func (program *Program) applyPullRequestsCacheHydrated(message MsgPullRequestsCacheHydrated) {
	program.applyPullRequestFreshnessSnapshot(message.Freshness)
	program.applyLoadedPullRequestRows(message.Tab, message.PullRequests)
	program.selectOpenedPullRequestRow(message.Tab)
	program.markCurrentPullRequestSeen()
}

func (program *Program) applyNotificationsCacheHydrated(message MsgNotificationsCacheHydrated) {
	program.model.SetNotificationRows(notificationRowsWithRepositoryStyle(program.runtimeConfig.displayConfig.RepositoryStyle, program.filterDoneNotifications(message.Notifications)))
}

func (program *Program) applyConnectedUserLoaded(message MsgConnectedUserLoaded) {
	program.finishStatusLineOperation(program.connectedUserStatusOperationID(), message.Err)
	connectedUserLogin := ""
	connectedUserName := ""
	if message.Err == nil {
		connectedUserLogin = strings.TrimSpace(message.User.Login)
		connectedUserName = strings.TrimSpace(message.User.Name)
	}
	if program.setConnectedUser(connectedUserLogin, connectedUserName) {
		program.invalidatePullRequestDetailDocumentCache()
		program.invalidateReviewDiffRenderCache()
	}
	program.model.SetUsers([]Item{connectedUserStateItem(message.User, message.Err)})
}

func (program *Program) applyManualRefreshCompletion(err error) []Cmd {
	program.completeManualRefreshOperation(err)
	return nil
}

func (program *Program) applyPullRequestsLoaded(message MsgPullRequestsLoaded) []Cmd {
	if message.Generation != 0 && message.Generation != program.pullRequestLoadGeneration(message.Tab) {
		if message.ScheduledRefreshBatchID != 0 {
			return program.completeScheduledPullRequestRefreshWork(message.ScheduledRefreshBatchID, nil)
		}
		return nil
	}
	program.setPullRequestsLoading(message.Tab, false)
	if message.ScheduledRefreshBatchID == 0 && !program.manualRefreshInProgress() {
		program.finishStatusLineOperation(program.pullRequestListStatusOperationID(message.Tab), message.Err)
	}
	manualRefresh := program.consumeManualPullRequestListRefresh(message.Tab)
	if message.Err == nil {
		var scheduledRefreshTargets []githubdomain.PullRequest
		if message.Source == pullRequestLoadSourceScheduled {
			// Freshness must be checked before row application can mark the current detail seen.
			if message.scheduledCheck != nil {
				scheduledRefreshTargets = message.scheduledCheck.targets
			} else {
				scheduledRefreshTargets = program.pullRequestsNeedingScheduledRefresh(message.PullRequests)
			}
		}
		refreshErrorBelongsToTab := program.pullRequestListStore != nil && program.pullRequestListStore.pullRequestRefreshErrorKnown && program.pullRequestListStore.pullRequestRefreshErrorTab == message.Tab
		if refreshErrorBelongsToTab {
			program.updatePullRequestListStore(func(store pullRequestListStore) pullRequestListStore {
				return store.withoutPullRequestRefreshError()
			})
			if strings.HasPrefix(program.feedbackMessage, pullRequestListRefreshErrorPrefix) {
				program.clearFeedbackMessage()
			}
		}
		program.cachePullRequests(message.Tab, message.PullRequests)
		if message.Source == pullRequestLoadSourceScheduled {
			program.applyLoadedPullRequestRowsWithoutMarkingSeen(message.Tab, message.PullRequests)
		} else {
			program.applyLoadedPullRequestRows(message.Tab, message.PullRequests)
		}
		program.selectOpenedPullRequestRow(message.Tab)
		if message.Source != pullRequestLoadSourceScheduled {
			program.markCurrentPullRequestSeen()
		}
		if message.Source == pullRequestLoadSourceScheduled {
			if message.ScheduledRefreshBatchID != 0 && program.scheduledPullRequestRefreshBatchCancelled(message.ScheduledRefreshBatchID) {
				return program.completeScheduledPullRequestRefreshWork(message.ScheduledRefreshBatchID, nil)
			}
			program.addScheduledPullRequestRefreshWork(message.ScheduledRefreshBatchID, 1)
			commands := []Cmd{scheduledPullRequestRefreshCmd{
				checked:         message.scheduledCheck,
				detailSummaries: append([]githubdomain.PullRequest(nil), scheduledRefreshTargets...),
				diffSummaries:   append([]githubdomain.PullRequest(nil), scheduledRefreshTargets...),
				batchID:         message.ScheduledRefreshBatchID,
			}}
			if message.ScheduledRefreshBatchID != 0 {
				commands = append(commands, program.completeScheduledPullRequestRefreshWork(message.ScheduledRefreshBatchID, nil)...)
			}
			if manualRefresh {
				commands = append(commands, program.applyManualRefreshCompletion(nil)...)
			}
			return commands
		}
		if manualRefresh {
			return program.applyManualRefreshCompletion(nil)
		}
		return nil
	}

	program.updatePullRequestListStore(func(store pullRequestListStore) pullRequestListStore {
		return store.withPullRequestRefreshError(message.Tab)
	})
	if !program.shouldPreservePullRequestRowsOnRefreshError(message.Tab) {
		program.setPullRequestsCount(message.Tab, 0, false)
		program.model.SetPullRequestRows(message.Tab, pullRequestStateRowsWithRepositoryStyle(program.runtimeConfig.displayConfig.RepositoryStyle, program.pullRequestListState(message.Tab), nil, message.Err))
	}
	if message.ScheduledRefreshBatchID != 0 {
		return program.completeScheduledPullRequestRefreshWork(message.ScheduledRefreshBatchID, message.Err)
	}
	if manualRefresh {
		return program.applyManualRefreshCompletion(message.Err)
	}
	return nil
}

func (program *Program) selectOpenedPullRequestRow(tab PullRequestTab) {
	openedSummary, ok := program.openedPullRequestSummaryForTab(tab)
	if !ok {
		return
	}

	rows := program.model.PullRequestRows(tab)
	for index, row := range rows {
		if row.Summary == nil || !samePullRequestIdentity(*row.Summary, openedSummary) {
			continue
		}
		program.model.SelectPullRequestIndex(tab, index)
		return
	}
}

func (program *Program) applyNotificationsLoaded(message MsgNotificationsLoaded) []Cmd {
	program.finishNotificationsLoading()
	if !program.manualRefreshInProgress() {
		program.finishStatusLineOperation(message.StatusLineOperationID, message.Err)
	}
	manualRefresh := program.consumeManualNotificationRefresh()
	if message.Err == nil {
		filteredNotifications := program.filterDoneNotifications(message.Notifications)
		program.cacheNotifications(filteredNotifications)
		program.model.SetNotificationRows(notificationRowsWithRepositoryStyle(program.runtimeConfig.displayConfig.RepositoryStyle, filteredNotifications))
		if manualRefresh {
			return program.applyManualRefreshCompletion(nil)
		}
		return nil
	}

	if !program.shouldPreserveNotificationRowsOnRefreshError() {
		program.model.SetNotificationRows(notificationsStateRows(nil, message.Err))
	}
	if manualRefresh {
		return program.applyManualRefreshCompletion(message.Err)
	}
	return nil
}

func (program *Program) applyPullRequestDetailLoaded(message MsgPullRequestDetailLoaded) []Cmd {
	key := pullRequestDetailKey(message.Summary.Repository, message.Summary.Number)
	if key == "" {
		return program.completeScheduledPullRequestRefreshWork(message.ScheduledRefreshBatchID, message.Err)
	}
	completeScheduled := func(err error) []Cmd {
		return program.completeScheduledPullRequestRefreshWork(message.ScheduledRefreshBatchID, err)
	}

	program.updateDetailStore(func(store detailStore) detailStore {
		return store.withPullRequestDetailLoadCleared(key)
	})
	if message.ScheduledRefreshBatchID == 0 && !program.manualRefreshInProgress() {
		program.finishStatusLineOperation(program.pullRequestDetailStatusOperationID(key), message.Err)
	}
	manualRefresh := program.consumeManualPullRequestDetailRefresh(key)
	if message.PendingReviewStateKnown {
		program.updateReviewStore(func(store reviewStore) reviewStore {
			return store.withPendingPullRequestReviewCached(key, message.PendingReviewState)
		})
	}
	if message.Err == nil {
		message.Summary.UpdatedAt = firstNonEmpty(strings.TrimSpace(message.Detail.UpdatedAt), message.Summary.UpdatedAt)
		clonedDetail := clonePullRequestDetail(message.Detail)
		program.cachePullRequestDetail(message.Summary, clonedDetail)
		program.updateDetailStore(func(store detailStore) detailStore {
			return store.withPullRequestDetailCached(key, pullRequestDetailResult{detail: clonedDetail, sourceUpdatedAt: pullRequestSummaryVersion(message.Summary)})
		})
		program.refreshLoadedPullRequestSummaryFromDetail(message.Summary, clonedDetail)
		program.invalidatePullRequestDocuments(key)
		if message.ScheduledRefreshBatchID != 0 {
			return completeScheduled(nil)
		}
		if manualRefresh {
			return program.applyManualRefreshCompletion(nil)
		}
		return nil
	}

	if !program.canKeepPullRequestDetailOnRefreshError(key) {
		program.updateDetailStore(func(store detailStore) detailStore {
			return store.withPullRequestDetailCached(key, pullRequestDetailResult{err: message.Err, needsRefresh: true, retry: program.pullRequestDetailCache[key].retry.afterFailure(program.currentTime())})
		})
		program.invalidatePullRequestDocuments(key)
		if message.ScheduledRefreshBatchID != 0 {
			return completeScheduled(message.Err)
		}
		if manualRefresh {
			return program.applyManualRefreshCompletion(message.Err)
		}
		return nil
	}

	cachedResult := program.pullRequestDetailCache[key]
	cachedResult.needsRefresh = true
	cachedResult.retry = cachedResult.retry.afterFailure(program.currentTime())
	program.updateDetailStore(func(store detailStore) detailStore {
		return store.withPullRequestDetailCached(key, cachedResult)
	})
	if message.ScheduledRefreshBatchID != 0 {
		return completeScheduled(message.Err)
	}
	if manualRefresh {
		return program.applyManualRefreshCompletion(message.Err)
	}
	return nil
}

func (program *Program) refreshLoadedPullRequestSummaryFromDetail(summary githubdomain.PullRequest, detail githubdomain.PullRequestDetail) {
	program.mutateLoadedPullRequestSummaries(summary, func(current *githubdomain.PullRequest) {
		if current == nil {
			return
		}
		current.Title = firstNonEmpty(strings.TrimSpace(detail.Title), current.Title)
		current.Body = firstNonEmpty(strings.TrimSpace(detail.Body), current.Body)
		current.URL = firstNonEmpty(strings.TrimSpace(detail.URL), current.URL)
		current.State = firstNonEmpty(strings.TrimSpace(detail.State), current.State)
		current.IsDraft = detail.IsDraft
		current.UpdatedAt = firstNonEmpty(strings.TrimSpace(detail.UpdatedAt), current.UpdatedAt)
		current.ReviewDecision = firstNonEmpty(strings.TrimSpace(detail.ReviewDecision), current.ReviewDecision)
		current.MergeStateStatus = firstNonEmpty(strings.TrimSpace(detail.MergeStateStatus), current.MergeStateStatus)
		current.Mergeable = firstNonEmpty(strings.TrimSpace(detail.Mergeable), current.Mergeable)
	})
}

func (program *Program) applyPullRequestDiffLoaded(message MsgPullRequestDiffLoaded) []Cmd {
	key := pullRequestDetailKey(message.Summary.Repository, message.Summary.Number)
	if key == "" {
		return program.completeScheduledPullRequestRefreshWork(message.ScheduledRefreshBatchID, message.Err)
	}
	completeScheduled := func(err error) []Cmd {
		return program.completeScheduledPullRequestRefreshWork(message.ScheduledRefreshBatchID, err)
	}

	program.updateReviewStore(func(store reviewStore) reviewStore {
		return store.withPullRequestDiffLoadCleared(key)
	})
	if message.ScheduledRefreshBatchID == 0 && !program.manualRefreshInProgress() {
		program.finishStatusLineOperation(program.pullRequestDiffStatusOperationID(key), message.Err)
	}
	manualRefresh := program.consumeManualPullRequestDiffRefresh(key)
	if message.Err == nil {
		program.cachePullRequestDiff(message.Summary, message.RawDiff)
		program.updateReviewStore(func(store reviewStore) reviewStore {
			return store.withPullRequestDiffCached(key, pullRequestDiffResult{
				data:                    buildReviewDiffData(message.RawDiff),
				sourceUpdatedAt:         pullRequestSummaryVersion(message.Summary),
				fileTeamOwnersAttempted: message.RawDiff.FileTeamOwnersAttempted,
			})
		})
		program.invalidateReviewDiffRenderCache()
		program.invalidatePullRequestDocuments(key)
		program.clampReviewSessionSelection()
		if message.ScheduledRefreshBatchID != 0 {
			return completeScheduled(nil)
		}
		if manualRefresh {
			return program.applyManualRefreshCompletion(nil)
		}
		return nil
	}

	if !program.canKeepPullRequestDiffOnRefreshError(key) {
		program.updateReviewStore(func(store reviewStore) reviewStore {
			return store.withPullRequestDiffCached(key, pullRequestDiffResult{err: message.Err, needsRefresh: true, retry: program.pullRequestDiffCache[key].retry.afterFailure(program.currentTime())})
		})
		program.invalidateReviewDiffRenderCache()
		program.invalidatePullRequestDocuments(key)
		program.clampReviewSessionSelection()
		if message.ScheduledRefreshBatchID != 0 {
			return completeScheduled(message.Err)
		}
		if manualRefresh {
			return program.applyManualRefreshCompletion(message.Err)
		}
		return nil
	}

	cachedResult := program.pullRequestDiffCache[key]
	cachedResult.needsRefresh = true
	cachedResult.retry = cachedResult.retry.afterFailure(program.currentTime())
	program.updateReviewStore(func(store reviewStore) reviewStore {
		return store.withPullRequestDiffCached(key, cachedResult)
	})
	program.invalidatePullRequestDocuments(key)
	if message.ScheduledRefreshBatchID != 0 {
		return completeScheduled(message.Err)
	}
	if manualRefresh {
		return program.applyManualRefreshCompletion(message.Err)
	}
	return nil
}

func (program *Program) applyCommitDiffLoaded(message MsgCommitDiffLoaded) {
	program.recordError(message.Err)
	key := commitDiffCacheKey(message.PullRequestKey, message.CommitOID)
	if key == "" {
		return
	}

	program.updateReviewStore(func(store reviewStore) reviewStore {
		store = store.withCommitDiffLoadCleared(key)
		if message.Err == nil {
			return store.withCommitDiffCached(key, commitDiffResult{data: buildCommitDiffReviewData(message.Diff)})
		}
		return store.withCommitDiffCached(key, commitDiffResult{err: message.Err})
	})
	program.invalidatePullRequestDetailDocumentCache()
}

func (program *Program) applyRawFileLoaded(message MsgRawFileLoaded) {
	pullRequestKey := strings.TrimSpace(message.PullRequestKey)
	filePath := strings.TrimSpace(message.FilePath)
	if pullRequestKey == "" || filePath == "" {
		return
	}

	program.updateDetailState(func(state detailStateModel) detailStateModel {
		if message.Err != nil {
			return state.withRawFileTabStatus(pullRequestKey, filePath, rawFileTabFailed, "", message.Err.Error())
		}
		content := message.Content
		if strings.ContainsRune(content, 0) {
			content = rawFileBinaryPlaceholderMessage
		}
		return state.withRawFileTabStatus(pullRequestKey, filePath, rawFileTabReady, content, "")
	})
	program.invalidatePullRequestDetailDocumentCache()
}

func (program *Program) applyIssueDetailLoaded(message MsgIssueDetailLoaded) {
	key := notificationDetailKey(message.Repository, message.Number)
	program.finishStatusLineOperation(program.issueDetailStatusOperationID(key), message.Err)
	program.updateDetailStore(func(store detailStore) detailStore {
		return store.withIssueDetailLoaded(key, issueDetailResult{detail: message.Detail, err: message.Err})
	})
}

func (program *Program) applyReleaseDetailLoaded(message MsgReleaseDetailLoaded) {
	key := notificationDetailKey(message.Repository, message.ID)
	program.finishStatusLineOperation(program.releaseDetailStatusOperationID(key), message.Err)
	program.updateDetailStore(func(store detailStore) detailStore {
		return store.withReleaseDetailLoaded(key, releaseDetailResult{detail: message.Detail, err: message.Err})
	})
}

func (program *Program) applyCurrentDetailImageHTMLLoaded(message MsgCurrentDetailImageHTMLLoaded) {
	program.recordError(message.Err)
	loadFailed := message.Err != nil || strings.TrimSpace(message.RenderedHTML) == ""
	program.recordDetailImageHTMLLoadFinished(message.Source.key, loadFailed)
	if loadFailed {
		return
	}

	if !program.applyDetailImageHTMLRendered(message.Source.applyTarget, message.RenderedHTML) {
		return
	}
	program.invalidateReviewDiffRenderCache()
	program.invalidatePullRequestDetailDocumentCache()
}

func (program *Program) applyCurrentDetailImageLoaded(message MsgCurrentDetailImageLoaded) {
	program.recordError(message.Err)
	loadFailed := message.Err != nil
	program.recordDetailImageLoadFinished(message.ImageURL, loadFailed)
	if loadFailed {
		return
	}

	program.detailImageStore.Store(message.ImageURL, message.Image)
	program.invalidateReviewDiffRenderCache()
	program.invalidatePullRequestDetailDocumentCache()
}

func (program *Program) applyLoadingSpinnerTick() {
	program.clearExpiredYankHighlights()
	if !program.shouldAnimateLoadingSpinner() {
		return
	}
	program.advanceLoadingSpinnerFrame()
}

func (program *Program) applyTransientErrorPopupExpired(message MsgTransientErrorPopupExpired) {
	if program.overlayState.transientErrorPopup.generation != message.Generation {
		return
	}
	program.clearExpiredTransientErrorPopup(program.currentTime())
}
