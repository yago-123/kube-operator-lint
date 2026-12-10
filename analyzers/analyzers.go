// Package analyzers keeps the CLI and golangci-lint using the same set of rules.
package analyzers

import (
	"golang.org/x/tools/go/analysis"

	kol01 "github.com/yago-123/kube-operator-lint/analyzers/kol01"
	kol02 "github.com/yago-123/kube-operator-lint/analyzers/kol02"
	kol03 "github.com/yago-123/kube-operator-lint/analyzers/kol03"
	kol04 "github.com/yago-123/kube-operator-lint/analyzers/kol04"
	kol05 "github.com/yago-123/kube-operator-lint/analyzers/kol05"
	kol06 "github.com/yago-123/kube-operator-lint/analyzers/kol06"
)

// Rule pairs an analyzer with its stable KOL ID and activation policy.
type Rule struct {
	ID       string
	Analyzer *analysis.Analyzer
	OptIn    bool
}

// Rules returns the registered rules in KOL order. New rules run by default
// in the standalone CLI unless explicitly marked OptIn.
func Rules() []Rule {
	return []Rule{
		{ID: "kol01", Analyzer: kol01.Analyzer},
		{ID: "kol02", Analyzer: kol02.Analyzer},
		{ID: "kol03", Analyzer: kol03.Analyzer},
		{ID: "kol04", Analyzer: kol04.Analyzer},
		{ID: "kol05", Analyzer: kol05.Analyzer},
		{ID: "kol06", Analyzer: kol06.Analyzer},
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
