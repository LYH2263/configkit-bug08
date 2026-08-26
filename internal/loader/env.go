package loader

import (
	"context"
	"os"
	"strings"
)

// LoadEnvPrefix loads environment variables with prefix into a layer document.
func LoadEnvPrefix(ctx context.Context, prefix string) (map[string]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make(map[string]string)
	for _, kv := range os.Environ() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := parts[0]
		if strings.HasPrefix(key, prefix) {
			out[strings.TrimPrefix(key, prefix)] = parts[1]
		}
	}
	return out, nil
}
