package main

import "example.com/clean/internal/orders"

// The command wires the slices together, so it imports any of them.
func main() {
	done := make(chan string, 1)
	orders.Place(done)
	<-done
}
