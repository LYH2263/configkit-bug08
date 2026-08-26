package configkit

import (
	"github.com/LYH2263/go-configkit/internal/loader"
	"github.com/LYH2263/go-configkit/internal/vault"
)

// Option configures a Kit.
type Option func(*Kit)

// WithLoader overrides the loader pipeline.
func WithLoader(p *loader.Pipeline) Option {
	return func(k *Kit) {
		k.loader = p
	}
}

// WithVault overrides the secret vault.
func WithVault(v *vault.Vault) Option {
	return func(k *Kit) {
		k.vault = v
	}
}

// WithDebounce sets watch debounce interval in milliseconds.
func WithDebounce(ms int) Option {
	return func(k *Kit) {
		if ms > 0 {
			k.debounceMs = ms
		}
	}
}
