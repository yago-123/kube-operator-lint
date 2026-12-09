package reconcilerbac_test

import (
	"os/exec"
	"testing"

	reconcilerbac "github.com/yago-123/kube-operator-lint/analyzers/kol04"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestKOL04ReconcileRBAC(t *testing.T) {
	testdata := analysistest.TestData()

	// Use controller-runtime's real interfaces so the fixtures exercise API
	// identity instead of local lookalikes.
	download := exec.CommandContext(t.Context(), "go", "mod", "download")
	download.Dir = testdata
	if output, err := download.CombinedOutput(); err != nil {
		t.Fatalf("download fixture dependencies: %v\n%s", err, output)
	}

	analysistest.Run(t, testdata, reconcilerbac.Analyzer, "./src/kol04/cases/...", "./src/kol04/crds/...")

	t.Run("CRDsDisabled", func(t *testing.T) {
		analyzer := reconcilerbac.NewAnalyzer(true)
		if err := analyzer.Flags.Set("disable-crds", "true"); err != nil {
			t.Fatal(err)
		}
		analysistest.Run(t, testdata, analyzer, "./src/kol04/builtinonly")
	})

	t.Run("ExplicitCRDsOnly", func(t *testing.T) {
		analyzer := reconcilerbac.NewAnalyzer(true)
		for _, name := range []string{"disable-native-types", "disable-crds-without-explicit-markers"} {
			if err := analyzer.Flags.Set(name, "true"); err != nil {
				t.Fatal(err)
			}
		}
		analysistest.Run(t, testdata, analyzer, "./src/kol04/filtered")
	})
}
