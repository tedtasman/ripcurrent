package transform

import (
	"github.com/tedtasman/ripcurrent/internal/config"
	"github.com/tedtasman/ripcurrent/internal/contract"
)

func New(spec config.TransformSpec) contract.Transform {
	return &JsonTransform{cfg: spec}
}
