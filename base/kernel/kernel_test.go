// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

package kernel

import (
	"slices"
	"testing"
)

// TestTable checks the selection order and that the table ignores unsupported versions.
func TestTable(t *testing.T) {
	table := New(func() int { return 0 })
	if got := table.Best(); got != 0 {
		t.Errorf("new table: Best() = %d, want the plain version", got)
	}

	table.Add("fast", func() int { return 1 }, true)
	table.Add("unsupported", func() int { return 2 }, false)
	if got := table.Best(); got != 1 {
		t.Errorf("after Add: Best() = %d, want 1", got)
	}

	var names []string
	for name := range table.All() {
		names = append(names, name)
	}
	if want := []string{Plain, "fast"}; !slices.Equal(names, want) {
		t.Errorf("All() names = %v, want %v", names, want)
	}
}

// TestAddAssembly checks that a version in assembly stays the best one when the table gets other versions after it.
func TestAddAssembly(t *testing.T) {
	table := New(func() string { return Plain })
	table.AddAssembly(func() string { return "unsupported" }, false)
	table.AddAssembly(func() string { return Assembly }, true)
	table.Add("vector", func() string { return "vector" }, true)
	if got := table.Best(); got != Assembly {
		t.Errorf("Best() = %q, want %q", got, Assembly)
	}
	var names []string
	for name, f := range table.All() {
		if f() != name {
			t.Errorf("the version %q has the name %q", f(), name)
		}
		names = append(names, name)
	}
	if want := []string{Plain, "vector", Assembly}; !slices.Equal(names, want) {
		t.Errorf("All() names = %v, want %v", names, want)
	}
}
