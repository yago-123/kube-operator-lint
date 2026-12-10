// Package kubeoperatorlint makes the rules available as a golangci-lint module
// plugin.
package kubeoperatorlint

import (
	"strconv"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/yago-123/kube-operator-lint/analyzers"
	kol04 "github.com/yago-123/kube-operator-lint/analyzers/kol04"
	kol05 "github.com/yago-123/kube-operator-lint/analyzers/kol05"
)

func init() {
	// Register each rule separately so projects can enable and suppress KOLs
	// using golangci-lint's normal per-linter controls.
	for _, rule := range analyzers.Rules() {
		register.Plugin(rule.ID, pluginFor(rule.Analyzer))
	}
}

// pluginFor applies module-plugin settings to a fresh analyzer when needed.
func pluginFor(analyzer *analysis.Analyzer) register.NewPlugin {
	var newWithCRDs func(bool) *analysis.Analyzer
	switch analyzer {
	case kol04.Analyzer:
		newWithCRDs = kol04.NewAnalyzer
	case kol05.Analyzer:
		newWithCRDs = kol05.NewAnalyzer
	}

	return func(rawSettings any) (register.LinterPlugin, error) {
		configured := analyzer
		if newWithCRDs != nil && rawSettings != nil {
			settings, err := register.DecodeSettings[map[string]bool](rawSettings)
			if err != nil {
				return nil, err
			}
			configured = newWithCRDs(true)
			for name, disabled := range settings {
				if flagErr := configured.Flags.Set(name, strconv.FormatBool(disabled)); flagErr != nil {
					return nil, flagErr
				}
			}
		}
		return &Plugin{analyzers: []*analysis.Analyzer{configured}}, nil
	}
}

// Plugin exposes one KOL rule through golangci-lint.
type Plugin struct {
	analyzers []*analysis.Analyzer
}

// BuildAnalyzers returns the analyzers assigned to this golangci-lint entry.
func (p *Plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return p.analyzers, nil
}

// GetLoadMode tells golangci-lint which package data the rules need.
func (*Plugin) GetLoadMode() string {
	// Type information lets us distinguish Kubernetes APIs from unrelated code
	// with the same names.
	return register.LoadModeTypesInfo
}
