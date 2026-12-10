//go:build ruleguard

package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

// noElse flags both forms of alternative branch, including if initializers.
func noElse(m dsl.Matcher) {
	m.Match(
		`if $*_ { $*_ } else { $*_ }`,
		`if $*_ { $*_ } else if $*_ { $*_ }`,
	).Report("use a guard clause or a switch to avoid else branches")
}
