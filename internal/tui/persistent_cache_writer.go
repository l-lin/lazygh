package tui

import "sync"

// Only the UI thread submits writes and waits before it clears or replaces the cache.
type persistentCacheWriter struct {
	mu     sync.Mutex
	queue  []persistentCacheShellAction
	worker sync.WaitGroup
}

func (writer *persistentCacheWriter) enqueue(cache persistentPullRequestCache, actions []persistentCacheShellAction) {
	if len(actions) == 0 {
		return
	}
	writer.mu.Lock()
	defer writer.mu.Unlock()
	idle := len(writer.queue) == 0
	writer.queue = append(writer.queue, actions...)
	if idle {
		writer.worker.Go(func() { writer.drain(cache) })
	}
}

func (writer *persistentCacheWriter) drain(cache persistentPullRequestCache) {
	writer.mu.Lock()
	for len(writer.queue) > 0 {
		action := writer.queue[0]
		// Keep the active action in the queue, but never hold the lock during disk I/O.
		writer.mu.Unlock()
		action.sync(cache)
		writer.mu.Lock()
		writer.queue[0] = nil
		writer.queue = writer.queue[1:]
	}
	writer.queue = nil
	writer.mu.Unlock()
}

func (writer *persistentCacheWriter) invalidating(key string) bool {
	if writer == nil {
		return false
	}
	writer.mu.Lock()
	defer writer.mu.Unlock()
	for _, action := range writer.queue {
		if invalidation, ok := action.(invalidatePullRequestPersistentCacheAction); ok && pullRequestKeyFromIdentity(invalidation.repository, invalidation.number) == key {
			return true
		}
	}
	return false
}

func (writer *persistentCacheWriter) wait() {
	if writer != nil {
		writer.worker.Wait()
	}
}
