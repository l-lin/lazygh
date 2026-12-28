package tui

import (
	"strings"
	"testing"

	githubdomain "github.com/l-lin/lazygh/internal/github"
)

func given_conversationDocumentWithSections(sections ...browserDetailSection) browserConversationDocument {
	return buildBrowserConversationDocument(sections)
}

func given_commentSection(body string) browserDetailSection {
	comment := githubdomain.PullRequestComment{Body: body}
	return browserDetailSection{header: "Comment header", body: body, comment: &comment}
}

func given_commitSection() browserDetailSection {
	commit := githubdomain.PullRequestCommit{OID: "abc123", MessageHeadline: "Commit headline"}
	return browserDetailSection{header: "Commit header", commit: &commit}
}

func given_reviewSection(body string) browserDetailSection {
	review := githubdomain.PullRequestReview{Body: body, State: "APPROVED"}
	return browserDetailSection{header: "Review header", body: body, review: &review}
}

func given_inlineThreadSection(id string, resolved bool) browserDetailSection {
	thread := githubdomain.ReviewThread{ID: id, IsResolved: resolved}
	return browserDetailSection{header: "Thread header " + id, body: "Thread body " + id, inlineThread: &thread}
}

func TestBrowserConversationCommentNavigationTarget_GivenCommitAndBodylessReviewSections_WhenMovingForward_ThenItSkipsThem(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_commentSection("First comment"),
		given_commitSection(),
		given_reviewSection("   "),
		given_commentSection("Second comment"),
	)
	firstCommentHeader := document.sectionHeaderLines[0].headerFocusLine
	secondCommentHeader := document.sectionHeaderLines[3].headerFocusLine

	actual, actualFound := browserConversationCommentNavigationTarget(document, firstCommentHeader, reviewNavigationForward, reviewCommentNavigationFilterAll)

	expected := secondCommentHeader
	if !actualFound || actual != expected {
		t.Fatalf("expected forward target %d from comment sections, actual %d (found %v)", expected, actual, actualFound)
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenCommitAndBodylessReviewSections_WhenMovingBackward_ThenItSkipsThem(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_commentSection("First comment"),
		given_commitSection(),
		given_reviewSection("   "),
		given_commentSection("Second comment"),
	)
	firstCommentHeader := document.sectionHeaderLines[0].headerFocusLine
	secondCommentHeader := document.sectionHeaderLines[3].headerFocusLine

	actual, actualFound := browserConversationCommentNavigationTarget(document, secondCommentHeader, reviewNavigationBackward, reviewCommentNavigationFilterAll)

	expected := firstCommentHeader
	if !actualFound || actual != expected {
		t.Fatalf("expected backward target %d from comment sections, actual %d (found %v)", expected, actual, actualFound)
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenCursorOnCommentHeader_WhenMovingForward_ThenItLandsOnTheNextCommentHeader(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_commentSection("First comment"),
		given_commentSection("Second comment"),
	)

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[0].headerFocusLine, reviewNavigationForward, reviewCommentNavigationFilterAll)

	expected := document.sectionHeaderLines[1].headerFocusLine
	if !actualFound || actual != expected {
		t.Fatalf("expected forward target %d, actual %d (found %v)", expected, actual, actualFound)
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenCursorInsideCommentBody_WhenMovingBackward_ThenItLandsOnTheCurrentCommentHeader(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_commentSection("First comment"),
		given_commentSection("Second comment body line one\nSecond comment body line two"),
	)
	// Document lines are positions in lineMap, not bodyLine indexes.
	documentLine := -1
	for index, entry := range document.lineMap {
		if entry.inBody && entry.sectionIndex == 1 {
			documentLine = index
			break
		}
	}
	if documentLine < 0 {
		t.Fatal("expected a body line in the second comment section")
	}

	actual, actualFound := browserConversationCommentNavigationTarget(document, documentLine, reviewNavigationBackward, reviewCommentNavigationFilterAll)

	expected := document.sectionHeaderLines[1].headerFocusLine
	if !actualFound || actual != expected {
		t.Fatalf("expected backward target %d from the comment body, actual %d (found %v)", expected, actual, actualFound)
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenNoCommentBelow_WhenMovingForward_ThenItReportsNoTarget(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_commentSection("First comment"),
		given_commitSection(),
	)

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[0].headerFocusLine, reviewNavigationForward, reviewCommentNavigationFilterAll)

	if actualFound {
		t.Fatalf("expected no forward target after the last comment, actual %d", actual)
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenNoCommentAbove_WhenMovingBackward_ThenItReportsNoTarget(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_commitSection(),
		given_commentSection("First comment"),
	)

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[1].headerFocusLine, reviewNavigationBackward, reviewCommentNavigationFilterAll)

	if actualFound {
		t.Fatalf("expected no backward target before the first comment, actual %d", actual)
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenCollapsedCommentSection_WhenMovingForward_ThenItStillResolvesTheHeader(t *testing.T) {
	section := given_commentSection("Collapsed comment body")
	section.collapsed = true
	document := given_conversationDocumentWithSections(
		section,
		given_commentSection("Second comment"),
	)

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[0].headerFocusLine, reviewNavigationForward, reviewCommentNavigationFilterAll)

	expected := document.sectionHeaderLines[1].headerFocusLine
	if !actualFound || actual != expected {
		t.Fatalf("expected forward target %d past the collapsed section, actual %d (found %v)", expected, actual, actualFound)
	}
}

func TestBrowserConversationSectionIsCommentTarget_GivenSectionKinds_ThenOnlyCommentSectionsCount(t *testing.T) {
	inlineThread := githubdomain.ReviewThread{}
	inlineComment := githubdomain.PullRequestInlineComment{}

	cases := []struct {
		name     string
		section  browserDetailSection
		expected bool
	}{
		{name: "issue comment", section: given_commentSection("Body"), expected: true},
		{name: "review with body", section: given_reviewSection("Review body"), expected: true},
		{name: "review without body", section: given_reviewSection(""), expected: false},
		{name: "commit", section: given_commitSection(), expected: false},
		{name: "inline thread", section: browserDetailSection{header: "Thread", inlineThread: &inlineThread}, expected: true},
		{name: "inline comment", section: browserDetailSection{header: "Inline", inlineComment: &inlineComment}, expected: true},
		{name: "section without content", section: browserDetailSection{header: "Plain"}, expected: false},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := browserConversationSectionIsCommentTarget(testCase.section)
			if actual != testCase.expected {
				t.Fatalf("expected comment target %v for %s, actual %v", testCase.expected, testCase.name, actual)
			}
		})
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenInlineThreadSections_WhenMovingForward_ThenItLandsOnThreadHeaders(t *testing.T) {
	thread := githubdomain.ReviewThread{}
	document := given_conversationDocumentWithSections(
		given_commentSection("First comment"),
		browserDetailSection{header: strings.Repeat("Thread header ", 3), body: "Thread body", inlineThread: &thread, headerFocusOffset: 1},
		given_commitSection(),
	)

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[0].headerFocusLine, reviewNavigationForward, reviewCommentNavigationFilterAll)

	expected := document.sectionHeaderLines[1].headerFocusLine
	if !actualFound || actual != expected {
		t.Fatalf("expected forward target %d, actual %d (found %v)", expected, actual, actualFound)
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenResolvedAndUnresolvedThreads_WhenMovingForwardWithUnresolvedFilter_ThenItSkipsTheResolvedThread(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_commentSection("First comment"),
		given_inlineThreadSection("thread-resolved", true),
		given_inlineThreadSection("thread-unresolved", false),
	)

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[0].headerFocusLine, reviewNavigationForward, reviewCommentNavigationFilterUnresolvedOnly)

	expected := document.sectionHeaderLines[2].headerFocusLine
	if !actualFound || actual != expected {
		t.Fatalf("expected forward target %d past the resolved thread, actual %d (found %v)", expected, actual, actualFound)
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenOnlyResolvedThreads_WhenMovingWithUnresolvedFilter_ThenItReportsNoTarget(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_commentSection("First comment"),
		given_inlineThreadSection("thread-resolved", true),
	)

	_, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[0].headerFocusLine, reviewNavigationForward, reviewCommentNavigationFilterUnresolvedOnly)

	if actualFound {
		t.Fatal("expected no unresolved thread target, actual a target")
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenUnresolvedThreads_WhenMovingBackwardWithUnresolvedFilter_ThenItLandsOnTheNearestUnresolvedThread(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_inlineThreadSection("thread-unresolved-old", false),
		given_inlineThreadSection("thread-resolved", true),
		given_inlineThreadSection("thread-unresolved-new", false),
	)

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[2].headerFocusLine, reviewNavigationBackward, reviewCommentNavigationFilterUnresolvedOnly)

	expected := document.sectionHeaderLines[0].headerFocusLine
	if !actualFound || actual != expected {
		t.Fatalf("expected backward target %d past the resolved thread, actual %d (found %v)", expected, actual, actualFound)
	}
}
