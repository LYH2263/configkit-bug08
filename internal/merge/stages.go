package merge

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/LYH2263/go-configkit/internal/layer"
)

// Stages wires merge steps.
type Stages struct{}

// NewStages creates merge stages.
func NewStages() *Stages {
	return &Stages{}
}

// MergeLayers overlays documents and builds a result snapshot.
func (s *Stages) MergeLayers(ctx context.Context, docs []*layer.Document) (*Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("merge: empty layers")
	}
	merged := make(map[string]string)
	var meta []LayerMeta
	for i, doc := range docs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if doc == nil || len(doc.Data) == 0 {
			return nil, fmt.Errorf("merge: layer %d invalid", i)
		}
		for k, v := range doc.Data {
			merged[k] = v
		}
		meta = append(meta, LayerMeta{Name: doc.Name, Path: doc.Path, Order: doc.Order})
	}
	raw, err := json.Marshal(merged)
	if err != nil {
		return nil, err
	}
	return &Result{Data: merged, Layers: meta, Raw: raw}, nil
}

// Overlay applies one layer onto base map.
func (s *Stages) Overlay(base map[string]string, overlay *layer.Document) map[string]string {
	out := make(map[string]string, len(base)+len(overlay.Data))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay.Data {
		out[k] = v
	}
	return out
}
