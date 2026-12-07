package common

import "go/constant"

// ConstantBool reports whether the type checker knows a boolean value.
func ConstantBool(value constant.Value) (bool, bool) {
	if value == nil || value.Kind() != constant.Bool {
		return false, false
	}
	return constant.BoolVal(value), true
}
