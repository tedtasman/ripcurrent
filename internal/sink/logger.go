package sink

import (
	"encoding/json"
	"fmt"
)

type LoggerConfig struct{}

// implements Sink
type Logger struct{ cfg LoggerConfig }

func NewLogger(raw json.RawMessage) (Sink, error) {
	var cfg LoggerConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	return &Logger{cfg: cfg}, nil
}

func (s *Logger) Write(payload []byte) error {
	fmt.Printf("[LogSink]:\t%s\n", payload)
	return nil
}
