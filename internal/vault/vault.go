package vault

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// ErrSecretNotFound indicates the key is absent.
var ErrSecretNotFound = errors.New("vault: secret not found")

// Vault stores encrypted secrets.
type Vault struct {
	mu    sync.RWMutex
	store map[string]string
}

// New creates an empty vault.
func New() *Vault {
	return &Vault{store: make(map[string]string)}
}

// Put encrypts and stores a secret.
//
// Encryption runs before the store is touched, so a failed Put never leaves
// plaintext residue behind and never clobbers a previously stored ciphertext:
// on error the store is left exactly as it was.
func (v *Vault) Put(ctx context.Context, key, value string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	enc, err := Encrypt(value)
	if err != nil {
		return err
	}
	v.mu.Lock()
	v.store[key] = enc
	v.mu.Unlock()
	return nil
}

// Get retrieves and decrypts a secret.
func (v *Vault) Get(ctx context.Context, key string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	v.mu.RLock()
	enc, ok := v.store[key]
	v.mu.RUnlock()
	if !ok {
		return "", ErrSecretNotFound
	}
	plain, err := Decrypt(enc)
	if err != nil {
		return "", fmt.Errorf("vault: decrypt %w", err)
	}
	return plain, nil
}

// KeyCount returns number of stored secrets.
func (v *Vault) KeyCount() int {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return len(v.store)
}

// Keys returns a copy of secret key names.
func (v *Vault) Keys() []string {
	v.mu.RLock()
	defer v.mu.RUnlock()
	out := make([]string, 0, len(v.store))
	for k := range v.store {
		out = append(out, k)
	}
	return out
}
