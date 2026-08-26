package vault

import (
	"context"
	"fmt"
	"strings"
)

// Resolver substitutes ${vault:key} references in config values.
type Resolver struct {
	vault *Vault
}

// NewResolver binds a vault for reference resolution.
func NewResolver(v *Vault) *Resolver {
	return &Resolver{vault: v}
}

// Resolve replaces vault references in a config map.
func (r *Resolver) Resolve(ctx context.Context, data map[string]string) (map[string]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make(map[string]string, len(data))
	for k, v := range data {
		if strings.HasPrefix(v, "${vault:") && strings.HasSuffix(v, "}") {
			ref := strings.TrimSuffix(strings.TrimPrefix(v, "${vault:"), "}")
			plain, err := r.vault.Get(ctx, ref)
			if err != nil {
				return nil, fmt.Errorf("resolver: %w", err)
			}
			out[k] = plain
		} else {
			out[k] = v
		}
	}
	return out, nil
}
