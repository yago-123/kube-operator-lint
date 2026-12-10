package setupmanagerrbac_test

import (
	"testing"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/rbactest"
	setupmanagerrbac "github.com/yago-123/kube-operator-lint/analyzers/kol05"
)

func TestKOL05SetupManagerRBAC(t *testing.T) {
	rbactest.Run(t, "./src/kol05", setupmanagerrbac.Analyzer, setupmanagerrbac.NewAnalyzer)
}
