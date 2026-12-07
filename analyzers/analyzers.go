// Package analyzers keeps the CLI and golangci-lint using the same set of rules.
package analyzers

import (
	"golang.org/x/tools/go/analysis"

	kol01 "github.com/yago-123/kube-operator-lint/analyzers/kol01"
	kol02 "github.com/yago-123/kube-operator-lint/analyzers/kol02"
	kol03 "github.com/yago-123/kube-operator-lint/analyzers/kol03"
)

// Rule pairs an analyzer with its stable KOL ID and configuration tags.
type Rule struct {
	ID       string
	Analyzer *analysis.Analyzer
	Tags     []string
}

// Rules returns the registered rules in KOL order.
func Rules() []Rule {
	return []Rule{
		{ID: "kol01", Analyzer: kol01.Analyzer, Tags: []string{"reconcile", "client"}},
		{ID: "kol02", Analyzer: kol02.Analyzer, Tags: []string{"reconcile", "requeue"}},
		{ID: "kol03", Analyzer: kol03.Analyzer, Tags: []string{"client", "status"}},
	}
}

// All returns the available analyzers for the standalone runner.
func All() []*analysis.Analyzer {
	rules := Rules()
	result := make([]*analysis.Analyzer, 0, len(rules))
	for _, rule := range rules {
		result = append(result, rule.Analyzer)
	}
	return result
}
