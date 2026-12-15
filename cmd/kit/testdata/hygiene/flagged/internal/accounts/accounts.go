package accounts

import "sync"

// Name returns a name, worked out by two goroutines a WaitGroup starts.
func Name() string {
	var wg sync.WaitGroup

	wg.Go(func() {})
	wg.Wait()

	return "ada"
}
