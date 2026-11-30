package control

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/tedtasman/ripcurrent/internal/worker"
)

type entry struct {
	worker worker.Worker
	cancel context.CancelFunc
}

func Run(ctx context.Context, workerSpecs map[string]worker.Spec) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	workers, err := BuildWorkers(workerSpecs)
	if err != nil {
		return err
	}

	// start all only after successful build
	entries := startWorkers(ctx, workers)

	<-ctx.Done()

	for _, e := range entries {
		e.cancel()
	}
	for _, e := range entries {
		<-e.worker.Done()
	}
	return nil
}

func BuildWorkers(workerSpecs map[string]worker.Spec) ([]worker.Worker, error) {
	workers := make([]worker.Worker, 0, len(workerSpecs))
	for name, spec := range workerSpecs {
		w, err := worker.New(spec, name)
		if err != nil {
			return nil, fmt.Errorf("build worker %s: %w", name, err)
		}
		workers = append(workers, w)
	}
	return workers, nil
}

func startWorkers(ctx context.Context, workers []worker.Worker) []entry {
	entries := make([]entry, 0, len(workers))
	for _, w := range workers {
		wctx, cancel := context.WithCancel(ctx)
		entries = append(entries, entry{worker: w, cancel: cancel})
		go w.Start(wctx)
	}
	return entries
}
