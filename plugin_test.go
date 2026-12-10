package kubeoperatorlint_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	_ "github.com/yago-123/kube-operator-lint"
	clientinreconcile "github.com/yago-123/kube-operator-lint/analyzers/kol01"
	unconditionalrequeue "github.com/yago-123/kube-operator-lint/analyzers/kol02"
	statusupdate "github.com/yago-123/kube-operator-lint/analyzers/kol03"
	reconcilerbac "github.com/yago-123/kube-operator-lint/analyzers/kol04"
	setupmanagerrbac "github.com/yago-123/kube-operator-lint/analyzers/kol05"
	splitrbac "github.com/yago-123/kube-operator-lint/analyzers/kol06"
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
		{name: "kol04", analyzer: reconcilerbac.Analyzer},
		{name: "kol05", analyzer: setupmanagerrbac.Analyzer},
		{name: "kol06", analyzer: splitrbac.Analyzer},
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

func TestRBACPluginCRDSettings(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"kol04", "kol05"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			factory, err := register.GetPlugin(name)
			if err != nil {
				t.Fatal(err)
			}

			// Creating another plugin with CRD coverage disabled must leave
			// the enabled instance configured for CRD analysis.
			enabled := configuredRBACAnalyzer(t, factory, map[string]any{"disable-crds": false})
			disabled := configuredRBACAnalyzer(t, factory, map[string]any{"disable-crds": true})
			if len(enabled.Requires) != 1 || enabled.Requires[0].Name != "crdresources" {
				t.Fatalf("disable-crds=false requires %v, want the CRD resolver", enabled.Requires)
			}
			if len(disabled.Requires) != 0 {
				t.Fatalf("disable-crds=true requires %v, want no prerequisites", disabled.Requires)
			}
			filters := map[string]any{"disable-native-types": true, "disable-crds-without-explicit-markers": true}
			explicit := configuredRBACAnalyzer(t, factory, filters)
			for flag := range filters {
				if explicit.Flags.Lookup(flag).Value.String() != "true" || enabled.Flags.Lookup(flag).Value.String() != "false" {
					t.Fatalf("%s was not applied independently to this instance", flag)
				}
			}
		})
	}
}

func configuredRBACAnalyzer(t *testing.T, factory register.NewPlugin, settings map[string]any) *analysis.Analyzer {
	t.Helper()
	plugin, err := factory(settings)
	if err != nil {
		t.Fatal(err)
	}
	built, err := plugin.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	if len(built) != 1 {
		t.Fatalf("expected one analyzer, got %v", built)
	}
	return built[0]
}

// TestRBACSingleFilters runs each flag alone on the same fixtures as the combined filter.
func TestRBACSingleFilters(t *testing.T) {
	for _, rule := range []struct {
		id               string
		nativeDisabled   []string
		unmarkedDisabled []string
	}{
		{
			id: "kol04",
			nativeDisabled: []string{
				"missing RBAC permission: create widgets.example.com/widget-configs",
				"missing RBAC permission: update widgets.example.com/defaultwidgets",
				"RBAC permission unused by Reconcile: delete widgets.example.com/widget-configs",
				"RBAC permission unused by Reconcile: delete widgets.example.com/defaultwidgets",
			},
			unmarkedDisabled: []string{
				"missing RBAC permission: create widgets.example.com/widget-configs",
				"missing RBAC permission: create pods",
				"RBAC permission unused by Reconcile: delete widgets.example.com/widget-configs",
				"RBAC permission unused by Reconcile: delete pods",
			},
		},
		{
			id: "kol05",
			nativeDisabled: []string{
				"watch widgets.example.com/gadget-registrations",
				"list widgets.example.com/backuppolicies",
				"watch widgets.example.com/backuppolicies",
				"could not analyze RBAC for CRD",
			},
			unmarkedDisabled: []string{
				"watch widgets.example.com/gadget-registrations",
				"list pods",
				"watch pods",
			},
		},
	} {
		t.Run(rule.id, func(t *testing.T) {
			factory, err := register.GetPlugin(rule.id)
			if err != nil {
				t.Fatal(err)
			}
			pkgs, err := packages.Load(&packages.Config{
				Context: t.Context(), Dir: filepath.Join("analyzers", rule.id, "testdata"), Mode: packages.LoadAllSyntax,
			}, "./src/"+rule.id+"/filtered")
			if err != nil {
				t.Fatal(err)
			}
			if len(pkgs) != 1 || packages.PrintErrors(pkgs) != 0 {
				t.Fatal("failed to load the filtered fixture")
			}
			for flag, want := range map[string][]string{
				"disable-native-types":                  rule.nativeDisabled,
				"disable-crds-without-explicit-markers": rule.unmarkedDisabled,
			} {
				t.Run(flag, func(t *testing.T) {
					analyzer := configuredRBACAnalyzer(t, factory, map[string]any{flag: true})
					checkRBACDiagnostics(t, analyzer, pkgs, want)
				})
			}
		})
	}
}

// checkRBACDiagnostics matches the findings from one analyzer on a single fixture package.
func checkRBACDiagnostics(t *testing.T, analyzer *analysis.Analyzer, pkgs []*packages.Package, want []string) {
	t.Helper()
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, pkgs, nil)
	if err != nil {
		t.Fatal(err)
	}
	action := graph.Roots[0]
	if action.Err != nil {
		t.Fatal(action.Err)
	}
	var got []string
	for _, diag := range action.Diagnostics {
		got = append(got, diag.Message)
	}
	if len(got) != len(want) {
		t.Errorf("got %d diagnostics, want %d: %v", len(got), len(want), got)
	}
	for _, expected := range want {
		if !slices.ContainsFunc(got, func(msg string) bool { return strings.Contains(msg, expected) }) {
			t.Errorf("missing diagnostic containing %q in %v", expected, got)
		}
	}
}
