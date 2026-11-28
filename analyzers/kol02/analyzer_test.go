package unconditionalrequeue_test

import (
	"os/exec"
	"testing"

	unconditionalrequeue "github.com/yago-123/kube-operator-lint/analyzers/kol02"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestKOL02UnconditionalRequeue(t *testing.T) {
	testdata := analysistest.TestData()

	// Download the real controller-runtime fixture dependency before analysistest
	// disables module downloads while loading the fixture packages.
	download := exec.CommandContext(t.Context(), "go", "mod", "download")
	download.Dir = testdata
	if output, err := download.CombinedOutput(); err != nil {
		t.Fatalf("download fixture dependencies: %v\n%s", err, output)
	}

	analysistest.Run(t, testdata, unconditionalrequeue.Analyzer, "./...")
}
