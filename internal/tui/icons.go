package tui

import (
	"path"
	"strings"
)

const (
	iconPullRequest        = ""
	iconPullRequestDraft   = ""
	iconDescription        = ""
	iconComment            = ""
	iconActivityRule       = "─"
	iconCommit             = ""
	iconChanges            = ""
	iconUser               = ""
	iconReviewRequest      = ""
	iconLabel              = "󰓼"
	iconChecks             = "󰄬"
	iconApproval           = ""
	iconFile               = ""
	iconRawFileTab         = ""
	iconDirectory          = ""
	iconCommentCount       = ""
	iconTeamOwnership      = "󱄭"
	iconReview             = ""
	iconCopy               = "󰆏"
	iconOpenBrowser        = ""
	iconLink               = ""
	iconRefresh            = ""
	iconReviewDismissed    = ""
	iconReviewApprove      = "󰆀"
	iconReviewComment      = "󰆂"
	iconRequestChanges     = "󰅾"
	iconPullRequestComment = "󰆆"
	iconEdit               = ""
	iconDelete             = ""
	iconBuild              = ""
	iconAddReaction        = "󰞅"
	iconTheme              = "󰸌"
	iconSearch             = ""
	iconMetadata           = "󰋽"
	iconChapter            = "󰭤"
	iconStatusSuccess      = ""
	iconStatusFailure      = ""
	iconStatusPending      = "󰦖"
	iconStatusMuted        = "•"
	iconTimelineNode       = "●"
	iconChevronExpanded    = ""
	iconChevronCollapsed   = ""
	iconWarning            = "󰅚"
	iconUnavailable        = "󰌑"
	iconMarkdownLink       = "󰌹"
	iconMarkdownImage      = ""
	iconCheckboxUnchecked  = "󰄱"
	iconCheckboxChecked    = "󰱒"

	iconNotificationPullRequest = iconPullRequest
	iconNotificationIssue       = ""
	iconNotificationRelease     = ""
	iconNotificationUnread      = "●"
	iconNotificationRead        = "○"
	iconPullRequestUnread       = iconNotificationUnread

	iconFileGo         = ""
	iconFileRuby       = ""
	iconFileMarkdown   = ""
	iconFileMakefile   = ""
	iconFileDocker     = "󰡨"
	iconFileYAML       = ""
	iconFileJSON       = ""
	iconFileTOML       = ""
	iconFileXML        = "󰗀"
	iconFileHTML       = ""
	iconFileCSS        = ""
	iconFileJavaScript = ""
	iconFileTypeScript = ""
	iconFileTSX        = ""
	iconFileShell      = ""
	iconFileSQL        = ""
	iconFileProto      = "󱘖"
	iconFileImage      = ""
	iconFileSVG        = "󰜡"
	iconFileKotlin     = "󱈙"
	iconFileJava       = ""
	iconFileLocation   = iconFile
)

