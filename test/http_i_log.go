package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"uuid"

	"github.com/tedtasman/ripcurrent/internal/config"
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

	pollCfg, _ := json.Marshal(&worker.PollConfig{
		IntervalSeconds:    2,
		BackoffMaxSeconds:  10,
		BackoffMaxFailures: 3,
	})
	poll := config.WorkerSpec{
		Kind:   "poll",
		Config: pollCfg,
	}

	httpCfg, _ := json.Marshal(&source.HttpConfig{
		URL:     testServer.URL,
		Method:  "GET",
		Headers: map[string]string{},
	})
	src := config.SourceSpec{
		Kind:   "http",
		Config: httpCfg,
	}

	iCfg, _ := json.Marshal(&transform.IdentityConfig{})
	tfm := config.TransformSpec{
		Kind:   "identity",
		Config: iCfg,
	}

	logCfg, _ := json.Marshal(&sink.LogConfig{})
	sink := config.SinkSpec{
		Kind:   "log",
		Config: logCfg,
	}

	cfg := config.Stream{
		Name:          "test",
		WorkerSpec:    poll,
		SourceSpec:    src,
		TransformSpec: tfm,
		SinkSpec:      sink,
	}

	streams := []config.Stream{cfg}
	control.BuildWorkers(streams)
	control.Run(context.Background(), streams)
}
