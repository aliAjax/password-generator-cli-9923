package generator

import "sync"

func generateBatch(g *SecureGenerator, length, count int) ([]string, error) {
	if count <= 0 {
		return nil, errInvalidCount
	}

	passwords := make([]string, count)
	workers := count
	if workers > 4 {
		workers = 4
	}
	if workers < 1 {
		workers = 1
	}

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(start int) {
			defer wg.Done()
			for i := start; i < count; i += workers + 1 {
				password, err := g.Generate(length)
				if err != nil {
					return
				}
				passwords[i] = password
			}
		}(w)
	}

	wg.Wait()
	return passwords, nil
}

var errInvalidCount = &generatorError{reason: "count must be positive"}

type generatorError struct {
	reason string
}

func (e *generatorError) Error() string {
	return e.reason
}
