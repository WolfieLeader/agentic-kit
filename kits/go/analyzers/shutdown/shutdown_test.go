package shutdown_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/WolfieLeader/agentic-kit/kits/go/analyzers/shutdown"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	analysistest.Run(t, analysistest.TestData(), shutdown.Analyzer, "a", "sigint", "sigsplit")
}
