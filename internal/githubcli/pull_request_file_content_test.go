package githubcli

import (
	"encoding/base64"
	"errors"
	"testing"
)

func given_fileContentResponse(content string) []byte {
	return []byte(`{"content":"` + base64.StdEncoding.EncodeToString([]byte(content)) + `","encoding":"base64"}`)
}

func TestGetPullRequestFileContent_GivenAvailableFile_WhenFetching_ThenItReturnsDecodedContent(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pr view", stdout: []byte(`{"headRefName":"feature"}`)},
		{commandContains: "contents/", stdout: given_fileContentResponse("package main\nfunc main() {}\n")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	actual, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/main.go")

	then_noError(t, actualErr)
	then_commandsAre(t, runner, []fakeCommandCall{
		{name: "gh", args: []string{"pr", "view", "42", "-R", "acme/widgets", "--json", "headRefName"}},
		{name: "gh", args: []string{"api", "repos/acme/widgets/contents/internal%2Fmain.go?ref=feature"}},
	})
	expected := "package main\nfunc main() {}\n"
	if actual != expected {
		t.Fatalf("expected content %q, actual %q", expected, actual)
	}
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

func TestGetPullRequestFileContent_GivenDeletedFile_WhenFetching_ThenItReturnsNotAvailableError(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pr view", stdout: []byte(`{"headRefName":"feature"}`)},
		{commandContains: "contents/", stderr: []byte("gh: Not Found (HTTP 404)\n"), err: errors.New("exit status 1")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/gone.go")

	if !errors.Is(actualErr, ErrPullRequestFileNotAvailable) {
		t.Fatalf("expected error %v, actual %v", ErrPullRequestFileNotAvailable, actualErr)
	}
}

func TestGetPullRequestFileContent_GivenSamePullRequestTwice_WhenFetchingOtherFile_ThenItReusesCachedHeadRef(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pr view", stdout: []byte(`{"headRefName":"feature"}`)},
		{commandContains: "contents/a.go", stdout: given_fileContentResponse("a")},
		{commandContains: "contents/b.go", stdout: given_fileContentResponse("b")},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	actualA, actualErrA := subject.GetPullRequestFileContent("acme/widgets", 42, "a.go")
	then_noError(t, actualErrA)
	actualB, actualErrB := subject.GetPullRequestFileContent("acme/widgets", 42, "b.go")
	then_noError(t, actualErrB)

	if actualA != "a" || actualB != "b" {
		t.Fatalf("expected contents %q and %q, actual %q and %q", "a", "b", actualA, actualB)
	}
	headRefCalls := 0
	for _, call := range runner.calls {
		if len(call.args) > 1 && call.args[1] == "view" {
			headRefCalls++
		}
	}
	expected := 1
	if headRefCalls != expected {
		t.Fatalf("expected %d headRefName calls, actual %d", expected, headRefCalls)
	}
}

func TestGetPullRequestFileContent_GivenInvalidHeadRefResponse_WhenFetching_ThenItReturnsError(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pr view", stdout: []byte(`{}`)},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/main.go")

	if actualErr == nil {
		t.Fatalf("expected error, actual nil")
	}
}

func TestGetPullRequestFileContent_GivenInvalidContentResponse_WhenFetching_ThenItReturnsError(t *testing.T) {
	runner := &fakeRunner{responses: []fakeCommandResponse{
		{commandContains: "pr view", stdout: []byte(`{"headRefName":"feature"}`)},
		{commandContains: "contents/", stdout: []byte(`{"content":"###","encoding":"base64"}`)},
	}}
	subject := NewPullRequestDetailServiceWithRunner(runner)

	_, actualErr := subject.GetPullRequestFileContent("acme/widgets", 42, "internal/main.go")

	if actualErr == nil {
		t.Fatalf("expected error, actual nil")
	}
}
