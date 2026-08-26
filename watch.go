package configkit

import (
	"context"

	"github.com/LYH2263/go-configkit/internal/watch"
)

// Watch registers a path for change notifications.
func (k *Kit) Watch(ctx context.Context, path string, fn func(WatchEvent)) error {
	if k.closed.Load() {
		return ErrClosed
	}
	k.mu.Lock()
	k.stats.Watches++
	k.mu.Unlock()
	return k.watcher.Watch(ctx, path, func(ev watch.Event) {
		fn(WatchEvent{Path: ev.Path, Reason: ev.Reason})
	})
}
