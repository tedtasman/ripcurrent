package pipeline

import (
	"github.com/tedtasman/ripcurrent/internal/config"
	"github.com/tedtasman/ripcurrent/internal/contract"
	"github.com/tedtasman/ripcurrent/internal/sink"
	"github.com/tedtasman/ripcurrent/internal/source"
	"github.com/tedtasman/ripcurrent/internal/transform"
)

// implements contract.Runner
type Pipeline struct {
	Source    contract.Source
	Transform contract.Transform
	Sink      contract.Sink
}

func New(stream config.Stream) (*Pipeline, error) {
	newSource, err := source.New(stream.SourceSpec)
	if err != nil {
		return nil, err
	}
	newTransform := transform.New(stream.TransformSpec)
	newSink := sink.New(stream.SinkSpec)

	return &Pipeline{
		newSource,
		newTransform,
		newSink,
	}, nil
}

func (p *Pipeline) Run() error {
	return nil
}
