package common

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/cfg"
	"golang.org/x/tools/go/types/typeutil"
)

// WalkReachable starts at the entry block and follows only feasible edges when the
// compiler knows the value of an if or loop condition.
func WalkReachable(info *types.Info, body *ast.BlockStmt, visit func(ast.Node)) {
	graph := cfg.New(body, func(call *ast.CallExpr) bool {
		// The CFG asks whether execution can continue after this call.
		return typeutil.Callee(info, call) != types.Universe.Lookup("panic")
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
			visit(node)
		}
		queue = append(queue, feasibleSuccessors(info, block)...)
	}
}

// feasibleSuccessors narrows the next blocks when an if or for has a constant
// condition. A switch case needs its tag for comparison, so keep both edges.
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
	value, known := ConstantBool(info.Types[expr].Value)
	if !known {
		return block.Succs
	}
	// The CFG puts the true edge first for if and for.
	if value {
		return block.Succs[:1]
	}
	return block.Succs[1:]
}
