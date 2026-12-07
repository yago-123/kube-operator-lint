package analyzers_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/yago-123/kube-operator-lint/analyzers"
)

// BenchmarkOperator measures the analyzers after loading one operator's packages.
func BenchmarkOperator(b *testing.B) {
	dir := os.Getenv("KOL_EVAL_PROJECT_DIR")
	if dir == "" {
		b.Skip("use mise run eval-bench to select an operator")
	}
	patterns := strings.Fields(os.Getenv("KOL_EVAL_PACKAGES"))
	excluded := strings.Fields(os.Getenv("KOL_EVAL_EXCLUDE"))
	pkgs := loadPackages(b, dir, patterns...)

	for _, rule := range analyzers.Rules() {
		if slices.Contains(excluded, rule.ID) {
			continue
		}
		b.Run(rule.ID+"-"+rule.Analyzer.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				runAnalyzer(b, rule.Analyzer, pkgs)
			}
		})
	}
}

func loadPackages(b *testing.B, dir string, patterns ...string) []*packages.Package {
	b.Helper()
	cfg := &packages.Config{Dir: dir, Mode: packages.LoadAllSyntax}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		b.Fatal(err)
	}
	if len(pkgs) == 0 || packages.PrintErrors(pkgs) != 0 {
		b.Fatalf("could not load packages in %s", dir)
	}
	return pkgs
}

func runAnalyzer(b *testing.B, rule *analysis.Analyzer, pkgs []*packages.Package) {
	graph, err := checker.Analyze([]*analysis.Analyzer{rule}, pkgs, nil)
	if err != nil {
		b.Fatal(err)
	}
	for _, root := range graph.Roots {
		if root.Err != nil {
			b.Fatal(root.Err)
		}
	}
}