const (
	detailDescriptionIcon           = iconDescription
	detailCommentsIcon              = iconComment + " "
	detailCommitsIcon               = iconCommit
	detailChangesIcon               = iconChanges
	pullRequestIcon                 = iconPullRequest
	draftPullRequestIcon            = iconPullRequestDraft
	detailAuthorIcon                = iconUser
	detailReviewRequestsIcon        = iconReviewRequest
	detailLabelIcon                 = iconLabel
	detailStatusIcon                = iconPullRequest
	detailChecksIcon                = iconChecks
	detailApprovalIcon              = iconApproval
	detailInlineCommentLocationIcon = iconFileLocation
	detailCommitTimelineDot         = iconTimelineNode

	reviewDiffHeaderPathIcon    = iconFileLocation
	reviewDiffDirectoryIcon     = iconDirectory
	reviewDiffTeamOwnershipIcon = iconTeamOwnership

	reviewModeMetadataIcon = iconMetadata
	reviewModeChapterIcon  = iconChapter

	browserDetailExpandedChevron  = iconChevronExpanded
	browserDetailCollapsedChevron = iconChevronCollapsed

	pullRequestOverviewSuccessIcon         = iconStatusSuccess
	pullRequestOverviewFailureIcon         = iconStatusFailure
	pullRequestOverviewPendingIcon         = iconStatusPending
	pullRequestOverviewMutedIcon           = iconStatusMuted
	pullRequestOverviewReRequestReviewIcon = iconReviewRequest

	actionsPopupStartReviewIcon              = iconReview
	actionsPopupCancelPendingReviewIcon      = iconDelete
	actionsPopupYankPullRequestURLIcon       = iconCopy
	actionsPopupOpenPullRequestBrowserIcon   = iconOpenBrowser
	actionsPopupOpenPullRequestByURLIcon     = iconPullRequest
	actionsPopupOpenLinkIcon                 = iconLink
	actionsPopupDisplayCommitChangesIcon     = iconChanges
	actionsPopupViewRawFileIcon              = iconFile
	actionsPopupCloseRawFileTabIcon          = iconDelete
	actionsPopupWordWrapIcon                 = iconDescription
	actionsPopupSplitDiffViewIcon            = iconChanges
	actionsPopupRefreshPullRequestIcon       = iconRefresh
	actionsPopupReviewApproveIcon            = iconReviewApprove
	actionsPopupReviewCommentIcon            = iconReviewComment
	actionsPopupReviewRequestChangesIcon     = iconRequestChanges
	actionsPopupReRequestReviewIcon          = iconReviewRequest
	actionsPopupCommentOnPullRequestIcon     = iconPullRequestComment
	actionsPopupEditPullRequestIcon          = iconEdit
	actionsPopupClosePullRequestIcon         = iconDelete
	actionsPopupReopenPullRequestIcon        = iconRefresh
	actionsPopupDeleteInlineCommentIcon      = iconDelete
	actionsPopupMarkNotificationReadIcon     = iconStatusSuccess
	actionsPopupMarkNotificationDoneIcon     = iconDelete
	actionsPopupMarkAllNotificationsReadIcon = iconStatusSuccess
	actionsPopupMarkAllNotificationsDoneIcon = iconDelete
	actionsPopupOpenNotificationBrowserIcon  = iconOpenBrowser
	actionsPopupResolveInlineCommentIcon     = iconChecks
	actionsPopupBuildRunIcon                 = iconBuild
	actionsPopupBuildRunLogsIcon             = iconBuild
	actionsPopupRecentErrorsIcon             = iconWarning
	actionsPopupAddReactionIcon              = iconAddReaction
	actionsPopupRemoveReactionIcon           = iconDelete
	actionsPopupChangeThemeIcon              = iconTheme
	actionsPopupCustomSearchIcon             = iconSearch
	actionsPopupReviewStoryIcon              = iconReview

	reviewDiffTreeCommentCountIcon = iconCommentCount
)

var iconFileByName = map[string]string{
	"go.mod":     iconFileGo,
	"go.sum":     iconFileGo,
	"Gemfile":    iconFileRuby,
	"Rakefile":   iconFileRuby,
	"README":     iconFileMarkdown,
	"README.md":  iconFileMarkdown,
	"Makefile":   iconFileMakefile,
	"Dockerfile": iconFileDocker,
}

var iconFileByExtension = map[string]string{
	".go":     iconFileGo,
	".rb":     iconFileRuby,
	".md":     iconFileMarkdown,
	".yaml":   iconFileYAML,
	".yml":    iconFileYAML,
	".json":   iconFileJSON,
	".toml":   iconFileTOML,
	".xml":    iconFileXML,
	".html":   iconFileHTML,
	".css":    iconFileCSS,
	".js":     iconFileJavaScript,
	".ts":     iconFileTypeScript,
	".tsx":    iconFileTSX,
	".jsx":    iconFileTSX,
	".sh":     iconFileShell,
	".bash":   iconFileShell,
	".zsh":    iconFileShell,
	".sql":    iconFileSQL,
	".proto":  iconFileProto,
	".png":    iconFileImage,
	".jpg":    iconFileImage,
	".jpeg":   iconFileImage,
	".gif":    iconFileImage,
	".svg":    iconFileSVG,
	".kt":     iconFileKotlin,
	".java":   iconFileJava,
	".docker": iconFileDocker,
}

func iconFileForPath(filePath string) string {
	trimmedPath := strings.TrimSpace(strings.TrimSuffix(filePath, "/"))
	if trimmedPath == "" {
		return iconFile
	}

	baseName := path.Base(trimmedPath)
	if icon, ok := iconFileByName[baseName]; ok {
		return icon
	}
	if icon, ok := iconFileByExtension[strings.ToLower(path.Ext(baseName))]; ok {
		return icon
	}
	return iconFile
}
