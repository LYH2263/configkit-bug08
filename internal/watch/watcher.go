package watch

import (
	"context"
	"sync"
)

// Event describes a watch notification.
type Event struct {
	Path   string
	Reason string
}

// Handler receives watch events.
type Handler func(Event)

// Watcher manages path subscriptions and debounced notifications.
type Watcher struct {
	mu         sync.RWMutex
	handlers   map[string][]Handler
	debounceMs int
	stopCh     chan struct{}
	notify     *Notifier
}

// New creates a watcher.
func New() *Watcher {
	w := &Watcher{
		handlers: make(map[string][]Handler),
		stopCh:   make(chan struct{}),
		notify:   NewNotifier(),
	}
	return w
}

// SetDebounce configures debounce interval in milliseconds.
func (w *Watcher) SetDebounce(ms int) {
	w.debounceMs = ms
}

// Notifier returns the underlying notifier.
func (w *Watcher) Notifier() *Notifier {
	return w.notify
}

// Watch registers a handler for path changes.
func (w *Watcher) Watch(ctx context.Context, path string, fn Handler) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	w.mu.Lock()
	w.handlers[path] = append(w.handlers[path], fn)
	w.mu.Unlock()
	return nil
}

// Trigger fires handlers for a path (used by hot reload).
func (w *Watcher) Trigger(path string, reason string) {
	ev := Event{Path: path, Reason: reason}
	w.mu.RLock()
	handlers := append([]Handler(nil), w.handlers[path]...)
	w.mu.RUnlock()
	for _, h := range handlers {
		h(ev)
	}
}

// Stop shuts down the watcher.
func (w *Watcher) Stop() {
	select {
	case <-w.stopCh:
	default:
		close(w.stopCh)
	}
}
