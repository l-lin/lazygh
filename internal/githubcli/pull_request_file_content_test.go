package githubcli

import (
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
)

func given_fileContentResponse(content string) []byte {
	return []byte(`{"content":"` + base64.StdEncoding.EncodeToString([]byte(content)) + `","encoding":"base64"}`)
}

// given_pullRequestJSON builds the `repos/{base}/pulls/{number}` response.
// A nil headRepository renders a null head repo, the deleted-fork case.
func given_pullRequestJSON(headSHA string, headRepository *string) []byte {
	repoJSON := "null"
	if headRepository != nil {
		repoJSON = fmt.Sprintf(`{"full_name":%q}`, *headRepository)
	}
	return []byte(fmt.Sprintf(`{"head":{"sha":%q,"repo":%s}}`, headSHA, repoJSON))
}

func given_headRepository(fullName string) *string {
	return &fullName
}

func TestGetPullRequestFileContent_GivenAvailableFile_WhenFetching_ThenItReadsTheHeadCommit(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("aaa111", given_headRepository("acme/widgets"))},
		{commandContains: "contents/", stdout: given_fileContentResponse("package main\nfunc main() {}\n")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	actual, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/main.go")

	then_noError(t, actualErr)
	then_commandsAre(t, runner, []fakeCommandCall{
		{name: "gh", args: []string{"api", "repos/acme/widgets/pulls/42"}},
		{name: "gh", args: []string{"api", "repos/acme/widgets/contents/internal%2Fmain.go?ref=aaa111"}},
	})
	expected := "package main\nfunc main() {}\n"
	if actual != expected {
		t.Fatalf("expected content %q, actual %q", expected, actual)
	}
}

func TestGetPullRequestFileContent_GivenForkPullRequest_WhenFetching_ThenItReadsTheForkHeadNotTheBaseBranch(t *testing.T) {
	// The fork branch is named main, like the base branch. The base
	// repository must never serve the content: the adapter reads the fork
	// repository at the head SHA.
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("bbb222", given_headRepository("fork/widgets"))},
		{commandContains: "contents/", stdout: given_fileContentResponse("fork content")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	actual, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "main.go")

	then_noError(t, actualErr)
	then_commandsAre(t, runner, []fakeCommandCall{
		{name: "gh", args: []string{"api", "repos/acme/widgets/pulls/42"}},
		{name: "gh", args: []string{"api", "repos/fork/widgets/contents/main.go?ref=bbb222"}},
	})
	expected := "fork content"
	if actual != expected {
		t.Fatalf("expected content %q, actual %q", expected, actual)
	}
}

func TestGetPullRequestFileContent_GivenTwoOpenings_WhenTheHeadMoved_ThenEachReadsItsOwnOID(t *testing.T) {
	// Two openings of the same path resolve the head twice. No cache may
	// collapse them into one request or reuse the first OID.
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("aaa111", given_headRepository("acme/widgets"))},
		{commandContains: "contents/a.go", stdout: given_fileContentResponse("first")},
		{commandContains: "pulls/", stdout: given_pullRequestJSON("ccc333", given_headRepository("acme/widgets"))},
		{commandContains: "contents/a.go", stdout: given_fileContentResponse("second")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	actualFirst, actualErrFirst := subject.GetPullRequestFileContent("acme/widgets", 42, "a.go")
	then_noError(t, actualErrFirst)
	actualSecond, actualErrSecond := subject.GetPullRequestFileContent("acme/widgets", 42, "a.go")
	then_noError(t, actualErrSecond)

	expected := []string{"first", "second"}
	if actualFirst != expected[0] || actualSecond != expected[1] {
		t.Fatalf("expected contents %q and %q, actual %q and %q", expected[0], expected[1], actualFirst, actualSecond)
	}
	then_commandsAre(t, runner, []fakeCommandCall{
		{name: "gh", args: []string{"api", "repos/acme/widgets/pulls/42"}},
		{name: "gh", args: []string{"api", "repos/acme/widgets/contents/a.go?ref=aaa111"}},
		{name: "gh", args: []string{"api", "repos/acme/widgets/pulls/42"}},
		{name: "gh", args: []string{"api", "repos/acme/widgets/contents/a.go?ref=ccc333"}},
	})
}

func TestGetPullRequestFileContent_GivenMissingRepository_WhenFetching_ThenItReturnsIdentityError(t *testing.T) {
	runner := &fakeRunner{}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("  ", 42, "internal/main.go")

	if !errors.Is(actualErr, ErrMissingPullRequestIdentity) {
		t.Fatalf("expected error %v, actual %v", ErrMissingPullRequestIdentity, actualErr)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("expected no commands, actual %d", len(runner.calls))
	}
}

func TestGetPullRequestFileContent_GivenEmptyFilePath_WhenFetching_ThenItReturnsIdentityError(t *testing.T) {
	runner := &fakeRunner{}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "  ")

	if !errors.Is(actualErr, ErrMissingPullRequestIdentity) {
		t.Fatalf("expected error %v, actual %v", ErrMissingPullRequestIdentity, actualErr)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("expected no commands, actual %d", len(runner.calls))
	}
}

