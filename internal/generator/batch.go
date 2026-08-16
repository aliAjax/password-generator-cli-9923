package generator

import (
	"fmt"
	"runtime"
	"sync"
)

func generateBatch(g *SecureGenerator, length, count int) ([]string, error) {
	runner := newBatchRunner(g, length, count)
	return runner.run()
}

type batchRunner struct {
	generator *SecureGenerator
	length    int
	count     int
}

func newBatchRunner(generator *SecureGenerator, length, count int) *batchRunner {
	return &batchRunner{
		generator: generator,
		length:    length,
		count:     count,
	}
}

func (b *batchRunner) run() ([]string, error) {
	if b.count <= 0 {
		return nil, fmt.Errorf("count must be positive")
	}

	workers := b.workerCount()
	passwords := make([]string, b.count)
	errCh := make(chan error, workers)
	var wg sync.WaitGroup

	for start := 0; start < workers; start++ {
		wg.Add(1)
		go b.fillWorker(start, workers, passwords, errCh, &wg)
	}

	wg.Wait()
	close(errCh)
	if err := firstError(errCh); err != nil {
		return nil, err
	}
	return passwords, nil
}

func (b *batchRunner) workerCount() int {
	workers := runtime.NumCPU()
	if workers > b.count {
		workers = b.count
	}
	if workers < 1 {
		workers = 1
	}
	return workers
}

func (b *batchRunner) fillWorker(start, workers int, passwords []string, errCh chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := start; i < b.count; i += workers {
		password, err := b.generator.Generate(b.length)
		if err != nil {
			sendError(errCh, err)
			return
		}
		passwords[i] = password
	}
}

func sendError(errCh chan<- error, err error) {
	select {
	case errCh <- err:
	default:
	}
}

func firstError(errCh <-chan error) error {
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}
