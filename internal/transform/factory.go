package transform

import (
	"encoding/json"
	"fmt"
)

type Transform interface {
	Apply(input []byte) ([]byte, error)
}

type Spec struct {
	Kind   string
	Config json.RawMessage
}

type constructor func(raw json.RawMessage) (Transform, error)

// single registration point for new source types
var constructors = map[string]constructor{
	"identity": NewIdentityTransform,
}

// Generic source constructor
func New(spec Spec) (Transform, error) {
	constructor, ok := constructors[spec.Kind]
	if !ok {
		return nil, fmt.Errorf("unknown source kind %q", spec.Kind)
	}
	return constructor(spec.Config)
}
