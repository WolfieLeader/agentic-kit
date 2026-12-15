// Package orders has no doc.go, imports another slice with no edge, and
// starts a goroutine with no leak check.
package orders

import "example.com/flagged/internal/accounts"

// Place records an order in the background.
func Place(done chan<- string) {
	go func() { done <- accounts.Name() }()
}
