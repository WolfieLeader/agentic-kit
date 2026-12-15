//go:build integration

package accounts_test

import (
	"testing"

	"go.uber.org/goleak"
)

// The leak check is behind a tag, so the unit lane never runs it.
func TestMain(m *testing.M) { goleak.VerifyTestMain(m) }
