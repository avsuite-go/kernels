// Test for the imports of packages with vectors
//
// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

package kerneltest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// CheckImports checks that each package with vectors also imports archsimd. It examines the files whose names end with "_vector.go". If a package does not, the compiler cannot inline the
// methods of the vectors, and the package is much slower.
//
// Parameters:
//   - t: the test.
//   - root: the directory to examine, with its subdirectories.
func CheckImports(t *testing.T, root string) {
	t.Helper()
	const layer, methods = `"github.com/avsuite-go/kernels/base/vec"`, `"simd/archsimd"`
	uses, imports := map[string]bool{}, map[string]bool{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, "_vector.go") || entry.IsDir() {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			uses[filepath.Dir(path)] = uses[filepath.Dir(path)] || spec.Path.Value == layer
			imports[filepath.Dir(path)] = imports[filepath.Dir(path)] || spec.Path.Value == methods
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(uses) == 0 {
		t.Error("the test found no packages")
	}
	for directory, used := range uses {
		if used && !imports[directory] {
			t.Errorf("%s does not import %s", directory, methods)
		}
	}
}
