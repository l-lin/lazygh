package tui

import githubdomain "github.com/l-lin/lazygh/internal/github"

type searchRepeatDirection int

const (
	searchRepeatForward searchRepeatDirection = iota
	searchRepeatBackward
)

type clipboardWriteSelectionTarget int

const (
	clipboardWriteSelectionNone clipboardWriteSelectionTarget = iota
	clipboardWriteSelectionDetail
	clipboardWriteSelectionBuildPopup
)

type MsgFeedbackSet struct {
	Target  Focus
	Message string
	Success bool
}

type MsgErrorReported struct {
	Message string
}

type MsgActionsPopupActionErrorHandled struct {
	Err error
}

type MsgModalEditorOpened struct {
	Descriptor modalEditorOpenDescriptor
}

type MsgModalEditorLineInputRequested struct {
	Intent lineEditorIntent
}

type MsgModalEditorMultilineInputRequested struct {
	Intent multilineEditorIntent
}

type MsgModalEditorClosed struct{}

type MsgModalEditorSubmitRequested struct{}

type MsgModalEditorSubmitFinished struct {
	Err                   error
	Completion            modalEditorSubmitCompletion
	StatusLineOperationID uint64
}

type MsgModalEditorExternalEditRequested struct{}

type MsgModalEditorExternalEditFinished struct {
	Text string
	Err  error
}

type MsgPullRequestBuildRunLoadRequested struct {
	Target pullRequestBuildRunTarget
}

type MsgPullRequestBuildRunJobLogLoadRequested struct {
	Summary githubdomain.PullRequest
	Check   githubdomain.PullRequestStatusCheck
}

type MsgPullRequestBuildRunPopupOpened struct {
	Content pullRequestBuildRunPopupContent
}

type MsgPullRequestBuildRunPopupClosed struct{}

type MsgAdvanceDetailTab struct {
	Delta int
}

type MsgAdvancePullRequestTab struct {
	Delta int
}

type MsgOpenDetailRequested struct{}

type MsgCloseDetailRequested struct{}

type MsgToggleDetailWordWrapRequested struct{}

type MsgToggleDetailDiffSplitViewRequested struct{}

type MsgStartReviewFileTreeSearch struct {
	Query string
}

type MsgSubmitReviewFileTreeSearch struct{}

type MsgCancelReviewFileTreeSearch struct{}

type MsgOpenPullRequestInBrowserView struct {
	Summary githubdomain.PullRequest
}

type MsgOpenPullRequestInPastedTabView struct {
	Summary githubdomain.PullRequest
}

type MsgOpenPullRequestInDetailFullscreen struct {
	SideFocus Focus
}

type MsgExitReviewMode struct{}

type MsgToggleHelp struct{}

type MsgCloseHelp struct{}

type MsgHelpPageNavigationRequested struct {
	Kind pageNavigationKind
}

type MsgAdjustFocusedPane struct {
	Delta int
}

type MsgLineNavigationRequested struct {
	Delta int
}

type pageNavigationKind int

const (
	pageNavigationKindHalfDown pageNavigationKind = iota
	pageNavigationKindHalfUp
	pageNavigationKindFullDown
	pageNavigationKindFullUp
)

type MsgPageNavigationRequested struct {
	Kind pageNavigationKind
}

type MsgPageNavigationResolved struct {
	Kind     pageNavigationKind
	PageSize int
}

type MsgSideListViewportRequested struct {
	Placement viewportPlacement
}

type detailViewportOperation int

const (
	detailViewportOperationScrollDown detailViewportOperation = iota
	detailViewportOperationScrollUp
	detailViewportOperationRecenter
	detailViewportOperationPlaceTop
	detailViewportOperationPlaceBottom
)

type MsgDetailViewportRequested struct {
	Operation detailViewportOperation
}

type MsgDetailViewportResolved struct {
	Operation      detailViewportOperation
	Document       detailDocument
	ViewportHeight int
}

type MsgFocusDetailRenderedLineResolved struct {
	RenderedLine   int
	Document       detailDocument
	ViewportHeight int
}

