package loader

import "context"

// StageContext carries per-load metadata through stages.
type StageContext struct {
	Ctx   context.Context
	Paths []string
}

// NewStageContext builds a stage context.
func NewStageContext(ctx context.Context) *StageContext {
	return &StageContext{Ctx: ctx}
}

// WithPaths returns a copy with paths set.
func (sc *StageContext) WithPaths(paths []string) *StageContext {
	cp := *sc
	cp.Paths = append([]string(nil), paths...)
	return &cp
}

// Err returns context cancellation error if any.
func (sc *StageContext) Err() error {
	if sc == nil || sc.Ctx == nil {
		return nil
	}
	return sc.Ctx.Err()
}
