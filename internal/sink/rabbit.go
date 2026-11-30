package sink

type RabbitConfig struct{}

// implements contract.Sink
type Rabbit struct{ cfg RabbitConfig }

func (s *Rabbit) Write(payload []byte) error {
	return nil
}
