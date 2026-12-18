package refdir

import (
	"go/token"

	"golang.org/x/tools/go/analysis"
)

const (
	CategoryInfo = "info"
	CategoryOK   = "ok"
)

type Printer struct {
	Pass    *analysis.Pass
	Verbose bool
}

func (p Printer) Error(pos token.Pos, msg string) {
	p.Pass.Report(analysis.Diagnostic{
		Pos:     pos,
		Message: msg,
	})
}

func (p Printer) Info(pos token.Pos, msg string) {
	if !p.Verbose {
		return
	}
	p.Pass.Report(analysis.Diagnostic{
		Pos:      pos,
		Category: CategoryInfo,
		Message:  msg,
	})
}

func (p Printer) Ok(pos token.Pos, msg string) {
	if !p.Verbose {
		return
	}
	p.Pass.Report(analysis.Diagnostic{
		Pos:      pos,
		Category: CategoryOK,
		Message:  msg,
	})
}
