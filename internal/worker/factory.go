package worker

import (
	"encoding/json"
	"fmt"

	"github.com/tedtasman/ripcurrent/internal/config"
	"github.com/tedtasman/ripcurrent/internal/contract"
	"github.com/tedtasman/ripcurrent/internal/sink"
	"github.com/tedtasman/ripcurrent/internal/source"
	"github.com/tedtasman/ripcurrent/internal/transform"
)

type constructor func(raw json.RawMessage, runner Runner, name string) (contract.Worker, error)

// single registration point for new source types
var constructors = map[string]constructor{
	"poll": NewPollWorker,
}

// Generic worker constructor
func New(stream config.Stream) (contract.Worker, error) {

	constructor, ok := constructors[stream.WorkerSpec.Kind]
	if !ok {
		return nil, fmt.Errorf("unknown worker kind %s", stream.WorkerSpec.Kind)
	}

	newSource, err := source.New(stream.SourceSpec)
	if err != nil {
		return nil, err
	}
	newTransform, err := transform.New(stream.TransformSpec)
	if err != nil {
		return nil, err
	}
	newSink, err := sink.New(stream.SinkSpec)
	if err != nil {
		return nil, err
	}
	runner := NewRunner(newSource, newTransform, newSink)

	return constructor(stream.WorkerSpec.Config, runner, stream.Name)
}
