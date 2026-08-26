package loader

import (
	"context"

	"github.com/LYH2263/go-configkit/internal/layer"
	"github.com/LYH2263/go-configkit/internal/merge"
	"github.com/LYH2263/go-configkit/internal/vault"
	"github.com/LYH2263/go-configkit/internal/watch"
)

// Pipeline orchestrates layer loading and hot reload.
type Pipeline struct {
	stages    *Stages
	notify    *watch.Notifier
	resolver  *vault.Resolver
	lastMerge *merge.Result
}

// New creates a loader pipeline with default stages.
func New() *Pipeline {
	p := &Pipeline{stages: NewStages()}
	return p
}

// SetNotifier wires reload notifications.
func (p *Pipeline) SetNotifier(n *watch.Notifier) {
	p.notify = n
}

// SetSecretResolver enables ${vault:key} expansion after layer load.
func (p *Pipeline) SetSecretResolver(r *vault.Resolver) {
	p.resolver = r
}

// LoadLayers reads paths into layer documents via stages.
func (p *Pipeline) LoadLayers(ctx context.Context, paths []string) ([]*layer.Document, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return p.stages.LoadPaths(ctx, paths)
}

// LastMerge returns the most recent merge result from Reload.
func (p *Pipeline) LastMerge() *merge.Result {
	return p.lastMerge
}

// Reload loads, merges and notifies watchers for hot reload.
func (p *Pipeline) Reload(ctx context.Context, paths []string, m *merge.Merger) (*merge.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	docs, err := p.stages.LoadPaths(ctx, paths)
	if err != nil {
		return nil, err
	}
	if p.resolver != nil {
		if _, err := ExpandVaultInDocs(ctx, p.resolver, docs); err != nil {
			return nil, err
		}
	}
	result, err := m.Merge(ctx, docs)
	if err != nil {
		return nil, err
	}
	p.lastMerge = result
	if p.notify != nil {
		if err := p.notify.Dispatch(ctx, paths); err != nil {
			return nil, err
		}
	}
	return result, nil
}
