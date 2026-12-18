// Command refdir runs the refdir analyzer as a standalone tool.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"go/token"
	"io"
	"log"
	"maps"
	"os"
	"runtime/debug"
	"slices"
	"sort"
	"strings"

	"github.com/devnev/refdir/analysis/refdir"
	colors "github.com/devnev/refdir/analysis/refdir/color"

	"golang.org/x/term"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/analysis/unitchecker"
	"golang.org/x/tools/go/packages"
)

func main() {
	log.SetFlags(0)
	refdir.Analyzer.Flags.VisitAll(func(f *flag.Flag) {
		flag.Var(f.Value, f.Name, f.Usage)
	})
	color := flag.Bool("color", term.IsTerminal(int(os.Stdout.Fd())), "colorize output")
	printJSON := flag.Bool("json", false, "emit JSON output")
	printFlags := flag.Bool("flags", false, "print flags as JSON and exit")
	flag.Var(versionFlag{}, "V", "print version and exit")
	flag.Parse()
	args := flag.Args()

	if *printFlags {
		printFlagsAndExit()
	}

	if len(args) == 0 {
		flag.PrintDefaults()
		os.Exit(1)
	}

	analyzers := []*analysis.Analyzer{refdir.Analyzer}
	if err := analysis.Validate(analyzers); err != nil {
		log.Fatal(err)
	}

	if len(args) == 1 && strings.HasSuffix(args[0], ".cfg") {
		unitchecker.Run(args[0], analyzers)
		panic("unreachable")
	}

	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax}, args...)
	if err != nil {
		log.Fatal(err)
	}
	packages.PrintErrors(pkgs)
	if len(pkgs) == 0 {
		log.Fatalf("no packages")
	}

	graph, err := checker.Analyze(analyzers, pkgs, nil)
	if err != nil {
		log.Fatal(err)
	}

	diagKeys, haveErrs, haveMsgs := gatherDiags(graph)

	if *printJSON {
		if err := graph.PrintJSON(os.Stdout); err != nil {
			log.Fatal(err)
		}
		exitWithCode(haveErrs, haveMsgs)
	}

	printDiags(diagKeys, *color)

	exitWithCode(haveErrs, haveMsgs)
}

type diagKey struct {
	Pos      token.Pos
	Position token.Position
	Message  string
	Category string
}

func gatherDiags(graph *checker.Graph) (diags []diagKey, haveErrs bool, haveMsgs bool) {
	diagSet := map[diagKey]struct{}{}

	for act := range graph.All() {
		if act.Err != nil {
			log.Printf("refdir: %v", act.Err)
			haveErrs = true
			continue
		}
		if !act.IsRoot {
			continue
		}
		for _, diag := range act.Diagnostics {
			haveMsgs = haveMsgs || diag.Category == ""
			diagSet[diagKey{
				Pos:      diag.Pos,
				Position: act.Package.Fset.Position(diag.Pos),
				Message:  diag.Message,
				Category: diag.Category,
			}] = struct{}{}
		}
	}

	diags = slices.Collect(maps.Keys(diagSet))
	return diags, haveErrs, haveMsgs
}

func printFlagsAndExit() {
	type flagInfo struct {
		Name  string `json:"Name"`
		Bool  bool   `json:"Bool"`
		Usage string `json:"Usage"`
	}
	var flags []flagInfo
	refdir.Analyzer.Flags.VisitAll(func(f *flag.Flag) {
		isBool, ok := f.Value.(interface{ IsBoolFlag() bool })
		flags = append(flags, flagInfo{f.Name, ok && isBool.IsBoolFlag(), f.Usage})
	})
	data, err := json.MarshalIndent(flags, "", "\t")
	if err != nil {
		log.Fatalf("failed to marshal json flags: %v", err)
	}
	fmt.Println(string(data))
	os.Exit(0)
}

func printDiags(diags []diagKey, color bool) {
	sort.Slice(diags, func(i, j int) bool {
		a, b := diags[i], diags[j]
		if a.Position.Filename != b.Position.Filename {
			return a.Position.Filename < b.Position.Filename
		}
		return a.Pos < b.Pos
	})

	colorMap := map[string]colors.Color{
		"":                  colors.Red,
		refdir.CategoryInfo: colors.Gray,
		refdir.CategoryOK:   colors.Green,
	}
	for _, dk := range diags {
		msg := dk.Message
		if color {
			msg = colors.Colorize(colorMap[dk.Category], msg)
		}
		pos := dk.Position
		fmt.Printf("%s:%d:%d: %s\n", pos.Filename, pos.Line, pos.Column, msg)
	}
}

const exitIssuesFound = 3

func exitWithCode(haveErrs, haveMsgs bool) {
	if haveErrs {
		os.Exit(1)
	}
	if haveMsgs {
		os.Exit(exitIssuesFound)
	}
	os.Exit(0)
}

type versionFlag struct{}

func (versionFlag) IsBoolFlag() bool { return true }
func (versionFlag) String() string   { return "" }
func (versionFlag) Get() any         { return nil }
func (versionFlag) Set(s string) error {
	version := "devel"
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		version = info.Main.Version
	}

	switch s {
	case "true":
		fmt.Printf("refdir version %s\n", version)
		os.Exit(0)
	case "full":
		break
	default:
		log.Fatalf("unsupported flag value: -V=%s (use -V or -V=full)", s)
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	f, err := os.Open(exe)
	if err != nil {
		log.Fatal(err)
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s version %s buildID=%02x\n", exe, version, h.Sum(nil))
	os.Exit(0)
	return nil
}
