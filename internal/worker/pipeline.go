package worker

import (
	"github.com/tedtasman/ripcurrent/internal/contract"
)

type Runner struct {
	source    contract.Source
	transform contract.Transform
	sink      contract.Sink
}

func NewRunner(newSource contract.Source, newTransform contract.Transform, newSink contract.Sink) Runner {
	return Runner{
		newSource,
		newTransform,
		newSink,
	}
}

func (p *Runner) Run() error {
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
