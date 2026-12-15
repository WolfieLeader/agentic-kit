package orders_test

import (
	"testing"

	leak "go.uber.org/goleak"

	"example.com/clean/internal/orders"
)

func TestMain(m *testing.M) { leak.VerifyTestMain(m) }

func TestPlace(t *testing.T) {
	done := make(chan string, 1)
	orders.Place(done)

	if got := <-done; got != "ada" {
		t.Errorf("got %q", got)
	}
}
