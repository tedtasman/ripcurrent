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
	source    contract.Source
	transform contract.Transform
	sink      contract.Sink
}

func New(stream config.Stream) (*Pipeline, error) {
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

	return &Pipeline{
		newSource,
		newTransform,
		newSink,
	}, nil
}

func (p *Pipeline) Run() error {
	payload, err := p.source.Read()
	if err != nil {
		return err
	}

	payload, err = p.transform.Apply(payload)
	if err != nil {
		return err
	}

	err = p.sink.Write(payload)
	if err != nil {
		return err
	}

	return nil
}
