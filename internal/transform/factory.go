package transform

import (
	"encoding/json"
	"fmt"

	"github.com/tedtasman/ripcurrent/internal/config"
	"github.com/tedtasman/ripcurrent/internal/contract"
)

type constructor func(raw json.RawMessage) (contract.Transform, error)

// single registration point for new source types
var constructors = map[string]constructor{
	"identity": NewIdentityTransform,
}

// Generic source constructor
func New(spec config.TransformSpec) (contract.Transform, error) {
	constructor, ok := constructors[spec.Kind]
	if !ok {
		return nil, fmt.Errorf("unknown source kind %q", spec.Kind)
	}
	return constructor(spec.Config)
}
