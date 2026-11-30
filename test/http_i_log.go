package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"uuid"

	"github.com/tedtasman/ripcurrent/internal/control"
	"github.com/tedtasman/ripcurrent/internal/sink"
	"github.com/tedtasman/ripcurrent/internal/source"
	"github.com/tedtasman/ripcurrent/internal/transform"
	"github.com/tedtasman/ripcurrent/internal/worker"
)

func main() {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := uuid.New()
		fmt.Printf("[Server]:\t%s\n", code)
		fmt.Fprintln(w, code)
	}))
	defer testServer.Close()

	fmt.Printf("Test server running at %s\n", testServer.URL)

	httpCfg, _ := json.Marshal(&source.HttpConfig{
		URL:     testServer.URL,
		Method:  "GET",
		Headers: map[string]string{},
	})
	src := source.Spec{
		Kind:   "http",
		Config: httpCfg,
	}

	iCfg, _ := json.Marshal(&transform.IdentityConfig{})
	tfm := transform.Spec{
		Kind:   "identity",
		Config: iCfg,
	}

	logCfg, _ := json.Marshal(&sink.LoggerConfig{})
	snk := sink.Spec{
		Kind:   "log",
		Config: logCfg,
	}

	pollCfg, _ := json.Marshal(&worker.PollConfig{
		IntervalSeconds:    2,
		BackoffMaxSeconds:  10,
		BackoffMaxFailures: 3,
	})

	poll := worker.Spec{
		Kind:   "poll",
		Config: pollCfg,
		RunnerSpec: worker.RunnerSpec{
			Source:    src,
			Transform: tfm,
			Sink:      snk,
		},
	}

	workers := map[string]worker.Spec{"test": poll}
	control.BuildWorkers(workers)
	control.Run(context.Background(), workers)
}
