package splitrbac_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	splitrbac "github.com/yago-123/kube-operator-lint/analyzers/kol06"
)

func TestSplitRBAC(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), splitrbac.Analyzer, "markers")
}
