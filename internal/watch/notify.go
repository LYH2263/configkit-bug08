package watch

import (
	"context"
	"sync"
)

// Notifier dispatches reload notifications to subscribers.
type Notifier struct {
	mu   sync.Mutex
	subs []func(string)
}

// NewNotifier creates a notifier.
func NewNotifier() *Notifier {
	return &Notifier{}
}

// Subscribe registers a notification callback.
func (n *Notifier) Subscribe(fn func(string)) {
	n.mu.Lock()
	n.subs = append(n.subs, fn)
	n.mu.Unlock()
}

// Dispatch notifies subscribers about changed paths.
func (n *Notifier) Dispatch(ctx context.Context, paths []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	n.mu.Lock()
	subs := append([]func(string){}, n.subs...)
	n.mu.Unlock()
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return err
		}
		for _, fn := range subs {
			fn(path)
		}
	}
	return nil
}
