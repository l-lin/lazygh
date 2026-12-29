package tui

import (
	"errors"
	"fmt"
	"strings"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

const (
	markPullRequestReadyForReviewActionTitle        = "Mark ready for review"
	convertPullRequestToDraftActionTitle            = "Convert to draft"
	closePullRequestActionTitle                     = "Close PR"
	reopenPullRequestActionTitle                    = "Reopen PR"
	squashMergePullRequestActionTitle               = "Squash and merge PR"
	mergeWhenReadyPullRequestActionTitle            = "Merge when ready"
	removeFromQueuePullRequestActionTitle           = "Remove from queue"
	enablePullRequestAutoMergeActionTitle           = "Enable auto-merge"
	disablePullRequestAutoMergeActionTitle          = "Disable auto-merge"
	updatePullRequestBranchActionTitle              = "Update branch"
	squashMergePullRequestConfirmationPromptMessage = "Press Enter again to squash-merge PR"
	pullRequestMarkedReadyForReviewSuccessMessage   = "PR marked ready for review"
	pullRequestConvertedToDraftSuccessMessage       = "PR converted to draft"
	pullRequestClosedSuccessMessage                 = "PR closed"
	pullRequestReopenedSuccessMessage               = "PR reopened"
	pullRequestSquashMergedSuccessMessage           = "PR squash-merged"
	pullRequestQueuedToMergeSuccessMessage          = "PR queued to merge"
	pullRequestRemovedFromQueueSuccessMessage       = "PR removed from queue"
	pullRequestAutoMergeEnabledSuccessMessage       = "PR auto-merge enabled"
	pullRequestAutoMergeDisabledSuccessMessage      = "PR auto-merge disabled"
	pullRequestBranchUpdatedSuccessMessage          = "PR branch updated"
)

func (program *Program) currentPullRequestStageAndMergeActions() []actionsPopupAction {
	if !program.pullRequestStateMutationVisible() {
		return nil
	}

	status, ok := program.currentPullRequestStageAndMergeStatus()
	if !ok {
		return nil
	}

	switch status {
	case "DRAFT":
		actions := []actionsPopupAction{program.markPullRequestReadyForReviewAction()}
		if program.currentPullRequestCanUpdateBranch() {
			actions = append(actions, program.updatePullRequestBranchAction())
		}
		return append(actions, program.closePullRequestAction())
	case "OPEN", "QUEUED":
		actions := []actionsPopupAction{program.convertPullRequestToDraftAction()}
		switch {
		case program.currentPullRequestMergeQueueEnabled():
			if action, ok := program.currentPullRequestQueueEnabledAction(); ok {
				actions = append(actions, action)
			}
		case program.currentPullRequestShouldOfferAutoMerge():
			actions = append(actions, program.currentPullRequestAutoMergeAction())
		default:
			actions = append(actions, program.squashMergePullRequestAction())
		}
		if program.currentPullRequestCanUpdateBranch() {
			actions = append(actions, program.updatePullRequestBranchAction())
		}
		return append(actions, program.closePullRequestAction())
	case "CLOSED":
		return []actionsPopupAction{program.reopenPullRequestAction()}
	default:
		return nil
	}
}

func (program *Program) pullRequestStateMutationVisible() bool {
	if !program.isPullRequestContext() || program.reviewModeActive() {
		return false
	}

	switch program.model.Focus() {
	case FocusPullRequestsView:
		return true
	case FocusDetailView:
		return program.shouldShowPullRequestDetailTabs() && program.detailState.activeTab.isFixed(DescriptionDetailTab)
	default:
		return false
	}
}

func (program *Program) currentPullRequestStageAndMergeStatus() (string, bool) {
	summary, ok := program.currentPullRequestSummary()
	if !ok {
		return "", false
	}
	if result, ok := program.pullRequestDetailForSummary(summary); ok && result.err == nil {
		return detailStatus(result.detail, summary), true
	}
	return pullRequestSummaryStatus(summary), true
}

func (program *Program) markPullRequestReadyForReviewAction() actionsPopupAction {
	return actionsPopupAction{
		id:        "mark-pull-request-ready-for-review",
		title:     markPullRequestReadyForReviewActionTitle,
		icon:      actionsPopupEditPullRequestIcon,
		requested: program.requestedPullRequestLifecycleMutation(pullRequestLifecycleMutationReadyForReview, "OPEN", false, pullRequestMarkedReadyForReviewSuccessMessage),
	}
}

func (program *Program) convertPullRequestToDraftAction() actionsPopupAction {
	return actionsPopupAction{
		id:        "convert-pull-request-to-draft",
		title:     convertPullRequestToDraftActionTitle,
		icon:      actionsPopupEditPullRequestIcon,
		requested: program.requestedPullRequestLifecycleMutation(pullRequestLifecycleMutationConvertToDraft, "OPEN", true, pullRequestConvertedToDraftSuccessMessage),
	}
}

func (program *Program) closePullRequestAction() actionsPopupAction {
	return actionsPopupAction{
		id:        "close-pull-request",
		title:     closePullRequestActionTitle,
		icon:      actionsPopupClosePullRequestIcon,
		requested: program.requestedPullRequestLifecycleMutation(pullRequestLifecycleMutationClose, "CLOSED", program.currentPullRequestDraftState(), pullRequestClosedSuccessMessage),
	}
}

func (program *Program) reopenPullRequestAction() actionsPopupAction {
	return actionsPopupAction{
		id:        "reopen-pull-request",
		title:     reopenPullRequestActionTitle,
		icon:      actionsPopupReopenPullRequestIcon,
		requested: program.requestedPullRequestLifecycleMutation(pullRequestLifecycleMutationReopen, "OPEN", program.currentPullRequestDraftState(), pullRequestReopenedSuccessMessage),
	}
}

func (program *Program) squashMergePullRequestAction() actionsPopupAction {
	return actionsPopupAction{
		id:        "squash-merge-pull-request",
		title:     squashMergePullRequestActionTitle,
		icon:      actionsPopupReviewApproveIcon,
		requested: program.requestedPullRequestSquashMerge(),
	}
}

func (program *Program) mergeWhenReadyPullRequestAction(optimisticState pullRequestMergeWhenReadyState) actionsPopupAction {
	return actionsPopupAction{
		id:        "merge-when-ready-pull-request",
		title:     mergeWhenReadyPullRequestActionTitle,
		icon:      actionsPopupReviewApproveIcon,
		requested: program.requestedPullRequestMergeWhenReady(optimisticState, pullRequestMergeWhenReadySuccessMessage(optimisticState)),
	}
}

func (program *Program) removeFromQueuePullRequestAction() actionsPopupAction {
	return actionsPopupAction{
		id:        "remove-from-queue-pull-request",
		title:     removeFromQueuePullRequestActionTitle,
		icon:      actionsPopupClosePullRequestIcon,
		requested: program.requestedPullRequestMergeQueueMutation(pullRequestMergeQueueMutationDequeue, false, pullRequestRemovedFromQueueSuccessMessage),
	}
}

func pullRequestMergeWhenReadySuccessMessage(optimisticState pullRequestMergeWhenReadyState) string {
	if optimisticState == pullRequestMergeWhenReadyStateAutoMerge {
		return pullRequestAutoMergeEnabledSuccessMessage
	}
	return pullRequestQueuedToMergeSuccessMessage
}

func (program *Program) currentPullRequestQueueEnabledAction() (actionsPopupAction, bool) {
	switch {
	case program.currentPullRequestInMergeQueue():
		return program.removeFromQueuePullRequestAction(), true
	case program.currentPullRequestAutoMergeEnabled():
		return program.disablePullRequestAutoMergeAction(), true
	case program.currentPullRequestViewerCanEnableAutoMerge():
		return program.mergeWhenReadyPullRequestAction(pullRequestMergeWhenReadyStateAutoMerge), true
	case program.currentPullRequestQueueReadyNow():
		return program.mergeWhenReadyPullRequestAction(pullRequestMergeWhenReadyStateQueue), true
	default:
		return actionsPopupAction{}, false
	}
}

func (program *Program) currentPullRequestAutoMergeAction() actionsPopupAction {
	if program.currentPullRequestAutoMergeEnabled() {
		return program.disablePullRequestAutoMergeAction()
	}
	return program.enablePullRequestAutoMergeAction()
}

func (program *Program) enablePullRequestAutoMergeAction() actionsPopupAction {
	return actionsPopupAction{
		id:        "enable-pull-request-auto-merge",
		title:     enablePullRequestAutoMergeActionTitle,
		icon:      actionsPopupReviewApproveIcon,
		requested: program.requestedPullRequestAutoMergeMutation(pullRequestAutoMergeMutationEnable, true, pullRequestAutoMergeEnabledSuccessMessage),
	}
}

func (program *Program) disablePullRequestAutoMergeAction() actionsPopupAction {
	return actionsPopupAction{
		id:        "disable-pull-request-auto-merge",
		title:     disablePullRequestAutoMergeActionTitle,
		icon:      actionsPopupClosePullRequestIcon,
		requested: program.requestedPullRequestAutoMergeMutation(pullRequestAutoMergeMutationDisable, false, pullRequestAutoMergeDisabledSuccessMessage),
	}
}

func (program *Program) updatePullRequestBranchAction() actionsPopupAction {
	return actionsPopupAction{
		id:        "update-pull-request-branch",
		title:     updatePullRequestBranchActionTitle,
		icon:      actionsPopupRefreshPullRequestIcon,
		requested: program.requestedPullRequestBranchUpdate(),
	}
}

func (program *Program) requestedPullRequestLifecycleMutation(kind pullRequestLifecycleMutationKind, state string, isDraft bool, successMessage string) Msg {
	target, summary, err := program.selectedPullRequestMutationContext()
	if err != nil {
		return actionsPopupErrorRequested(err)
	}
	return MsgPullRequestLifecycleMutationRequested{Kind: kind, Target: target, Summary: summary, State: state, IsDraft: isDraft, SuccessMessage: successMessage}
}

func (program *Program) requestedPullRequestAutoMergeMutation(kind pullRequestAutoMergeMutationKind, enabled bool, successMessage string) Msg {
	target, summary, err := program.selectedPullRequestMutationContext()
	if err != nil {
		return actionsPopupErrorRequested(err)
	}
	return MsgPullRequestAutoMergeMutationRequested{Kind: kind, Target: target, Summary: summary, Enabled: enabled, SuccessMessage: successMessage}
}

func (program *Program) requestedPullRequestMergeWhenReady(optimisticState pullRequestMergeWhenReadyState, successMessage string) Msg {
	target, summary, err := program.selectedPullRequestMutationContext()
	if err != nil {
		return actionsPopupErrorRequested(err)
	}
	return MsgPullRequestMergeWhenReadyRequested{Target: target, Summary: summary, OptimisticState: optimisticState, SuccessMessage: successMessage}
}

func (program *Program) requestedPullRequestMergeQueueMutation(kind pullRequestMergeQueueMutationKind, inQueue bool, successMessage string) Msg {
	target, summary, err := program.selectedPullRequestMutationContext()
	if err != nil {
		return actionsPopupErrorRequested(err)
	}
	return MsgPullRequestMergeQueueMutationRequested{Kind: kind, Target: target, Summary: summary, InQueue: inQueue, SuccessMessage: successMessage}
}

func (program *Program) requestedPullRequestBranchUpdate() Msg {
	target, summary, err := program.selectedPullRequestMutationContext()
	if err != nil {
		return actionsPopupErrorRequested(err)
	}
	return MsgPullRequestBranchUpdateRequested{Target: target, Summary: summary}
}

func (program *Program) requestedPullRequestSquashMerge() Msg {
	target, summary, err := program.selectedPullRequestMutationContext()
	if err != nil {
		return actionsPopupErrorRequested(err)
	}
	return MsgPullRequestSquashMergeRequested{Target: target, Summary: summary}
}

func (program *Program) currentPullRequestDraftState() bool {
	summary, ok := program.currentPullRequestSummary()
	if !ok {
		return false
	}
	if result, ok := program.pullRequestDetailForSummary(summary); ok && result.err == nil {
		return result.detail.IsDraft || summary.IsDraft
	}
	return summary.IsDraft
}

func (program *Program) currentPullRequestShouldOfferAutoMerge() bool {
	if program.currentPullRequestMergeabilityStatus() == pullRequestOverviewStatusFailure {
		return false
	}
	return program.currentPullRequestHasUnmetMergeRequirements()
}

func (program *Program) currentPullRequestHasUnmetMergeRequirements() bool {
	for _, status := range []pullRequestOverviewStatus{
		program.currentPullRequestReviewDecisionStatus(),
		program.currentPullRequestStatusCheckStatus(),
		program.currentPullRequestMergeabilityStatus(),
	} {
		switch status {
		case pullRequestOverviewStatusPending, pullRequestOverviewStatusFailure:
			return true
		}
	}
	return false
}

func (program *Program) currentPullRequestQueueReadyNow() bool {
	if program.currentPullRequestMergeabilityStatus() == pullRequestOverviewStatusFailure {
		return false
	}
	return !program.currentPullRequestHasUnmetMergeRequirements()
}

func (program *Program) currentPullRequestHasOngoingBuilds() bool {
	return program.currentPullRequestStatusCheckStatus() == pullRequestOverviewStatusPending
}

func (program *Program) currentPullRequestReviewDecisionStatus() pullRequestOverviewStatus {
	summary, ok := program.currentPullRequestSummary()
	if !ok {
		return pullRequestOverviewStatusMuted
	}
	if result, ok := program.pullRequestDetailForSummary(summary); ok && result.err == nil {
		return pullRequestOverviewStatusForReviewDecision(firstNonEmpty(result.detail.ReviewDecision, summary.ReviewDecision))
	}
	return pullRequestOverviewStatusForReviewDecision(summary.ReviewDecision)
}

func (program *Program) currentPullRequestStatusCheckStatus() pullRequestOverviewStatus {
	summary, ok := program.currentPullRequestSummary()
	if !ok {
		return pullRequestOverviewStatusMuted
	}
	if result, ok := program.pullRequestDetailForSummary(summary); ok && result.err == nil && len(result.detail.StatusCheckRollup) > 0 {
		return pullRequestOverviewStatusForChecks(result.detail.StatusCheckRollup)
	}
	return pullRequestOverviewStatusForStatusCheckRollupState(summary.StatusCheckRollupState)
}

func (program *Program) currentPullRequestMergeabilityStatus() pullRequestOverviewStatus {
	summary, ok := program.currentPullRequestSummary()
	if !ok {
		return pullRequestOverviewStatusMuted
	}
	if result, ok := program.pullRequestDetailForSummary(summary); ok && result.err == nil {
		return pullRequestOverviewStatusForMergeability(firstNonEmpty(result.detail.Mergeable, summary.Mergeable), firstNonEmpty(result.detail.MergeStateStatus, summary.MergeStateStatus))
	}
	return pullRequestOverviewStatusForMergeability(summary.Mergeable, summary.MergeStateStatus)
}

func (program *Program) currentPullRequestAutoMergeEnabled() bool {
	summary, ok := program.currentPullRequestSummary()
	if !ok {
		return false
	}
	if result, ok := program.pullRequestDetailForSummary(summary); ok && result.err == nil {
		return result.detail.AutoMergeRequest != nil
	}
	return summary.AutoMergeRequest != nil
}

func (program *Program) currentPullRequestCanUpdateBranch() bool {
	summary, ok := program.currentPullRequestSummary()
	if !ok || !strings.EqualFold(strings.TrimSpace(summary.State), "OPEN") {
		return false
	}
	if result, ok := program.pullRequestDetailForSummary(summary); ok && result.err == nil {
		return pullRequestOutOfDateWithBase(result.detail)
	}
	return strings.EqualFold(strings.TrimSpace(summary.MergeStateStatus), "BEHIND")
}

func (program *Program) selectedPullRequestMutationContext() (pullRequestActionTarget, githubdomain.PullRequest, error) {
	target, ok := program.selectedPullRequestActionTarget()
	if !ok {
		return pullRequestActionTarget{}, githubdomain.PullRequest{}, errActionsPopupActionUnavailable
	}
	summary, ok := program.currentPullRequestSummary()
	if !ok {
		return pullRequestActionTarget{}, githubdomain.PullRequest{}, errActionsPopupActionUnavailable
	}
	if !program.hasPullRequestMutations() {
		return pullRequestActionTarget{}, githubdomain.PullRequest{}, errors.New("github loader is unavailable")
	}
	return target, summary, nil
}

func pullRequestReadyCommand(repository string, number int, undo bool) string {
	command := formatStatusLineCommand("gh", "pr", "ready", fmt.Sprintf("%d", number), "-R", repository)
	if undo {
		return command + " --undo"
	}
	return command
}

func closePullRequestCommand(repository string, number int) string {
	return formatStatusLineCommand("gh", "pr", "close", fmt.Sprintf("%d", number), "-R", repository)
}

func reopenPullRequestCommand(repository string, number int) string {
	return formatStatusLineCommand("gh", "pr", "reopen", fmt.Sprintf("%d", number), "-R", repository)
}

func squashMergePullRequestCommand(repository string, number int) string {
	return formatStatusLineCommand("gh", "pr", "merge", fmt.Sprintf("%d", number), "-R", repository, "--squash")
}

func enablePullRequestAutoMergeCommand(repository string, number int) string {
	return formatStatusLineCommand("gh", "pr", "merge", fmt.Sprintf("%d", number), "-R", repository, "--auto", "--squash")
}

func disablePullRequestAutoMergeCommand(repository string, number int) string {
	return formatStatusLineCommand("gh", "pr", "merge", fmt.Sprintf("%d", number), "-R", repository, "--disable-auto")
}

func updatePullRequestBranchCommand(repository string, number int) string {
	return formatStatusLineCommand("gh", "pr", "update-branch", fmt.Sprintf("%d", number), "-R", repository)
}

func pullRequestHasOngoingBuilds(checks []githubdomain.PullRequestStatusCheck) bool {
	for _, check := range checks {
		if !strings.EqualFold(strings.TrimSpace(check.Status), "COMPLETED") {
			return true
		}
	}
	return false
}

func pullRequestStatusCheckRollupStateIsOngoing(state string) bool {
	switch strings.ToUpper(strings.TrimSpace(state)) {
	case "PENDING", "EXPECTED":
		return true
	default:
		return false
	}
}

func (program *Program) applyVisiblePullRequestLifecycleMutation(summary githubdomain.PullRequest, state string, isDraft bool) {
	if pullRequestDetailKey(summary.Repository, summary.Number) == "" {
		return
	}

	program.mutateLoadedPullRequestSummaries(summary, func(current *githubdomain.PullRequest) {
		current.State = state
		current.IsDraft = isDraft
		if !strings.EqualFold(state, "OPEN") {
			current.AutoMergeRequest = nil
			current.IsInMergeQueue = false
			current.MergeQueueEntry = nil
		}
		if strings.EqualFold(state, "MERGED") {
			current.ReviewDecision = ""
			current.ReviewRequests = nil
			current.Mergeable = ""
			current.MergeStateStatus = ""
			current.StatusCheckRollupState = ""
		}
	})
	program.mutateOrSeedPullRequestDetail(summary, state, isDraft)
	program.invalidatePullRequestMutationCaches(summary)
}

func (program *Program) mutateOrSeedPullRequestDetail(summary githubdomain.PullRequest, state string, isDraft bool) {
	key := pullRequestDetailKey(summary.Repository, summary.Number)
	if key == "" {
		return
	}

	autoMergeRequest := clonePullRequestAutoMergeRequest(summary.AutoMergeRequest)
	mergeQueueEntry := clonePullRequestMergeQueueEntry(summary.MergeQueueEntry)
	isInMergeQueue := summary.IsInMergeQueue
	if !strings.EqualFold(state, "OPEN") {
		autoMergeRequest = nil
		mergeQueueEntry = nil
		isInMergeQueue = false
	}

	result, ok := program.pullRequestDetailCache[key]
	if !ok || result.err != nil {
		result = pullRequestDetailResult{detail: githubdomain.PullRequestDetail{
			Title:                    strings.TrimSpace(summary.Title),
			Number:                   summary.Number,
			URL:                      strings.TrimSpace(summary.URL),
			Body:                     strings.TrimSpace(summary.Body),
			ReviewDecision:           strings.TrimSpace(summary.ReviewDecision),
			State:                    state,
			IsDraft:                  isDraft,
			AutoMergeRequest:         autoMergeRequest,
			IsMergeQueueEnabled:      summary.IsMergeQueueEnabled,
			IsInMergeQueue:           isInMergeQueue,
			MergeQueueEntry:          mergeQueueEntry,
			ViewerCanEnableAutoMerge: summary.ViewerCanEnableAutoMerge,
		}}
	} else {
		result.detail.Title = firstNonEmpty(result.detail.Title, strings.TrimSpace(summary.Title))
		result.detail.URL = firstNonEmpty(result.detail.URL, strings.TrimSpace(summary.URL))
		result.detail.Body = firstNonEmpty(result.detail.Body, strings.TrimSpace(summary.Body))
		result.detail.ReviewDecision = firstNonEmpty(result.detail.ReviewDecision, strings.TrimSpace(summary.ReviewDecision))
		result.detail.State = state
		result.detail.IsDraft = isDraft
		result.detail.AutoMergeRequest = autoMergeRequest
		result.detail.IsMergeQueueEnabled = result.detail.IsMergeQueueEnabled || summary.IsMergeQueueEnabled
		result.detail.IsInMergeQueue = isInMergeQueue
		result.detail.MergeQueueEntry = mergeQueueEntry
		result.detail.ViewerCanEnableAutoMerge = result.detail.ViewerCanEnableAutoMerge || summary.ViewerCanEnableAutoMerge
	}
	if strings.EqualFold(state, "MERGED") {
		result.detail.ReviewDecision = ""
		result.detail.ReviewRequests = nil
		result.detail.Mergeable = ""
		result.detail.MergeStateStatus = ""
	}
	result.sourceUpdatedAt = ""
	result.needsRefresh = true
	program.applyPullRequestDetailCacheResult(pullRequestRepositoryName(summary.Repository), summary.Number, result, pullRequestDetailCacheApplyOptions{clearInFlight: true})
}

func (program *Program) applyVisiblePullRequestAutoMergeMutation(summary githubdomain.PullRequest, enabled bool) {
	autoMergeRequest := clonePullRequestAutoMergeRequest(summary.AutoMergeRequest)
	if enabled {
		autoMergeRequest = &githubdomain.PullRequestAutoMergeRequest{}
	} else {
		autoMergeRequest = nil
	}

	program.mutateLoadedPullRequestSummaries(summary, func(current *githubdomain.PullRequest) {
		current.IsMergeQueueEnabled = current.IsMergeQueueEnabled || summary.IsMergeQueueEnabled
		if enabled {
			current.ViewerCanEnableAutoMerge = false
		} else if current.IsMergeQueueEnabled || summary.IsMergeQueueEnabled {
			current.ViewerCanEnableAutoMerge = true
		}
		current.AutoMergeRequest = clonePullRequestAutoMergeRequest(autoMergeRequest)
	})

	key := pullRequestDetailKey(summary.Repository, summary.Number)
	if key == "" {
		return
	}
	if result, ok := program.pullRequestDetailCache[key]; ok && result.err == nil {
		result.detail.IsMergeQueueEnabled = result.detail.IsMergeQueueEnabled || summary.IsMergeQueueEnabled
		if enabled {
			result.detail.ViewerCanEnableAutoMerge = false
		} else if result.detail.IsMergeQueueEnabled || summary.IsMergeQueueEnabled {
			result.detail.ViewerCanEnableAutoMerge = true
		}
		result.detail.AutoMergeRequest = clonePullRequestAutoMergeRequest(autoMergeRequest)
		result.sourceUpdatedAt = ""
		result.needsRefresh = true
		program.applyPullRequestDetailCacheResult(pullRequestRepositoryName(summary.Repository), summary.Number, result, pullRequestDetailCacheApplyOptions{clearInFlight: true, invalidateDocuments: true, invalidatePersistent: true})
		return
	}
	program.invalidatePullRequestDetailDocumentCache()
	program.invalidatePersistentPullRequest(pullRequestRepositoryName(summary.Repository), summary.Number)
}

func (program *Program) applyVisiblePullRequestBranchUpdate(summary githubdomain.PullRequest) {
	key := pullRequestDetailKey(summary.Repository, summary.Number)
	if key != "" {
		if result, ok := program.pullRequestDetailCache[key]; ok && result.err == nil {
			result.detail.OutOfDateWithBase = false
			if strings.EqualFold(strings.TrimSpace(result.detail.MergeStateStatus), "BEHIND") {
				result.detail.MergeStateStatus = ""
			}
			result.sourceUpdatedAt = ""
			result.needsRefresh = true
			program.applyPullRequestDetailCacheResult(pullRequestRepositoryName(summary.Repository), summary.Number, result, pullRequestDetailCacheApplyOptions{clearInFlight: true})
		}
	}

	program.mutateLoadedPullRequestSummaries(summary, func(current *githubdomain.PullRequest) {
		if strings.EqualFold(strings.TrimSpace(current.MergeStateStatus), "BEHIND") {
			current.MergeStateStatus = ""
		}
	})
	program.invalidatePullRequestMutationCaches(summary)
}

func (program *Program) invalidatePullRequestMutationCaches(summary githubdomain.PullRequest) {
	key := pullRequestDetailKey(summary.Repository, summary.Number)
	if key == "" {
		return
	}

	program.updateReviewStore(func(store reviewStore) reviewStore {
		store = store.withoutPullRequestDiff(key)
		store = store.withPullRequestDiffLoadCleared(key)
		return store
	})
	program.forgetPendingPullRequestReviewState(pullRequestRepositoryName(summary.Repository), summary.Number)
	program.invalidateReviewDiffRenderCache()
	program.invalidatePullRequestDetailDocumentCache()
	program.invalidatePersistentPullRequest(pullRequestRepositoryName(summary.Repository), summary.Number)
}

func normalizedPullRequestMutationError(err error, _ string) error {
	return normalizeGHCommandError(err)
}
