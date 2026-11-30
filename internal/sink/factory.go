package sink

import (
	"encoding/json"
	"fmt"
)

type Sink interface {
	Write(payload []byte) error
}

type Spec struct {
	Kind   string
	Config json.RawMessage
}

type constructor func(raw json.RawMessage) (Sink, error)

// single registration point for new source types
var constructors = map[string]constructor{
	"log": NewLogger,
}

// Generic sink constructor
func New(spec Spec) (Sink, error) {
	constructor, ok := constructors[spec.Kind]
	if !ok {
		return nil, fmt.Errorf("unknown source kind %q", spec.Kind)
	}
	return constructor(spec.Config)
}
