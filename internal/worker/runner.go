package worker

import (
	"github.com/tedtasman/ripcurrent/internal/sink"
	"github.com/tedtasman/ripcurrent/internal/source"
	"github.com/tedtasman/ripcurrent/internal/transform"
)

type RunnerSpec struct {
	Source    source.Spec    `json:"source"`
	Transform transform.Spec `json:"transform"`
	Sink      sink.Spec      `json:"sink"`
}

type Runner struct {
	source    source.Source
	transform transform.Transform
	sink      sink.Sink
}

func NewRunner(spec RunnerSpec) (*Runner, error) {

	newSource, err := source.New(spec.Source)
	if err != nil {
		return nil, err
	}

	newTransform, err := transform.New(spec.Transform)
	if err != nil {
		return nil, err
	}

	newSink, err := sink.New(spec.Sink)
	if err != nil {
		return nil, err
	}

	return &Runner{
		newSource,
		newTransform,
		newSink,
	}, nil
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
