package refdir

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
)

func visitInspectorResult(pass *analysis.Pass, printer Printer, inspect *inspector.Inspector) {
	v := visitor{
		pass:    pass,
		printer: printer,
	}
	v.handleInspectorResult(inspect)
}

type visitor struct {
	// deps
	pass    *analysis.Pass
	printer Printer

	// state
	funcDecl       *ast.FuncDecl
	recvType       *types.TypeName
	beforeFuncType bool
	currentFunc    *types.Func
	funcRefGraph   funcRefGraph
}

func (v *visitor) handleInspectorResult(inspect *inspector.Inspector) {
	inspect.Nodes(nil, v.handleNode)

	checkFuncRefs(v.funcRefGraph, v.printer, func(at *ast.Ident, to token.Pos) {
		v.check(at, to, Func)
	})
}

func (v *visitor) handleNode(node ast.Node, push bool) (proceed bool) {
	if !push {
		if v.funcDecl == node {
			v.funcDecl = nil
			v.recvType = nil
			v.currentFunc = nil
		}
		return true
	}

	switch typedNode := node.(type) {
	case *ast.File:
		return v.handleFile(typedNode)

	case *ast.FuncDecl:
		return v.handleFuncDecl(typedNode)

	case *ast.FuncType:
		return v.handleFuncType(typedNode)

	case *ast.Ident:
		return v.handleIdent(typedNode)
	}

	return true
}

func (v *visitor) handleFile(node *ast.File) bool {
	if ast.IsGenerated(node) {
		v.printer.Info(node.Pos(), "skipping generated file")
		return false
	}

	return true
}

func (v *visitor) handleFuncDecl(node *ast.FuncDecl) bool {
	if v.funcDecl == nil {
		v.funcDecl = node
		v.beforeFuncType = true
		v.currentFunc = v.pass.TypesInfo.Defs[v.funcDecl.Name].(*types.Func).Origin()
	}

	return true
}

func (v *visitor) handleFuncType(_ *ast.FuncType) bool {
	v.beforeFuncType = false

	return true
}

func (v *visitor) handleIdent(node *ast.Ident) bool {
	switch def := v.pass.TypesInfo.Uses[node].(type) {
	case *types.Var:
		v.handleVarRef(node, def)

	case *types.Const:
		v.handleConstRef(node, def)

	case *types.Func:
		v.handleFuncRef(node, def)

	case *types.TypeName:
		v.handleTypeNameRef(node, def)

	default:
		v.printer.Info(node.Pos(), fmt.Sprintf("unexpected ident def type %T for %q", def, node.Name))
	}

	return true
}

func (v *visitor) handleVarRef(node *ast.Ident, def *types.Var) {
	def = def.Origin()
	switch {
	case def.IsField():
		v.printer.Info(node.Pos(), fmt.Sprintf("skipping var ident %s for field %s", node.Name, v.pass.Fset.Position(def.Pos())))
	case def.Parent() != def.Pkg().Scope():
		v.printer.Info(node.Pos(), fmt.Sprintf("skipping var ident %s with inner parent scope %s", node.Name, v.pass.Fset.Position(def.Parent().Pos())))
	default:
		v.check(node, def.Pos(), Var)
	}
}

func (v *visitor) handleConstRef(node *ast.Ident, def *types.Const) {
	if def.Parent() != def.Pkg().Scope() {
		v.printer.Info(node.Pos(), fmt.Sprintf("skipping var ident %s with inner parent scope %s", node.Name, v.pass.Fset.Position(def.Parent().Pos())))
	} else {
		v.check(node, def.Pos(), Const)
	}
}

func (v *visitor) handleFuncRef(node *ast.Ident, def *types.Func) {
	def = def.Origin()
	if def.Parent() != nil && def.Parent() != def.Pkg().Scope() {
		v.printer.Info(node.Pos(), fmt.Sprintf("skipping func ident %s with inner parent scope %s", node.Name, v.pass.Fset.Position(def.Parent().Pos())))
	} else if isIfaceMethodCall(def) {
		v.check(node, def.Pos(), Iface)
	} else if v.currentFunc != nil && def == v.currentFunc {
		v.printer.Info(node.Pos(), fmt.Sprintf("skipping func ident %s as self-reference", node.Name))
	} else if ok, reason := shouldCompare(v.pass.Fset, node, def.Pos(), Func); !ok {
		v.printer.Info(node.Pos(), reason)
	} else if v.currentFunc != nil {
		v.funcRefGraph.add(node, v.currentFunc, def)
	} else {
		v.check(node, def.Pos(), Func)
	}
}

func (v *visitor) handleTypeNameRef(node *ast.Ident, def *types.TypeName) {
	if def.Parent() != def.Pkg().Scope() {
		v.printer.Info(node.Pos(), fmt.Sprintf("skipping type ident %s with inner parent scope %s", node.Name, v.pass.Fset.Position(def.Parent().Pos())))
		return
	}

	if _, ok := def.Type().Underlying().(*types.Interface); ok {
		v.check(node, def.Pos(), Iface)
		return
	}

	if v.funcDecl != nil && v.beforeFuncType {
		v.check(node, def.Pos(), RecvType)
		v.recvType = def
		return
	}

	if v.funcDecl != nil && v.recvType == def {
		// Reference to the receiver type within a method type or body
		return
	}

	v.check(node, def.Pos(), Type)
}

func (v *visitor) check(ref *ast.Ident, def token.Pos, kind RefKind) {
	checkRef(v.printer, v.pass.Fset, ref, def, kind)
}

func isIfaceMethodCall(def *types.Func) bool {
	if recv := def.Type().(*types.Signature).Recv(); recv != nil {
		if _, ok := recv.Type().Underlying().(*types.Interface); ok {
			return true
		}
	}
	return false
}
