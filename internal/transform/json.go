package transform

type JsonTransform struct{ cfg Spec }

func NewJsonTransform(spec Spec) (Transform, error) {
	return &JsonTransform{cfg: spec}, nil
}

// TODO: actually transform
func (t *JsonTransform) Apply(input []byte) ([]byte, error) {
	return input, nil
}
