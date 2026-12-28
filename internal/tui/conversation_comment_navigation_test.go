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

func TestBrowserConversationCommentNavigationTarget_GivenCommitAndBodylessReviewSections_WhenMovingForward_ThenItSkipsThem(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_commentSection("First comment"),
		given_commitSection(),
		given_reviewSection("   "),
		given_commentSection("Second comment"),
	)
	firstCommentHeader := document.sectionHeaderLines[0].headerFocusLine
	secondCommentHeader := document.sectionHeaderLines[3].headerFocusLine

	actual, actualFound := browserConversationCommentNavigationTarget(document, firstCommentHeader, reviewNavigationForward)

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

	actual, actualFound := browserConversationCommentNavigationTarget(document, secondCommentHeader, reviewNavigationBackward)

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

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[0].headerFocusLine, reviewNavigationForward)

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

	actual, actualFound := browserConversationCommentNavigationTarget(document, documentLine, reviewNavigationBackward)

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

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[0].headerFocusLine, reviewNavigationForward)

	if actualFound {
		t.Fatalf("expected no forward target after the last comment, actual %d", actual)
	}
}

func TestBrowserConversationCommentNavigationTarget_GivenNoCommentAbove_WhenMovingBackward_ThenItReportsNoTarget(t *testing.T) {
	document := given_conversationDocumentWithSections(
		given_commitSection(),
		given_commentSection("First comment"),
	)

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[1].headerFocusLine, reviewNavigationBackward)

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

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[0].headerFocusLine, reviewNavigationForward)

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

	actual, actualFound := browserConversationCommentNavigationTarget(document, document.sectionHeaderLines[0].headerFocusLine, reviewNavigationForward)

	expected := document.sectionHeaderLines[1].headerFocusLine
	if !actualFound || actual != expected {
		t.Fatalf("expected forward target %d, actual %d (found %v)", expected, actual, actualFound)
	}
}
