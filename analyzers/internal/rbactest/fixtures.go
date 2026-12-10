// Package rbactest runs the shared fixture scenarios for the RBAC analyzers.
package rbactest

import (
	"os/exec"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// Run checks the default and filtered configurations against a rule's fixture packages.
func Run(t *testing.T, fixtures string, defaultAnalyzer *analysis.Analyzer, newAnalyzer func(bool) *analysis.Analyzer) {
	t.Helper()
	testdata := analysistest.TestData()

	// Use controller-runtime's real interfaces so the fixtures exercise API
	// identity instead of local lookalikes.
	download := exec.CommandContext(t.Context(), "go", "mod", "download")
	download.Dir = testdata
	if output, err := download.CombinedOutput(); err != nil {
		t.Fatalf("download fixture dependencies: %v\n%s", err, output)
	}

	analysistest.Run(t, testdata, defaultAnalyzer, fixtures+"/cases/...", fixtures+"/crds/...")

	t.Run("CRDsDisabled", func(t *testing.T) {
		analyzer := newAnalyzer(true)
		if err := analyzer.Flags.Set("disable-crds", "true"); err != nil {
			t.Fatal(err)
		}
		analysistest.Run(t, testdata, analyzer, fixtures+"/builtinonly")
	})

	t.Run("ExplicitCRDsOnly", func(t *testing.T) {
		analyzer := newAnalyzer(true)
		for _, name := range []string{"disable-native-types", "disable-crds-without-explicit-markers"} {
			if err := analyzer.Flags.Set(name, "true"); err != nil {
				t.Fatal(err)
			}
		}
		analysistest.Run(t, testdata, analyzer, fixtures+"/filtered")
	})
}
