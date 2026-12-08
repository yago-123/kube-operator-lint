package main

import (
	"os"
	"slices"

	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/yago-123/kube-operator-lint/analyzers"
)

func main() {
	// Put opt-in defaults before the user's flags so an explicit true overrides them.
	for _, rule := range analyzers.Rules() {
		if rule.OptIn {
			os.Args = slices.Insert(os.Args, 1, "-"+rule.Analyzer.Name+"=false")
		}
	}
	// Let multichecker handle flags and package loading for the shared rules.
	multichecker.Main(analyzers.All()...)
}
