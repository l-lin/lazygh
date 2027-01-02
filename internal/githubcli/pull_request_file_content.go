package githubcli

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ErrPullRequestFileNotAvailable marks files the contents API cannot serve,
// such as files deleted at the PR head (HTTP 404).
var ErrPullRequestFileNotAvailable = errors.New("pull request file not available")

var ErrInvalidPullRequestFileContentResponse = errors.New("invalid pull request file content response")

// pullRequestFileRevision names the exact snapshot a raw file load reads:
// the head repository and the head commit of one pull request. A branch name
// is not a revision: a fork branch can share its name with the base branch.
type pullRequestFileRevision struct {
	repository string
	oid        string
}

// pullRequestFileRevision resolves the head repository and head commit OID
// of a pull request. The result is never cached: the cached diff revision
// can move while a tab is open, and a fork head can change branch names.
func (client *PullRequestDetailService) pullRequestFileRevision(repository string, number int) (pullRequestFileRevision, error) {
	result, err := client.doREST(RESTRequest{Path: fmt.Sprintf("repos/%s/pulls/%d", repository, number)})
	if err != nil {
		if isPullRequestFileNotFound(err) {
			return pullRequestFileRevision{}, fmt.Errorf("%w: pull request %d in %s", ErrPullRequestFileNotAvailable, number, repository)
		}
		return pullRequestFileRevision{}, err
	}

	var response struct {
		Head struct {
			SHA  string `json:"sha"`
			Repo *struct {
				FullName string `json:"full_name"`
			} `json:"repo"`
		} `json:"head"`
	}
	if err := decodeEndpointJSONResponse(result.Stdout, &response, ErrInvalidPullRequestFileContentResponse); err != nil {
		return pullRequestFileRevision{}, err
	}

	sha := strings.TrimSpace(response.Head.SHA)
	if sha == "" {
		return pullRequestFileRevision{}, ErrInvalidPullRequestFileContentResponse
	}
	if response.Head.Repo == nil {
		// A deleted head repository can never serve file content.
		return pullRequestFileRevision{}, fmt.Errorf("%w: head repository of pull request %d in %s is deleted", ErrPullRequestFileNotAvailable, number, repository)
	}
	headRepository := strings.TrimSpace(response.Head.Repo.FullName)
	if _, _, err := splitRepositoryOwnerAndName(headRepository); err != nil {
		return pullRequestFileRevision{}, ErrInvalidPullRequestFileContentResponse
	}
	return pullRequestFileRevision{repository: headRepository, oid: sha}, nil
}

// GetPullRequestFileContent returns the full file content at the pull-request
// head commit. It resolves the head repository and head SHA first, then reads
// the contents API at that repository and SHA. It never falls back to the
// base repository or a branch name. A 404 maps to ErrPullRequestFileNotAvailable.
func (client *PullRequestDetailService) GetPullRequestFileContent(repository string, number int, filePath string) (string, error) {
	trimmedRepository := strings.TrimSpace(repository)
	trimmedFilePath := strings.TrimSpace(filePath)
	if trimmedRepository == "" || trimmedFilePath == "" || number <= 0 {
		return "", ErrMissingPullRequestIdentity
	}

	revision, err := client.pullRequestFileRevision(trimmedRepository, number)
	if err != nil {
		return "", err
	}

	result, err := client.doREST(RESTRequest{Path: fmt.Sprintf("repos/%s/contents/%s?ref=%s", revision.repository, url.PathEscape(trimmedFilePath), url.QueryEscape(revision.oid))})
	if err != nil {
		if isPullRequestFileNotFound(err) {
			return "", fmt.Errorf("%w: %s at %s", ErrPullRequestFileNotAvailable, trimmedFilePath, revision.oid)
		}
		return "", err
	}
	return parsePullRequestFileContentResponse(result.Stdout)
}

func parsePullRequestFileContentResponse(stdout []byte) (string, error) {
	var response struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	if err := decodeEndpointJSONResponse(stdout, &response, ErrInvalidPullRequestFileContentResponse); err != nil {
		return "", err
	}
	if !strings.EqualFold(strings.TrimSpace(response.Encoding), "base64") {
		return "", ErrInvalidPullRequestFileContentResponse
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(response.Content))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidPullRequestFileContentResponse, err)
	}
	return string(decoded), nil
}

// isPullRequestFileNotFound detects the contents-API 404 inside the wrapped
// gh error text produced by classifyCommandError. Only an explicit HTTP 404
// matches; arbitrary text that contains "not found" stays an unclassified
// failure.
func isPullRequestFileNotFound(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "http 404")
}
