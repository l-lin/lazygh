package tui

import (
	"time"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

type MsgConnectedUserLoaded struct {
	User githubdomain.ConnectedUser
	Err  error
}

type MsgPullRequestsLoaded struct {
	scheduledCheck          *scheduledRefreshCheck
	Tab                     PullRequestTab
	PullRequests            []githubdomain.PullRequest
	Err                     error
	Generation              uint64
	Source                  pullRequestLoadSource
	ScheduledRefreshBatchID uint64
}

type MsgNotificationsLoaded struct {
	Notifications         []githubdomain.Notification
	Err                   error
	StatusLineOperationID uint64
}

type MsgPullRequestDetailProgress struct {
	Summary githubdomain.PullRequest
	Detail  githubdomain.PullRequestDetail
}

type MsgPullRequestDiffProgress struct {
	Summary githubdomain.PullRequest
	RawDiff githubdomain.PullRequestDiff
}

func (MsgPullRequestDetailProgress) isMsg() {}
func (MsgPullRequestDiffProgress) isMsg()   {}

type MsgPullRequestDetailLoaded struct {
	Summary                 githubdomain.PullRequest
	Detail                  githubdomain.PullRequestDetail
	Err                     error
	PendingReviewState      pendingPullRequestReviewState
	PendingReviewStateKnown bool
	ScheduledRefreshBatchID uint64
}

type MsgPullRequestDiffLoaded struct {
	Summary                 githubdomain.PullRequest
	RawDiff                 githubdomain.PullRequestDiff
	Err                     error
	ScheduledRefreshBatchID uint64
}

type MsgCommitDiffLoaded struct {
	PullRequestKey string
	CommitOID      string
	Diff           githubdomain.CommitDiff
	Err            error
}

type MsgRawFileLoaded struct {
	PullRequestKey string
	FilePath       string
	LoadID         rawFileLoadID
	Content        string
	Err            error
}

type MsgIssueDetailLoaded struct {
	Repository string
	Number     int
	Detail     githubdomain.IssueDetail
	Err        error
}

type MsgReleaseDetailLoaded struct {
	Repository string
	ID         int
	Detail     githubdomain.ReleaseDetail
	Err        error
}

type MsgCurrentDetailImageHTMLLoaded struct {
	Source       detailImageHTMLSource
	RenderedHTML string
	Err          error
}

type MsgCurrentDetailImageLoaded struct {
	ImageURL string
	Image    loadedDetailImage
	Err      error
}

type MsgLoadingSpinnerTick struct{}

type MsgTransientErrorPopupExpired struct {
	Generation uint64
}

type MsgCommandActivity struct {
	Activity githubdomain.CommandActivity
}

func (MsgCommandActivity) isMsg() {}

type MsgGHCommandStarted struct {
	Command   string
	StartedAt time.Time
}

func (MsgConnectedUserLoaded) isMsg()          {}
func (MsgPullRequestsLoaded) isMsg()           {}
func (MsgNotificationsLoaded) isMsg()          {}
func (MsgPullRequestDetailLoaded) isMsg()      {}
func (MsgPullRequestDiffLoaded) isMsg()        {}
func (MsgCommitDiffLoaded) isMsg()             {}
func (MsgRawFileLoaded) isMsg()                {}
func (MsgIssueDetailLoaded) isMsg()            {}
func (MsgReleaseDetailLoaded) isMsg()          {}
func (MsgCurrentDetailImageHTMLLoaded) isMsg() {}
func (MsgCurrentDetailImageLoaded) isMsg()     {}
func (MsgLoadingSpinnerTick) isMsg()           {}
func (MsgTransientErrorPopupExpired) isMsg()   {}
func (MsgGHCommandStarted) isMsg()             {}