type MsgDetailMotionRequested struct {
	Target        detailMotionTarget
	Operation     detailMotionOperation
	Direction     detailCharacterMotionDirection
	Mode          detailCharacterMotionMode
	Reverse       bool
	SelectionKind detailYankMotionSelectionKind
	Rune          rune
}

type MsgDetailYankRequested struct {
	Target detailMotionTarget
}

type MsgDetailMotionResolved struct {
	Target         detailMotionTarget
	Operation      detailMotionOperation
	Direction      detailCharacterMotionDirection
	Mode           detailCharacterMotionMode
	Reverse        bool
	SelectionKind  detailYankMotionSelectionKind
	Rune           rune
	Document       detailDocument
	ViewportHeight int
}

type MsgDetailViewSyncPlanResolved struct {
	Plan           detailViewSyncPlan
	ViewportHeight int
}

type MsgOpenBrowserURLRequested struct {
	URL            string
	SuccessMessage string
	FailureMessage string
	Target         Focus
}

type MsgOpenBrowserURLFinished struct {
	SuccessMessage string
	FailureMessage string
	Target         Focus
	Err            error
}

type MsgClipboardWriteFinished struct {
	SuccessMessage  string
	FailureMessage  string
	Target          Focus
	Err             error
	Selection       detailSelectionRange
	SelectionTarget clipboardWriteSelectionTarget
}

type MsgSelectedDetailClipboardPrepared struct {
	Target         Focus
	Document       detailDocument
	ViewportHeight int
}

type MsgPullRequestBuildRunPopupClipboardPrepared struct {
	Target         Focus
	Document       detailDocument
	ViewportHeight int
}

type MsgOpenPullRequestByURLPromptRequested struct{}

type MsgReadPullRequestURLFromClipboardRequested struct{}

type MsgOpenPullRequestByURLSubmitRequested struct {
	URL string
}

type MsgPullRequestURLReadFromClipboard struct {
	URL string
	Err error
}

type MsgOpenPullRequestCustomSearchEditorRequested struct{}

type MsgOpenPullRequestCommentComposerRequested struct{}

type MsgOpenDetailPullRequestCommentRequested struct{}

type MsgOpenInlineCommentReplyRequested struct{}

type MsgToggleInlineCommentResolutionRequested struct{}

type MsgOpenLinkUnderCursorRequested struct{}

type MsgDisplayCommitChangesRequested struct{}

type MsgViewRawFileRequested struct{}

type MsgCloseRawFileTabRequested struct{}

type MsgOpenLinkUnderCursorResolved struct {
	Target          Focus
	URL             string
	LinkAvailable   bool
	OpenerAvailable bool
}

type MsgOpenPullRequestBuildRunPopupLinkRequested struct{}

type MsgOpenPullRequestBuildRunPopupLinkResolved struct {
	Target          Focus
	URL             string
	LinkAvailable   bool
	OpenerAvailable bool
}

type MsgCopySelectedDetailTextRequested struct{}

type MsgCopyReviewFilePathRequested struct{}

type MsgCopyPullRequestBranchRequested struct{}

type MsgCopyPullRequestURLRequested struct{}

type MsgOpenPullRequestInBrowserShortcutRequested struct{}

type MsgCopyPullRequestBuildRunPopupContentRequested struct{}

type MsgOpenNotificationInBrowserRequested struct{}

type MsgRefreshActiveViewRequested struct{}

type MsgRefreshNotificationsRequested struct{}

type MsgRemovePastedPullRequestRequested struct{}

type MsgExecuteSelectedActionsPopupActionRequested struct{}

type MsgSubmitSelectedActionsPopupActionRequested struct{}

type MsgRepeatActionsPopupSearch struct {
	Direction searchRepeatDirection
}

type MsgRepeatSideSearch struct {
	Focus     Focus
	Direction searchRepeatDirection
}

type MsgRepeatPullRequestSearch struct {
	Direction searchRepeatDirection
}

