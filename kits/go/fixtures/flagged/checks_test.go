package flagged

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSleeps(t *testing.T) {
	t.Parallel()
	time.Sleep(time.Millisecond) // want forbidigo
}

func TestCompares(t *testing.T) {
	t.Parallel()
	assert.Equal(t, true, Hex(Red) != "") // want testifylint
}

func TestSubtests(t *testing.T) { // want tparallel
	t.Run("one", func(t *testing.T) {
		t.Parallel()
	})
}

func TestEnvironment(t *testing.T) {
	os.Setenv("FLAGGED", "1") // want usetesting,errcheck
}

func ExampleHex() { // want testableexamples
	_ = Hex(Red)
}
