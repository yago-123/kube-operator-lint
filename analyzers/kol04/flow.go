package rbacpermissions

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/cfg"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/common"
)

// walkBody starts at the entry block and follows only feasible edges when the
// compiler knows the value of an if or loop condition.
func (s *fileScan) walkBody(body *ast.BlockStmt, caller token.Pos) {
	graph := cfg.New(body, func(call *ast.CallExpr) bool {
		return typeutil.Callee(s.info, call) != types.Universe.Lookup("panic")
	})
	visited := make(map[*cfg.Block]bool)
	queue := []*cfg.Block{graph.Blocks[0]}
	for len(queue) != 0 {
		block := queue[0]
		queue = queue[1:]
		if visited[block] {
			continue
		}
		visited[block] = true
		for _, node := range block.Nodes {
			s.inspect(node, caller)
		}
		queue = append(queue, feasibleSuccessors(s.info, block)...)
	}
}

// The CFG puts the true edge first for if and for. Switch case expressions
// need the switch tag for comparison, so both of their edges remain possible.
func feasibleSuccessors(info *types.Info, block *cfg.Block) []*cfg.Block {
	if len(block.Succs) != 2 || len(block.Nodes) == 0 {
		return block.Succs
	}
	kind := block.Succs[0].Kind
	if kind != cfg.KindIfThen && kind != cfg.KindForBody {
		return block.Succs
	}
	expr, ok := block.Nodes[len(block.Nodes)-1].(ast.Expr)
	if !ok {
		return block.Succs
	}
	value, known := common.ConstantBool(info.Types[expr].Value)
	if !known {
		return block.Succs
	}
	if value {
		return block.Succs[:1]
	}
	return block.Succs[1:]
}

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
