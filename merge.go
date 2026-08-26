package configkit

import (
	"context"

	"github.com/LYH2263/go-configkit/internal/layer"
)

// Merge combines layer documents into a single snapshot.
func (k *Kit) Merge(ctx context.Context, docs []*layer.Document) (*Snapshot, error) {
	if k.closed.Load() {
		return nil, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out, err := k.merger.Merge(ctx, docs)
	if err != nil {
		return nil, err
	}
	k.mu.Lock()
	k.stats.Merges++
	k.mu.Unlock()
	snap := &Snapshot{
		Data:   ConfigMap(out.Data),
		Raw:    append([]byte(nil), out.Raw...),
	}
	for _, m := range out.Layers {
		snap.Layers = append(snap.Layers, LayerMeta{Name: m.Name, Path: m.Path, Order: m.Order})
	}
	return snap, nil
}
