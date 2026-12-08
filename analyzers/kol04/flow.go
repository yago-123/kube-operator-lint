package reconcilerbac

import (
	"go/ast"
	"go/token"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/common"
)

// inspect looks for client and helper calls within a reachable CFG node.
func (s *fileScan) inspect(root ast.Node, caller token.Pos) {
	ast.Inspect(root, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			// A callback body may run later or never. Its effects are unknown.
			s.uncertain = true
			return false
		case *ast.CallExpr:
			s.call(node, caller)
		case *ast.BinaryExpr:
			if s.skipsRightOperand(node) {
				// Visit the left side explicitly before stopping the AST walk here.
				s.inspect(node.X, caller)
				return false
			}
		}
		return true
	})
}

func (s *fileScan) skipsRightOperand(expr *ast.BinaryExpr) bool {
	value, known := common.ConstantBool(s.info.Types[expr.X].Value)
	return known && (expr.Op == token.LAND && !value || expr.Op == token.LOR && value)
}
