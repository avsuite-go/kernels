package main

import (
	"slices"
	"testing"

	"github.com/avsuite-go/kernels/tools/internal/workspace"
)

// TestAffected checks which packages are selected for each type of change.
func TestAffected(t *testing.T) {
	blocks := workspace.Module{Path: "blocks", Dir: "/r/blocks"}
	rows := workspace.Module{Path: "rows", Dir: "/r/rows"}
	// "blocks" imports "blocks/dsp", and only the tests of "blocks/mux" import "blocks".
	packages := []workspace.Package{
		{Dir: "/r/blocks", ImportPath: "blocks", Module: blocks, Imports: []string{"blocks/dsp"}},
		{Dir: "/r/blocks/dsp", ImportPath: "blocks/dsp", Module: blocks},
		{Dir: "/r/blocks/mux", ImportPath: "blocks/mux", Module: blocks, XTestImports: []string{"blocks"}},
		{Dir: "/r/blocks/yuv", ImportPath: "blocks/yuv", Module: blocks},
		{Dir: "/r/rows", ImportPath: "rows", Module: rows},
	}
	allBlocks := []string{"blocks", "blocks/dsp", "blocks/mux", "blocks/yuv"}
	tests := []struct {
		name, file string
		want       []string
	}{
		{"document", "blocks/README.md", nil},
		{"code", "blocks/dsp/dsp.go", []string{"blocks", "blocks/dsp", "blocks/mux"}},
		{"test", "blocks/dsp/dsp_test.go", []string{"blocks/dsp"}},
		{"test data", "blocks/dsp/testdata/a.blocks", []string{"blocks/dsp"}},
		{"module file", "blocks/go.mod", allBlocks},
		{"other module", "rows/cms.go", []string{"rows"}},
		{"workflow", ".github/workflows/main.yml", append(slices.Clone(allBlocks), "rows")},
		{"no module", "Makefile", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got []string
			for _, p := range affected([]workspace.Module{blocks, rows}, packages, "/r", []string{test.file}) {
				got = append(got, p.ImportPath)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

// TestChangesVersion checks that a new module does not select all packages, but a new Go version does.
func TestChangesVersion(t *testing.T) {
	if changesVersion("--- a/go.work\n+++ b/go.work\n@@ -5 +5,2 @@\n+\t./blocks\n") {
		t.Error("a new module must not count as a new version")
	}
	if !changesVersion("-go 1.27.4\n+go 1.27.5\n") {
		t.Error("a new Go version must count")
	}
}
