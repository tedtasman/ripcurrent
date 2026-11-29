package source

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/tedtasman/ripcurrent/internal/contract"
)

type HttpConfig struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
}

// implements contract.Source
type HttpSource struct{ cfg HttpConfig }

func NewHttpSource(raw json.RawMessage) (contract.Source, error) {
	var cfg HttpConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	return &HttpSource{cfg: cfg}, nil
}

func (r *HttpSource) Read() ([]byte, error) {
	var resp *http.Response
	var err error

	switch r.cfg.Method {
	case "GET":
		resp, err = http.Get(r.cfg.URL)
	default:
		err = fmt.Errorf("http source config: invalid method \"%s\"", r.cfg.Method)
	}

	if err != nil {
		return nil, fmt.Errorf("http source config: %w", err)
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("http source config: %w", err)
	}

	return body, nil
}
