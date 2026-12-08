package kubeoperatorlint_test

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	_ "github.com/yago-123/kube-operator-lint"
	clientinreconcile "github.com/yago-123/kube-operator-lint/analyzers/kol01"
	unconditionalrequeue "github.com/yago-123/kube-operator-lint/analyzers/kol02"
	statusupdate "github.com/yago-123/kube-operator-lint/analyzers/kol03"
	rbacpermissions "github.com/yago-123/kube-operator-lint/analyzers/kol04"
)

func TestKOLPlugins(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		analyzer *analysis.Analyzer
	}{
		{name: "kol01", analyzer: clientinreconcile.Analyzer},
		{name: "kol02", analyzer: unconditionalrequeue.Analyzer},
		{name: "kol03", analyzer: statusupdate.Analyzer},
		{name: "kol04", analyzer: rbacpermissions.Analyzer},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			factory, err := register.GetPlugin(test.name)
			if err != nil {
				t.Fatalf("find %s plugin: %v", test.name, err)
			}
			plugin, err := factory(nil)
			if err != nil {
				t.Fatalf("create %s plugin: %v", test.name, err)
			}

			analyzers, err := plugin.BuildAnalyzers()
			if err != nil {
				t.Fatalf("build %s analyzers: %v", test.name, err)
			}
			if len(analyzers) != 1 || analyzers[0] != test.analyzer {
				t.Fatalf("%s returned unexpected analyzers: %v", test.name, analyzers)
			}
			if plugin.GetLoadMode() != register.LoadModeTypesInfo {
				t.Fatalf("%s load mode = %q, want %q", test.name, plugin.GetLoadMode(), register.LoadModeTypesInfo)
			}
		})
	}
}
