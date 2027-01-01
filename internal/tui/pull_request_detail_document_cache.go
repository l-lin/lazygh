package tui

import "maps"

type pullRequestDetailDocumentCacheKey struct {
	pullRequestKey string
	tab            DetailTab
	variant        string
	width          int
	splitView      bool
}

func (program *Program) pullRequestDetailDocumentForKey(key pullRequestDetailDocumentCacheKey) (detailDocument, bool) {
	if len(program.pullRequestDetailDocumentCache) == 0 {
		return detailDocument{}, false
	}

	document, ok := program.pullRequestDetailDocumentCache[key]
	return document, ok
}

func (program *Program) pullRequestConversationDocumentForKey(key pullRequestDetailDocumentCacheKey) (browserConversationDocument, bool) {
	if len(program.pullRequestConversationDocumentCache) == 0 {
		return browserConversationDocument{}, false
	}

	document, ok := program.pullRequestConversationDocumentCache[key]
	return document, ok
}

func (program *Program) cachePullRequestDetailDocument(key pullRequestDetailDocumentCacheKey, document detailDocument) {
	program.updateDetailStore(func(store detailStore) detailStore {
		return store.withPullRequestDetailDocumentCached(key, document)
	})
}

func (program *Program) cachePullRequestConversationDocument(key pullRequestDetailDocumentCacheKey, document browserConversationDocument) {
	program.updateDetailStore(func(store detailStore) detailStore {
		return store.withPullRequestConversationDocumentCached(key, document)
	})
}

func (program *Program) invalidatePullRequestDocuments(key string) {
	program.updateDetailStore(func(store detailStore) detailStore {
		store.pullRequestDetailDocumentCache = withoutPullRequestDocuments(store.pullRequestDetailDocumentCache, key)
		store.pullRequestConversationDocumentCache = withoutPullRequestDocuments(store.pullRequestConversationDocumentCache, key)
		store.pullRequestChangesRenderedRowsCache = withoutPullRequestDocuments(store.pullRequestChangesRenderedRowsCache, key)
		return store
	})
}

func withoutPullRequestDocuments[T any](cache map[pullRequestDetailDocumentCacheKey]T, key string) map[pullRequestDetailDocumentCacheKey]T {
	// Keep the previous store intact. Most background updates have no cached document.
	var updated map[pullRequestDetailDocumentCacheKey]T
	for document := range cache {
		if document.pullRequestKey != key {
			continue
		}
		if updated == nil {
			updated = maps.Clone(cache)
		}
		delete(updated, document)
	}
	if updated == nil {
		return cache
	}
	return updated
}

func (program *Program) invalidatePullRequestDetailDocumentCache() {
	if len(program.pullRequestDetailDocumentCache) == 0 && len(program.pullRequestConversationDocumentCache) == 0 && len(program.pullRequestChangesRenderedRowsCache) == 0 {
		return
	}

	program.updateDetailStore(func(store detailStore) detailStore {
		return store.withDocumentRenderCachesReset()
	})
}
