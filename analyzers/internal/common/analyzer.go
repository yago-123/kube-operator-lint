package common

import (
	"strconv"

	"golang.org/x/tools/go/analysis"
)

const disableCRDsFlag = "disable-crds"

// NewRBACAnalyzer creates a configurable RBAC rule for one controller entry point.
func NewRBACAnalyzer(id, name, doc string, check func(RBACChecker, *analysis.Pass), checkCRDs bool) *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: name,
		Doc:  doc,
		Run: func(pass *analysis.Pass) (any, error) {
			resources, _ := pass.ResultOf[CRDResources].(ResourceResolver)
			check(RBACChecker{
				CRDs:    resources,
				Prefix:  id + "-" + name + ": ",
				docsURL: "https://pkg.go.dev/github.com/yago-123/kube-operator-lint/analyzers/" + id + "#hdr-Unresolved_CRDs",
			}, pass)
			return nil, nil
		},
	}

	// The driver parses flags before building the analysis graph. Only add
	// the CRD prerequisite when the rule is configured to read CRD markers.
	configureCRDs := func(enabled bool) {
		analyzer.Requires = nil
		if enabled {
			analyzer.Requires = []*analysis.Analyzer{CRDResources}
		}
	}
	configureCRDs(checkCRDs)
	analyzer.Flags.BoolFunc(disableCRDsFlag, "skip RBAC checks for custom resources", func(value string) error {
		disabled, err := strconv.ParseBool(value)
		if err != nil {
			return err
		}
		configureCRDs(!disabled)
		return nil
	})
	return analyzer
}
