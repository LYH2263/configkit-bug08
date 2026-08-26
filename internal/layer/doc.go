package layer

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// Document is one configuration layer.
type Document struct {
	Name  string
	Path  string
	Order int
	Data  map[string]string
	Raw   []byte
}

// ParseLayer parses JSON object bytes into a layer document.
func ParseLayer(raw []byte, path string, order int) (*Document, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("layer: empty input")
	}
	var data map[string]string
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return &Document{
		Name:  name,
		Path:  path,
		Order: order,
		Data:  data,
		Raw:   append([]byte(nil), raw...),
	}, nil
}
