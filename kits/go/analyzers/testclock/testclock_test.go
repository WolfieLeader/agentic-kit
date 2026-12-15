package testclock_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/WolfieLeader/agentic-kit/kits/go/analyzers/testclock"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	analysistest.Run(t, analysistest.TestData(), testclock.Analyzer, "a", "a/integration", "test/e2e/apps")
}
