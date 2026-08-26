package configkit

// StatsSnapshot returns a copy of current counters.
func (k *Kit) StatsSnapshot() Stats {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.stats
}
