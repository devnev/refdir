package refdir

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer_DefaultDirs(t *testing.T) {
	colorize = false
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get workdir: %v", err)
	}
	analysistest.Run(t, filepath.Join(wd, "testdata/analysistest"), Analyzer, "./defaultdirs/...")
}

func TestAnalyzer_IgnoredDirs(t *testing.T) {
	colorize = false
	defaultDir := RefOrder[Func]
	if err := Analyzer.Flags.Set("func-dir", "ignore"); err != nil {
		t.Fatalf("Failed to set func-dir flag: %v", err)
	}
	t.Cleanup(func() {
		if err := Analyzer.Flags.Set("func-dir", string(defaultDir)); err != nil {
			t.Errorf("Failed to restore func-dir flag: %v", err)
		}
	})
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get workdir: %v", err)
	}
	analysistest.Run(t, filepath.Join(wd, "testdata/analysistest"), Analyzer, "./ignoredirs/...")
}

func TestAnalyzer_IfaceDownDirs(t *testing.T) {
	colorize = false
	if err := Analyzer.Flags.Set("iface-dir", "down"); err != nil {
		t.Fatalf("Failed to set iface-dir flag: %v", err)
	}
	t.Cleanup(func() {
		if err := Analyzer.Flags.Set("iface-dir", "up"); err != nil {
			t.Errorf("Failed to restore iface-dir flag: %v", err)
		}
	})
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get workdir: %v", err)
	}
	analysistest.Run(t, filepath.Join(wd, "testdata/analysistest"), Analyzer, "./ifacedown/...")
}

func TestDefaultRefOrderIsValid(t *testing.T) {
	for _, kind := range RefKinds {
		if _, ok := RefOrder[kind]; !ok {
			t.Errorf("Ref kind %v missing from RefOrder", kind)
		}
	}
	for kind, dir := range RefOrder {
		if !slices.Contains(RefKinds, kind) {
			t.Errorf("Invalid kind %v in RefOrder", kind)
		}
		if !slices.Contains(Directions, dir) {
			t.Errorf("Invalid direction %v for kind %v in RefOrder", dir, kind)
		}
	}
}
