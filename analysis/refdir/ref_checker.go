package refdir

import (
	"fmt"
	"go/ast"
	"go/token"
)


func checkRef(printer Printer, fset *token.FileSet, ref *ast.Ident, def token.Pos, kind RefKind) {
	if ok, reason := shouldCompare(fset, ref, def, kind); !ok {
		printer.Info(ref.Pos(), reason)
		return
	}

	if ok, reason := compare(fset, ref, def, kind); ok {
		printer.Ok(ref.Pos(), reason)
	} else {
		printer.Error(ref.Pos(), reason)
	}
}

func shouldCompare(fset *token.FileSet, ref *ast.Ident, def token.Pos, kind RefKind) (bool, string) {
	if !def.IsValid() {
		// So far only seen on calls to Error method of error interface
		return false, fmt.Sprintf("got invalid definition position for %q", ref.Name)
	}

	if RefOrder[kind] == Ignore {
		return false, fmt.Sprintf("%s reference %s ignored by options", kind, ref.Name)
	}

	if fset.File(ref.Pos()).Name() != fset.File(def).Name() {
		return false, fmt.Sprintf(`%s reference %s is to definition in separate file (%s)`, kind, ref.Name, fset.Position(def))
	}

	return true, ""
}

func compare(fset *token.FileSet, ref *ast.Ident, def token.Pos, kind RefKind) (bool, string) {
	refLine, defLine := fset.Position(ref.Pos()).Line, fset.Position(def).Line
	if refLine == defLine {
		return true, fmt.Sprintf(`%s reference %s is on same line as definition (%s)`, kind, ref.Name, fset.Position(def))
	}

	refBeforeDef := refLine < defLine
	order := "before"
	if !refBeforeDef {
		order = "after"
	}
	var message string
	if verbose {
		message = fmt.Sprintf(`%s reference %s is %s definition (%s)`, kind, ref.Name, order, fset.Position(def))
	} else {
		message = fmt.Sprintf(`%s reference %s is %s definition`, kind, ref.Name, order)
	}

	orderOk := refBeforeDef == (RefOrder[kind] == Down)
	return orderOk, message
}
