package configkit

import (
	"context"

	"github.com/LYH2263/go-configkit/internal/layer"
)

// Load reads configuration layers from paths and returns layer documents.
func (k *Kit) Load(ctx context.Context, paths []string) ([]*layer.Document, error) {
	if k.closed.Load() {
		return nil, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	docs, err := k.loader.LoadLayers(ctx, paths)
	if err != nil {
		return nil, err
	}
	k.mu.Lock()
	k.stats.Loads++
	k.mu.Unlock()
	return docs, nil
}
