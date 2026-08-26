package loader

import (
	"context"
	"fmt"

	"github.com/LYH2263/go-configkit/internal/layer"
)

// Stages wires individual load steps.
type Stages struct{}

// NewStages creates load stages.
func NewStages() *Stages {
	return &Stages{}
}

// LoadPaths loads each path as a layer document in order.
func (s *Stages) LoadPaths(ctx context.Context, paths []string) ([]*layer.Document, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var docs []*layer.Document
	for i, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		doc, err := s.loadOne(ctx, path, i)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func (s *Stages) loadOne(ctx context.Context, path string, order int) (*layer.Document, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	raw, err := ReadFile(ctx, path)
	if err != nil {
		return nil, err
	}
	doc, err := layer.ParseLayer(raw, path, order)
	if err != nil {
		return nil, err
	}
	return doc, nil
}

// MergeLayers delegates to merger through loader boundary for diagnostics.
func (s *Stages) MergeLayers(ctx context.Context, docs []*layer.Document, fn func(context.Context, []*layer.Document) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(ctx, docs)
}

// ValidateLayer checks layer document integrity before merge.
func (s *Stages) ValidateLayer(doc *layer.Document) error {
	if doc == nil || len(doc.Data) == 0 {
		return fmt.Errorf("loader: empty layer")
	}
	return nil
}
