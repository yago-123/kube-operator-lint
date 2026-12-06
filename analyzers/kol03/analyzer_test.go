package statusupdate_test

import (
	"os/exec"
	"testing"

	statusupdate "github.com/yago-123/kube-operator-lint/analyzers/kol03"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestKOL03StatusUpdate(t *testing.T) {
	testdata := analysistest.TestData()

	// Use controller-runtime's real interfaces so the fixtures exercise API
	// identity instead of local lookalikes.
	download := exec.CommandContext(t.Context(), "go", "mod", "download")
	download.Dir = testdata
	if output, err := download.CombinedOutput(); err != nil {
		t.Fatalf("download fixture dependencies: %v\n%s", err, output)
	}

	analysistest.Run(t, testdata, statusupdate.Analyzer, "./...")
}
