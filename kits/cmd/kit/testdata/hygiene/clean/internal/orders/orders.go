package orders

import "example.com/clean/internal/accounts"

// Place records an order in the background, through the edge to accounts.
func Place(done chan<- string) {
	go func() { done <- accounts.Name() }()
}
