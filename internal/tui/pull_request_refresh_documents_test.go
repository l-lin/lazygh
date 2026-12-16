package tui

import (
	"testing"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

func TestUpdate_GivenCachedActivities_WhenAnotherPRRefreshes_ThenOnlyItsDocumentsExpire(t *testing.T) {
	summary := githubdomain.PullRequest{Repository: githubdomain.RepositoryRef{NameWithOwner: "acme/widgets"}, Number: 43}
	for name, msg := range map[string]Msg{
		"detail progress": MsgPullRequestDetailProgress{Summary: summary},
		"diff progress":   MsgPullRequestDiffProgress{Summary: summary},
		"detail loaded":   MsgPullRequestDetailLoaded{Summary: summary},
		"diff loaded":     MsgPullRequestDiffLoaded{Summary: summary},
		"detail hydrated": MsgPullRequestDetailCacheHydrated{Summary: summary},
	} {
		t.Run(name, func(t *testing.T) {
			subject := NewProgramWithModel(given_model())
			visible := pullRequestDetailDocumentCacheKey{pullRequestKey: "acme/widgets#42", tab: CommentsDetailTab, width: 80}
			refreshed := visible
			refreshed.pullRequestKey = "acme/widgets#43"
			for _, key := range []pullRequestDetailDocumentCacheKey{visible, refreshed} {
				subject.cachePullRequestConversationDocument(key, browserConversationDocument{text: "cached"})
				subject.cachePullRequestDetailDocument(key, detailDocument{})
				key.tab = ChangesDetailTab
				subject.cachePullRequestChangesRenderedRows(key, []reviewDiffRenderedRow{{}})
			}

			Update(subject, msg)

			for key, expected := range map[pullRequestDetailDocumentCacheKey]bool{visible: true, refreshed: false} {
				if _, actual := subject.pullRequestConversationDocumentForKey(key); actual != expected {
					t.Errorf("%s conversation cached: expected %t, actual %t", key.pullRequestKey, expected, actual)
				}
				if _, actual := subject.pullRequestDetailDocumentForKey(key); actual != expected {
					t.Errorf("%s detail cached: expected %t, actual %t", key.pullRequestKey, expected, actual)
				}
				key.tab = ChangesDetailTab
				if _, actual := subject.pullRequestChangesRenderedRowsForKey(key); actual != expected {
					t.Errorf("%s rows cached: expected %t, actual %t", key.pullRequestKey, expected, actual)
				}
			}
		})
	}
}
