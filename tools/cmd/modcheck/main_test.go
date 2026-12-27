package main

import (
	"testing"

	"github.com/avsuite-go/kernels/tools/internal/workspace"
)

// TestCheckPackage checks which imports are permitted.
func TestCheckPackage(t *testing.T) {
	module := workspace.Module{Path: "github.com/avsuite-go/kernels/ffmpeg"}
	tests := []struct {
		name  string
		p     workspace.Package
		count int
	}{
		{"own package", workspace.Package{Module: module, Imports: []string{"io", module.Path + "/blocks"}}, 0},
		{"permitted module", workspace.Package{Module: module, Imports: []string{repository + "base/vec"}}, 0},
		{"other module", workspace.Package{Module: module, Imports: []string{repository + "magick/rows"}}, 1},
		{"similar name", workspace.Package{Module: module, Imports: []string{module.Path + "x"}}, 1},
		{"other project", workspace.Package{Module: module, XTestImports: []string{"github.com/avsuite-go/ffmpeg/avutil"}}, 1},
		{"cgo", workspace.Package{Module: module, CgoFiles: []string{"a.go"}}, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := checkPackage(test.p); len(got) != test.count {
				t.Errorf("got %v, want %d problems", got, test.count)
			}
		})
	}
}
