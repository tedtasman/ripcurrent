package worker

import (
	"context"
	"encoding/json"
	"fmt"
)

type Worker interface {
	Start(ctx context.Context)
	Done() <-chan struct{}
}

type Spec struct {
	Kind       string          `json:"kind"`
	Config     json.RawMessage `json:"config"`
	RunnerSpec RunnerSpec      `json:"runnerSpec"`
}

type constructor func(raw json.RawMessage, runner Runner, name string) (Worker, error)

// single registration point for new source types
var constructors = map[string]constructor{
	"poll": NewPollWorker,
}

// Generic worker constructor
func New(spec Spec, name string) (Worker, error) {

	constructor, ok := constructors[spec.Kind]
	if !ok {
		return nil, fmt.Errorf("unknown worker kind %s", spec.Kind)
	}

	runner, err := NewRunner(spec.RunnerSpec)
	if err != nil {
		return nil, err
	}

	return constructor(spec.Config, *runner, name)
}

func LoadSpec(raw json.RawMessage) (*Spec, error) {
	var spec Spec
	err := json.Unmarshal(raw, &spec)
	if err != nil {
		return nil, err
	}

	return &spec, nil
}