func TestGetPullRequestFileContent_GivenFilePathWithSpaces_WhenFetching_ThenItEscapesThePath(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("aaa111", given_headRepository("acme/widgets"))},
		{commandContains: "contents/", stdout: given_fileContentResponse("spaced")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "dir with space.go")

	then_noError(t, actualErr)
	then_commandsAre(t, runner, []fakeCommandCall{
		{name: "gh", args: []string{"api", "repos/acme/widgets/pulls/42"}},
		{name: "gh", args: []string{"api", "repos/acme/widgets/contents/dir%20with%20space.go?ref=aaa111"}},
	})
}

func TestGetPullRequestFileContent_GivenDeletedHeadRepository_WhenFetching_ThenItReturnsNotAvailableWithoutASecondRequest(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("aaa111", nil)},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/main.go")

	if !errors.Is(actualErr, ErrPullRequestFileNotAvailable) {
		t.Fatalf("expected error %v, actual %v", ErrPullRequestFileNotAvailable, actualErr)
	}
	expected := 1
	if len(runner.calls) != expected {
		t.Fatalf("expected %d command, actual %d", expected, len(runner.calls))
	}
}

func TestGetPullRequestFileContent_GivenBlankHeadSHA_WhenFetching_ThenItReturnsInvalidResponseWithoutASecondRequest(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("   ", given_headRepository("acme/widgets"))},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/main.go")

	if !errors.Is(actualErr, ErrInvalidPullRequestFileContentResponse) {
		t.Fatalf("expected error %v, actual %v", ErrInvalidPullRequestFileContentResponse, actualErr)
	}
	expected := 1
	if len(runner.calls) != expected {
		t.Fatalf("expected %d command, actual %d", expected, len(runner.calls))
	}
}

func TestGetPullRequestFileContent_GivenMalformedHeadRepository_WhenFetching_ThenItReturnsInvalidResponse(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("aaa111", given_headRepository("not-a-repo"))},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/main.go")

	if !errors.Is(actualErr, ErrInvalidPullRequestFileContentResponse) {
		t.Fatalf("expected error %v, actual %v", ErrInvalidPullRequestFileContentResponse, actualErr)
	}
	expected := 1
	if len(runner.calls) != expected {
		t.Fatalf("expected %d command, actual %d", expected, len(runner.calls))
	}
}

func TestGetPullRequestFileContent_GivenMissingPullRequest_WhenFetching_ThenItReturnsNotAvailable(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stderr: []byte("gh: Not Found (HTTP 404)\n"), err: errors.New("exit status 1")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/main.go")

	if !errors.Is(actualErr, ErrPullRequestFileNotAvailable) {
		t.Fatalf("expected error %v, actual %v", ErrPullRequestFileNotAvailable, actualErr)
	}
}

func TestGetPullRequestFileContent_GivenDeletedFile_WhenFetching_ThenItReturnsNotAvailableError(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("aaa111", given_headRepository("acme/widgets"))},
		{commandContains: "contents/", stderr: []byte("gh: Not Found (HTTP 404)\n"), err: errors.New("exit status 1")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/gone.go")

	if !errors.Is(actualErr, ErrPullRequestFileNotAvailable) {
		t.Fatalf("expected error %v, actual %v", ErrPullRequestFileNotAvailable, actualErr)
	}
}

func TestGetPullRequestFileContent_GivenNon404Failure_WhenFetching_ThenItKeepsTheTransportError(t *testing.T) {
	// Text that contains "not found" without HTTP 404 is an authentication
	// or transport failure. It must not map to ErrPullRequestFileNotAvailable.
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("aaa111", given_headRepository("acme/widgets"))},
		{commandContains: "contents/", stderr: []byte("gh: resource not found for user\n"), err: errors.New("exit status 1")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/main.go")

	if actualErr == nil {
		t.Fatal("expected error, actual nil")
	}
	if errors.Is(actualErr, ErrPullRequestFileNotAvailable) {
		t.Fatalf("expected the transport error kept, actual %v", actualErr)
	}
}

func TestGetPullRequestFileContent_GivenEmptyFile_WhenFetching_ThenItReturnsEmptyContent(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("aaa111", given_headRepository("acme/widgets"))},
		{commandContains: "contents/", stdout: given_fileContentResponse("")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	actual, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "empty.go")

	then_noError(t, actualErr)
	expected := ""
	if actual != expected {
		t.Fatalf("expected content %q, actual %q", expected, actual)
	}
}

func TestGetPullRequestFileContent_GivenInvalidContentResponse_WhenFetching_ThenItReturnsError(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pulls/", stdout: given_pullRequestJSON("aaa111", given_headRepository("acme/widgets"))},
		{commandContains: "contents/", stdout: []byte(`{"content":"###","encoding":"base64"}`)},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/main.go")

	if !errors.Is(actualErr, ErrInvalidPullRequestFileContentResponse) {
		t.Fatalf("expected error %v, actual %v", ErrInvalidPullRequestFileContentResponse, actualErr)
	}
}
