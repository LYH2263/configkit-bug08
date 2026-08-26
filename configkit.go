package configkit

import (
	"sync"
	"sync/atomic"

	"github.com/LYH2263/go-configkit/internal/loader"
	"github.com/LYH2263/go-configkit/internal/merge"
	"github.com/LYH2263/go-configkit/internal/vault"
	"github.com/LYH2263/go-configkit/internal/watch"
)

// Kit coordinates config loading, merge, watch and vault.
type Kit struct {
	loader     *loader.Pipeline
	merger     *merge.Merger
	watcher    *watch.Watcher
	vault      *vault.Vault
	debounceMs int

	mu     sync.RWMutex
	closed atomic.Bool
	stats  Stats
}

// New constructs a Kit with default dependencies.
func New(opts ...Option) *Kit {
	k := &Kit{
		loader:     loader.New(),
		merger:     merge.New(),
		watcher:    watch.New(),
		vault:      vault.New(),
		debounceMs: 200,
	}
	for _, o := range opts {
		o(k)
	}
	k.watcher.SetDebounce(k.debounceMs)
	k.loader.SetNotifier(k.watcher.Notifier())
	k.loader.SetSecretResolver(vault.NewResolver(k.vault))
	return k
}

// Close stops accepting new work.
func (k *Kit) Close() error {
	if !k.closed.CompareAndSwap(false, true) {
		return nil
	}
	k.watcher.Stop()
	return nil
}

// Loader exposes the underlying loader pipeline.
func (k *Kit) Loader() *loader.Pipeline {
	return k.loader
}

// Merger exposes the layer merger.
func (k *Kit) Merger() *merge.Merger {
	return k.merger
}

// Vault exposes the secret vault.
func (k *Kit) Vault() *vault.Vault {
	return k.vault
}

// Watcher exposes the file watcher.
func (k *Kit) Watcher() *watch.Watcher {
	return k.watcher
}
