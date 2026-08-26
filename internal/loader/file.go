package loader

import (
	"context"
	"fmt"
	"io"
	"os"
)

// ReadFile reads a configuration file respecting context cancellation.
func ReadFile(ctx context.Context, path string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, 0, 4096)
	chunk := make([]byte, 4096)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := f.Read(chunk)
		if n > 0 {
			buf = append(buf, chunk[:n]...)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return buf, nil
}

// ReadLimited reads up to limit bytes from path.
func ReadLimited(ctx context.Context, path string, limit int64) ([]byte, error) {
	data, err := ReadFile(ctx, path)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("loader: file exceeds limit")
	}
	return data, nil
}
