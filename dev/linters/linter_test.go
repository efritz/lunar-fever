package linters

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis/analysistest"
)

// Fixtures live under testdata/src/<import path>. Those that import a stub of one of the
// game's internal packages must sit under the game's module path, or the go command's
// internal-package rule rejects the import. See README.md for how to add one.
var analyzerTests = []struct {
	name     string
	plugin   register.LinterPlugin
	patterns []string
}{
	{"telemetry_span_end", telemetrySpanEndLinter, []string{module + "spans"}},
	{"telemetry_span_name", telemetrySpanNameLinter, []string{module + "spannames"}},
	{"component_lookup", componentLookupLinter, []string{module + "lookups"}},
	{"simulation_determinism", simulationDeterminismLinter, []string{
		module + "internal/gameplay/world",
		module + "internal/gameplay/maps/editor",
	}},
	{"package_state", packageStateLinter, []string{
		module + "internal/gameplay/state",
		module + "internal/engine/state",
	}},
}

func TestAnalyzers(t *testing.T) {
	for _, tt := range analyzerTests {
		t.Run(tt.name, func(t *testing.T) {
			analyzers, err := tt.plugin.BuildAnalyzers()
			if err != nil {
				t.Fatalf("building analyzers: %v", err)
			}
			if len(analyzers) != 1 || analyzers[0].Name != tt.name {
				t.Fatalf("expected one analyzer named %s", tt.name)
			}

			analysistest.Run(t, analysistest.TestData(), analyzers[0], tt.patterns...)
		})
	}
}
