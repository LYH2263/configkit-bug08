package loader

import (
	"context"
	"fmt"
	"strings"

	"github.com/LYH2263/go-configkit/internal/layer"
	"github.com/LYH2263/go-configkit/internal/vault"
)

// SecretExpandStats records vault reference expansion for reload diagnostics.
type SecretExpandStats struct {
	RefsTotal    int
	RefsResolved int
	LastKey      string
}

// vaultRef reports whether a value is a ${vault:key} placeholder.
func vaultRef(v string) bool {
	return strings.HasPrefix(v, "${vault:") && strings.HasSuffix(v, "}")
}

// ExpandVaultInDocs resolves ${vault:key} entries in-place across loaded layers.
// On failure after partial expansion, staged keys are reverted so callers never
// observe a half-resolved layer document.
func ExpandVaultInDocs(ctx context.Context, resolver *vault.Resolver, docs []*layer.Document) (*SecretExpandStats, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if resolver == nil {
		return &SecretExpandStats{}, nil
	}
	stats := &SecretExpandStats{}
	for _, doc := range docs {
		if doc == nil || len(doc.Data) == 0 {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		backup := snapshotData(doc.Data)
		for key, val := range doc.Data {
			if !vaultRef(val) {
				continue
			}
			stats.RefsTotal++
			stats.LastKey = key
			resolved, err := resolver.Resolve(ctx, map[string]string{key: val})
			if err != nil {
				doc.Data = backup
				return stats, fmt.Errorf("loader secrets: %w", err)
			}
			plain, ok := resolved[key]
			if !ok {
				doc.Data = backup
				return stats, fmt.Errorf("loader secrets: missing resolved value for %q", key)
			}
			doc.Data[key] = plain
			stats.RefsResolved++
		}
	}
	return stats, nil
}

func snapshotData(src map[string]string) map[string]string {
	out := make(map[string]string, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// ExpandVaultInSnapshot resolves vault placeholders on a flat config map (post-merge).
func ExpandVaultInSnapshot(ctx context.Context, resolver *vault.Resolver, data map[string]string) (map[string]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if resolver == nil {
		out := make(map[string]string, len(data))
		for k, v := range data {
			out[k] = v
		}
		return out, nil
	}
	return resolver.Resolve(ctx, data)
}
