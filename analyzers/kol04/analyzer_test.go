package reconcilerbac_test

import (
	"testing"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/rbactest"
	reconcilerbac "github.com/yago-123/kube-operator-lint/analyzers/kol04"
)

func TestKOL04ReconcileRBAC(t *testing.T) {
	rbactest.Run(t, "./src/kol04", reconcilerbac.Analyzer, reconcilerbac.NewAnalyzer)
}
