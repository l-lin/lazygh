package githubcli

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

// ErrPullRequestFileNotAvailable marks files the contents API cannot serve,
// such as files deleted at the PR head (HTTP 404).
var ErrPullRequestFileNotAvailable = errors.New("pull request file not available")

var ErrInvalidPullRequestFileContentResponse = errors.New("invalid pull request file content response")

// headRefNames caches head branch names per repository+number for the session.
// Errors are not cached; only successful resolutions are stored.
type pullRequestHeadRefCache struct {
	mu      sync.Mutex
	entries map[string]string
}

func (cache *pullRequestHeadRefCache) getOrResolve(key string, resolve func() (string, error)) (string, error) {
	cache.mu.Lock()
	if headRefName, ok := cache.entries[key]; ok {
		cache.mu.Unlock()
		return headRefName, nil
	}
	cache.mu.Unlock()

	headRefName, err := resolve()
	if err != nil {
		return "", err
	}

	cache.mu.Lock()
	if cache.entries == nil {
		cache.entries = make(map[string]string)
	}
	cache.entries[key] = headRefName
	cache.mu.Unlock()
	return headRefName, nil
}

// GetPullRequestFileContent returns the full file content at the PR head ref.
// It resolves headRefName via `gh pr view --json headRefName`, cached per
// repository+number for the session, then fetches the contents API and decodes
// the base64 payload. A 404 maps to ErrPullRequestFileNotAvailable.
func (client *PullRequestDetailService) GetPullRequestFileContent(repository string, number int, filePath string) (string, error) {
	trimmedRepository := strings.TrimSpace(repository)
	trimmedFilePath := strings.TrimSpace(filePath)
	if trimmedRepository == "" || trimmedFilePath == "" || number <= 0 {
		return "", ErrMissingPullRequestIdentity
	}

	headRefName, err := client.cachedPullRequestHeadRefName(trimmedRepository, number)
	if err != nil {
		return "", err
	}

	result, err := client.doREST(RESTRequest{Path: fmt.Sprintf("repos/%s/contents/%s?ref=%s", trimmedRepository, url.PathEscape(trimmedFilePath), url.QueryEscape(headRefName))})
	if err != nil {
		if isPullRequestFileNotFound(err) {
			return "", fmt.Errorf("%w: %s at %s", ErrPullRequestFileNotAvailable, trimmedFilePath, headRefName)
		}
		return "", err
	}
	return parsePullRequestFileContentResponse(result.Stdout)
}

func (client *PullRequestDetailService) cachedPullRequestHeadRefName(repository string, number int) (string, error) {
	key := repository + "#" + strconv.Itoa(number)
	return client.headRefNames.getOrResolve(key, func() (string, error) {
		result, err := client.execute(rawCommand("pr", "view", strconv.Itoa(number), "-R", repository, "--json", "headRefName"))
		if err != nil {
			return "", err
		}
		var response struct {
			HeadRefName string `json:"headRefName"`
		}
		if err := decodeEndpointJSONResponse(result.Stdout, &response, ErrInvalidPullRequestFileContentResponse); err != nil {
			return "", err
		}
		headRefName := strings.TrimSpace(response.HeadRefName)
		if headRefName == "" {
			return "", ErrInvalidPullRequestFileContentResponse
		}
		return headRefName, nil
	})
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
// gh error text produced by classifyCommandError.
func isPullRequestFileNotFound(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "not found") || strings.Contains(text, "http 404")
}
