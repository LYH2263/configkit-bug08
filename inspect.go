package configkit

// Describe returns a diagnostic map for console.
func (k *Kit) Describe() map[string]any {
	st := k.StatsSnapshot()
	return map[string]any{
		"stats":       st,
		"debounce_ms": k.debounceMs,
		"closed":      k.closed.Load(),
		"vault_keys":  k.vault.KeyCount(),
	}
}
