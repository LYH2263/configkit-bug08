package watch

import (
	"context"
	"sync"
)

// HotReload coordinates debounced reload callbacks.
type HotReload struct {
	mu       sync.Mutex
	pending  map[string]bool
	debounce int
	watcher  *Watcher
}

// NewHotReload creates a hot reload coordinator.
func NewHotReload(w *Watcher, debounceMs int) *HotReload {
	return &HotReload{
		pending:  make(map[string]bool),
		debounce: debounceMs,
		watcher:  w,
	}
}

// Schedule marks a path for reload notification.
func (hr *HotReload) Schedule(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	hr.mu.Lock()
	hr.pending[path] = true
	hr.mu.Unlock()
	return nil
}

// Flush delivers pending notifications.
func (hr *HotReload) Flush(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	hr.mu.Lock()
	paths := make([]string, 0, len(hr.pending))
	for p := range hr.pending {
		paths = append(paths, p)
	}
	hr.pending = make(map[string]bool)
	hr.mu.Unlock()
	for _, p := range paths {
		hr.watcher.Trigger(p, "hot_reload")
	}
	return nil
}
