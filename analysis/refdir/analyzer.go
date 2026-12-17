package refdir

import (
	"flag"
	"fmt"

	"github.com/devnev/refdir/analysis/refdir/color"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "refdir",
	Doc:      "Report potential reference-to-decleration ordering issues",
	Run:      run,
	Flags:    flag.FlagSet{},
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

var (
	verbose  bool
	colorize bool
)

type RefKind string

const (
	Func     RefKind = "func"
	Type     RefKind = "type"
	RecvType RefKind = "recvtype"
	Var      RefKind = "var"
	Const    RefKind = "const"
	Iface    RefKind = "iface"
)

var RefKinds = []RefKind{
	Func,
	Type,
	RecvType,
	Var,
	Const,
	Iface,
}

type Direction string

const (
	Down   Direction = "down"
	Up     Direction = "up"
	Ignore Direction = "ignore"
)

var Directions = []Direction{
	Down,
	Up,
	Ignore,
}

var RefOrder = map[RefKind]Direction{
	Func:     Down,
	Type:     Down,
	RecvType: Up,
	Var:      Down,
	Const:    Down,
	Iface:    Up,
}

func init() {
	Analyzer.Flags.BoolVar(&verbose, "verbose", false, `print all details`)
	Analyzer.Flags.BoolVar(&colorize, "color", true, `colorize terminal`)
	addDirectionFlag := func(kind RefKind, desc string) {
		Analyzer.Flags.Func(string(kind)+"-dir", fmt.Sprintf("%s (default %s)", desc, RefOrder[kind]), func(s string) error {
			switch dir := Direction(s); dir {
			case Down, Up, Ignore:
				RefOrder[kind] = dir
				return nil
			default:
				return fmt.Errorf("must be %s, %s, or %s", Up, Down, Ignore)
			}
		})
	}
	addDirectionFlag(Func, "direction of references to functions and methods")
	addDirectionFlag(Type, "direction of type references, excluding references to the receiver type")
	addDirectionFlag(RecvType, "direction of references to the receiver type")
	addDirectionFlag(Var, "direction of references to var declarations")
	addDirectionFlag(Const, "direction of references to const declarations")
	addDirectionFlag(Iface, "direction of references to interfaces and their methods")
}

func run(pass *analysis.Pass) (any, error) {
	inspectorResult := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	var printer Printer = SimplePrinter{Pass: pass}
	if colorize {
		printer = ColorPrinter{
			Pass:       pass,
			ColorError: color.Red,
			ColorInfo:  color.Gray,
			ColorOk:    color.Green,
		}
	}
	printer = VerbosePrinter{Verbose: verbose, Printer: printer}
	printer = &SortedPrinter{Pass: pass, Printer: printer}
	defer printer.Flush()

	visitInspectorResult(pass, printer, inspectorResult)

	return nil, nil
}