type MsgRepeatReviewFileTreeSearch struct {
	Direction searchRepeatDirection
}

type MsgToggleReviewTreeRowVisibility struct{}

type MsgSetAllReviewTreeFolds struct {
	Collapsed bool
}

type MsgMoveReviewSelection struct {
	Delta int
}

type MsgMoveReviewSelectionToTop struct{}

type MsgMoveReviewSelectionToBottom struct{}

type MsgMoveReviewFile struct {
	Delta int
}

type MsgMoveReviewComment struct {
	Direction reviewNavigationDirection
	Filter    reviewCommentNavigationFilter
}

type MsgSearchWordUnderCursor struct {
	Reverse bool
}

type MsgRepeatDetailSearchRequested struct {
	Direction searchRepeatDirection
}

type MsgDetailSearchWordResolved struct {
	Document       detailDocument
	ViewportHeight int
	Reverse        bool
}

type MsgToggleInlineConversationVisibility struct{}

type MsgToggleInlineConversationVisibilityResolved struct {
	Document       detailDocument
	ViewportHeight int
}

type MsgSetAllDetailFolds struct {
	Collapsed bool
}

type MsgSetAllDetailFoldsResolved struct {
	Collapsed      bool
	Document       detailDocument
	ViewportHeight int
}

func (MsgFeedbackSet) isMsg()                                  {}
func (MsgErrorReported) isMsg()                                {}
func (MsgActionsPopupActionErrorHandled) isMsg()               {}
func (MsgModalEditorOpened) isMsg()                            {}
func (MsgModalEditorLineInputRequested) isMsg()                {}
func (MsgModalEditorMultilineInputRequested) isMsg()           {}
func (MsgModalEditorClosed) isMsg()                            {}
func (MsgModalEditorSubmitRequested) isMsg()                   {}
func (MsgModalEditorSubmitFinished) isMsg()                    {}
func (MsgModalEditorExternalEditRequested) isMsg()             {}
func (MsgModalEditorExternalEditFinished) isMsg()              {}
func (MsgPullRequestBuildRunLoadRequested) isMsg()             {}
func (MsgPullRequestBuildRunJobLogLoadRequested) isMsg()       {}
func (MsgPullRequestBuildRunPopupOpened) isMsg()               {}
func (MsgPullRequestBuildRunPopupClosed) isMsg()               {}
func (MsgAdvanceDetailTab) isMsg()                             {}
func (MsgAdvancePullRequestTab) isMsg()                        {}
func (MsgOpenDetailRequested) isMsg()                          {}
func (MsgCloseDetailRequested) isMsg()                         {}
func (MsgToggleDetailWordWrapRequested) isMsg()                {}
func (MsgToggleDetailDiffSplitViewRequested) isMsg()           {}
func (MsgStartReviewFileTreeSearch) isMsg()                    {}
func (MsgSubmitReviewFileTreeSearch) isMsg()                   {}
func (MsgCancelReviewFileTreeSearch) isMsg()                   {}
func (MsgOpenPullRequestInBrowserView) isMsg()                 {}
func (MsgOpenPullRequestInPastedTabView) isMsg()               {}
func (MsgOpenPullRequestInDetailFullscreen) isMsg()            {}
func (MsgExitReviewMode) isMsg()                               {}
func (MsgToggleHelp) isMsg()                                   {}
func (MsgCloseHelp) isMsg()                                    {}
func (MsgHelpPageNavigationRequested) isMsg()                  {}
func (MsgAdjustFocusedPane) isMsg()                            {}
func (MsgLineNavigationRequested) isMsg()                      {}
func (MsgPageNavigationRequested) isMsg()                      {}
func (MsgPageNavigationResolved) isMsg()                       {}
func (MsgSideListViewportRequested) isMsg()                    {}
func (MsgDetailViewportRequested) isMsg()                      {}
func (MsgDetailViewportResolved) isMsg()                       {}
func (MsgFocusDetailRenderedLineResolved) isMsg()              {}
func (MsgDetailMotionRequested) isMsg()                        {}
func (MsgDetailYankRequested) isMsg()                          {}
func (MsgDetailMotionResolved) isMsg()                         {}
func (MsgDetailViewSyncPlanResolved) isMsg()                   {}
func (MsgOpenBrowserURLRequested) isMsg()                      {}
func (MsgOpenBrowserURLFinished) isMsg()                       {}
func (MsgClipboardWriteFinished) isMsg()                       {}
func (MsgSelectedDetailClipboardPrepared) isMsg()              {}
func (MsgPullRequestBuildRunPopupClipboardPrepared) isMsg()    {}
func (MsgOpenPullRequestByURLPromptRequested) isMsg()          {}
func (MsgReadPullRequestURLFromClipboardRequested) isMsg()     {}
func (MsgOpenPullRequestByURLSubmitRequested) isMsg()          {}
func (MsgPullRequestURLReadFromClipboard) isMsg()              {}
func (MsgOpenPullRequestCustomSearchEditorRequested) isMsg()   {}
func (MsgOpenPullRequestCommentComposerRequested) isMsg()      {}
func (MsgOpenDetailPullRequestCommentRequested) isMsg()        {}
func (MsgOpenInlineCommentReplyRequested) isMsg()              {}
func (MsgToggleInlineCommentResolutionRequested) isMsg()       {}
func (MsgOpenLinkUnderCursorRequested) isMsg()                 {}
func (MsgDisplayCommitChangesRequested) isMsg()                {}
func (MsgViewRawFileRequested) isMsg()                         {}
func (MsgCloseRawFileTabRequested) isMsg()                     {}
func (MsgOpenLinkUnderCursorResolved) isMsg()                  {}
func (MsgOpenPullRequestBuildRunPopupLinkRequested) isMsg()    {}
func (MsgOpenPullRequestBuildRunPopupLinkResolved) isMsg()     {}
func (MsgCopySelectedDetailTextRequested) isMsg()              {}
func (MsgCopyReviewFilePathRequested) isMsg()                  {}
func (MsgCopyPullRequestBranchRequested) isMsg()               {}
func (MsgCopyPullRequestURLRequested) isMsg()                  {}
func (MsgOpenPullRequestInBrowserShortcutRequested) isMsg()    {}
func (MsgCopyPullRequestBuildRunPopupContentRequested) isMsg() {}
func (MsgOpenNotificationInBrowserRequested) isMsg()           {}
func (MsgRefreshActiveViewRequested) isMsg()                   {}
func (MsgRefreshNotificationsRequested) isMsg()                {}
func (MsgRemovePastedPullRequestRequested) isMsg()             {}
func (MsgExecuteSelectedActionsPopupActionRequested) isMsg()   {}
func (MsgSubmitSelectedActionsPopupActionRequested) isMsg()    {}
func (MsgRepeatActionsPopupSearch) isMsg()                     {}
func (MsgRepeatSideSearch) isMsg()                             {}
func (MsgRepeatPullRequestSearch) isMsg()                      {}
func (MsgRepeatReviewFileTreeSearch) isMsg()                   {}
func (MsgToggleReviewTreeRowVisibility) isMsg()                {}
func (MsgSetAllReviewTreeFolds) isMsg()                        {}
func (MsgMoveReviewSelection) isMsg()                          {}
func (MsgMoveReviewSelectionToTop) isMsg()                     {}
func (MsgMoveReviewSelectionToBottom) isMsg()                  {}
func (MsgMoveReviewFile) isMsg()                               {}
func (MsgMoveReviewComment) isMsg()                            {}
func (MsgSearchWordUnderCursor) isMsg()                        {}
func (MsgRepeatDetailSearchRequested) isMsg()                  {}
func (MsgDetailSearchWordResolved) isMsg()                     {}
func (MsgToggleInlineConversationVisibility) isMsg()           {}
func (MsgToggleInlineConversationVisibilityResolved) isMsg()   {}
func (MsgSetAllDetailFolds) isMsg()                            {}
func (MsgSetAllDetailFoldsResolved) isMsg()                    {}
