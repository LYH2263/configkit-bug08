package merge

// LayerMeta records provenance for one merged layer.
type LayerMeta struct {
	Name  string
	Path  string
	Order int
}

// Result is the merged configuration snapshot.
type Result struct {
	Data   map[string]string
	Layers []LayerMeta
	Raw    []byte
}
