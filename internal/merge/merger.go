package merge

import (
	"context"

	"github.com/LYH2263/go-configkit/internal/layer"
)

// Merger combines layer documents with overlay semantics.
type Merger struct {
	stages *Stages
}

// New creates a merger with default stages.
func New() *Merger {
	return &Merger{stages: NewStages()}
}

// Merge overlays layers in order; later keys override earlier.
func (m *Merger) Merge(ctx context.Context, docs []*layer.Document) (*Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return m.stages.MergeLayers(ctx, docs)
}
