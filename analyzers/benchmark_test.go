package analyzers_test

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/yago-123/kube-operator-lint/analyzers"
)

// BenchmarkOperator measures the analyzers after loading one operator's packages.
func BenchmarkOperator(b *testing.B) {
	excluded := strings.Fields(os.Getenv("KOL_EVAL_EXCLUDE"))
	pkgs := loadOperator(b)

	compare := os.Getenv("KOL_EVAL_COMPARE_FLAG")
	var group []*analysis.Analyzer
	for _, rule := range analyzers.Rules() {
		if slices.Contains(excluded, rule.ID) {
			continue
		}
		if compare == "" {
			benchmarkAnalyzers(b, rule.ID+"-"+rule.Analyzer.Name, pkgs, rule.Analyzer)
			continue
		}
		if rule.Analyzer.Flags.Lookup(compare) != nil {
			group = append(group, rule.Analyzer)
		}
	}
	if compare == "" {
		return
	}
	if len(group) == 0 {
		b.Fatalf("no selected rule has the flag %q", compare)
	}

	// Run the group in one analysis graph so shared prerequisites are counted once.
	for _, enabled := range []bool{false, true} {
		value := strconv.FormatBool(enabled)
		for _, analyzer := range group {
			if err := analyzer.Flags.Set(compare, value); err != nil {
				b.Fatal(err)
			}
		}
		benchmarkAnalyzers(b, compare+"="+value, pkgs, group...)
	}
}

func benchmarkAnalyzers(b *testing.B, name string, pkgs []*packages.Package, rules ...*analysis.Analyzer) {
	b.Run(name, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			graph, err := checker.Analyze(rules, pkgs, nil)
			if err != nil {
				b.Fatal(err)
			}
			for _, root := range graph.Roots {
				if root.Err != nil {
					b.Fatal(root.Err)
				}
			}
		}
	})
}

func loadOperator(b *testing.B) []*packages.Package {
	b.Helper()
	dir := os.Getenv("KOL_EVAL_PROJECT_DIR")
	if dir == "" {
		b.Skip("use an eval benchmark task to select an operator")
	}
	patterns := strings.Fields(os.Getenv("KOL_EVAL_PACKAGES"))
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
