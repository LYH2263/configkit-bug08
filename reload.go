package configkit

import (
	"context"
)

// Reload loads paths, merges layers and notifies watchers (hot reload).
func (k *Kit) Reload(ctx context.Context, paths []string) (*Snapshot, error) {
	if k.closed.Load() {
		return nil, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	snap, err := k.loader.Reload(ctx, paths, k.merger)
	if err != nil {
		return nil, err
	}
	k.mu.Lock()
	k.stats.Reloads++
	k.mu.Unlock()
	out := &Snapshot{
		Data:   ConfigMap(snap.Data),
		Raw:    append([]byte(nil), snap.Raw...),
	}
	for _, m := range snap.Layers {
		out.Layers = append(out.Layers, LayerMeta{Name: m.Name, Path: m.Path, Order: m.Order})
	}
	return out, nil
}
