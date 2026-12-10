package main

import (
	"os"
	"slices"

	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/yago-123/kube-operator-lint/analyzers"
)

func main() {
	// Help lists every available rule, including those disabled by default.
	showHelp := len(os.Args) > 1 && os.Args[1] == "help"
	// Put opt-in defaults before the user's flags so an explicit true overrides them.
	for _, rule := range analyzers.Rules() {
		if rule.OptIn && !showHelp {
			os.Args = slices.Insert(os.Args, 1, "-"+rule.Analyzer.Name+"=false")
		}
	}
	// Let multichecker handle flags and package loading for the shared rules.
	multichecker.Main(analyzers.All()...)
}
