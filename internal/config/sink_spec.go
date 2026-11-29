package config

import (
	"encoding/json"
)

type SinkSpec struct {
	Kind   string
	Config json.RawMessage
}
