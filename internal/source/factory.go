package source

import (
	"encoding/json"
	"fmt"
)

type Source interface {
	Read() ([]byte, error)
}

type Spec struct {
	Kind   string          `json:"kind"`
	Config json.RawMessage `json:"config"`
}

type constructor func(raw json.RawMessage) (Source, error)

// single registration point for new source types
var constructors = map[string]constructor{
	"http": NewHttpSource,
}

// Generic source constructor
func New(spec Spec) (Source, error) {
	constructor, ok := constructors[spec.Kind]
	if !ok {
		return nil, fmt.Errorf("unknown source kind %q", spec.Kind)
	}
	return constructor(spec.Config)
}
