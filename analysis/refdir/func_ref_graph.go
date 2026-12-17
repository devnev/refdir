package refdir

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"github.com/dominikbraun/graph"
)

type funcRef struct {
	at     *ast.Ident
	in, to *types.Func
}

type funcRefGraph struct {
	graph graph.Graph[*types.Func, *types.Func]
	refs  []funcRef
}

func (g *funcRefGraph) add(at *ast.Ident, in, to *types.Func) {
	if g.graph == nil {
		g.graph = graph.New(idFunc[*types.Func], graph.Directed())
	}

	_ = g.graph.AddVertex(in)
	_ = g.graph.AddVertex(to)
	_ = g.graph.AddEdge(in, to)
	g.refs = append(g.refs, funcRef{at, in, to})
}

func checkFuncRefs(
	refGraph funcRefGraph,
	printer Printer,
	checker func(at *ast.Ident, to token.Pos),
) {
	if len(refGraph.refs) == 0 {
		return
	}

	componentIDs := map[*types.Func]int{}
	components, _ := graph.StronglyConnectedComponents(refGraph.graph)
	for compIdx, comp := range components {
		for _, def := range comp {
			componentIDs[def] = compIdx
		}
	}
	for _, ref := range refGraph.refs {
		srcComp := componentIDs[ref.in]
		tgtComp := componentIDs[ref.to]
		if srcComp == tgtComp {
			printer.Info(ref.at.Pos(), fmt.Sprintf("skipping func ident reference %s in a recursive cycle", ref.at.Name))
			continue
		}
		checker(ref.at, ref.to.Pos())
	}
}

func idFunc[T any](v T) T { return v }
