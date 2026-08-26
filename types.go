package configkit

// ConfigMap is a flat key-value configuration snapshot.
type ConfigMap map[string]string

// LayerMeta describes one loaded configuration layer.
type LayerMeta struct {
	Name  string
	Path  string
	Order int
}

// Snapshot is the merged configuration with layer provenance.
type Snapshot struct {
	Data   ConfigMap
	Layers []LayerMeta
	Raw    []byte
}

// Stats exposes kit counters.
type Stats struct {
	Loads      int64
	Merges     int64
	Watches    int64
	Reloads    int64
	Secrets    int64
	Notifies   int64
}

// WatchEvent reports a configuration change.
type WatchEvent struct {
	Path   string
	Reason string
}
