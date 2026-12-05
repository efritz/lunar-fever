package linters

import (
	"os"
	"path/filepath"
	"slices"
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
		module + "internal/game/world",
		module + "internal/game/client/editor",
	}},
	{"package_state", packageStateLinter, []string{
		module + "internal/game/state",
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

func TestParseDeterministicPackages(t *testing.T) {
	doc := "## Layers\n\n### One\n\n**Packages:** `a/b`, `a/c/`.\n**Deterministic:** yes\n\n" +
		"### Two\n\n**Packages:** `d`, `e`.\n**Deterministic:** `e`\n\n" +
		"### Three\n\n**Packages:** `f`.\n\n## Other\n\n**Deterministic:** `g`\n"

	got := parseDeterministicPackages(doc)
	want := []string{module + "a/b", module + "a/c", module + "e"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// The linter must fail, and not cover nothing, when it cannot learn what to cover.
func TestDeterministicPackagesFailLoudly(t *testing.T) {
	t.Run("no document", func(t *testing.T) {
		if _, err := loadDeterministicPackages(t.TempDir()); err == nil {
			t.Error("expected an error when no docs/reference/layering.md is above the package")
		}
	})

	t.Run("no deterministic package", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "docs", "reference"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, layeringDoc), []byte("### One\n\n**Packages:** `a`.\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		if _, err := loadDeterministicPackages(dir); err == nil {
			t.Error("expected an error when the document marks nothing deterministic")
		}
	})

	t.Run("the game's document", func(t *testing.T) {
		packages, err := loadDeterministicPackages(".")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(packages, module+"internal/game/world") {
			t.Errorf("internal/game/world is not deterministic in %v", packages)
		}
	})
}
