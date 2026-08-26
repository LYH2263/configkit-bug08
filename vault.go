package configkit

import (
	"context"
)

// PutSecret stores an encrypted secret in the vault.
func (k *Kit) PutSecret(ctx context.Context, key, value string) error {
	if k.closed.Load() {
		return ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := k.vault.Put(ctx, key, value); err != nil {
		return err
	}
	k.mu.Lock()
	k.stats.Secrets++
	k.mu.Unlock()
	return nil
}

// GetSecret retrieves a decrypted secret from the vault.
func (k *Kit) GetSecret(ctx context.Context, key string) (string, error) {
	if k.closed.Load() {
		return "", ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return k.vault.Get(ctx, key)
}
