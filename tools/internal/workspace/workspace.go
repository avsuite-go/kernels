// Package workspace reads the modules and the packages of the repository.
package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Module is one Go module of the workspace.
type Module struct {
	Path string // The import path.
	Dir  string // The absolute directory.
}

// Package is the part of the "go list" output that the tools use.
type Package struct {
	Dir          string
	ImportPath   string
	Imports      []string
	TestImports  []string
	XTestImports []string
	CgoFiles     []string
	Module       Module
}

// AllImports returns the imports of the package and of its tests.
func (p Package) AllImports() []string {
	var all []string
	for _, list := range [][]string{p.Imports, p.TestImports, p.XTestImports} {
		all = append(all, list...)
	}
	return all
}

// Modules returns all modules that go.work contains.
func Modules() ([]Module, error) {
	out, err := Output("go", "list", "-m", "-json=Path,Dir")
	if err != nil {
		return nil, err
	}
	return decodeAll[Module](out)
}

// Packages returns all packages of the given modules.
//
// Parameters:
//   - modules: the modules to read. A module without packages is an error of the go command.
func Packages(modules []Module) ([]Package, error) {
	args := []string{"list", "-json=Dir,ImportPath,Imports,TestImports,XTestImports,CgoFiles,Module"}
	for _, m := range modules {
		args = append(args, m.Dir+"/...")
	}
	out, err := Output("go", args...)
	if err != nil {
		return nil, err
	}
	return decodeAll[Package](out)
}

// decodeAll decodes a sequence of JSON values.
//
// Parameters:
//   - text: the JSON values, one after the other.
func decodeAll[T any](text string) ([]T, error) {
	var values []T
	for decoder := json.NewDecoder(strings.NewReader(text)); ; {
		var v T
		if err := decoder.Decode(&v); errors.Is(err, io.EOF) {
			return values, nil
		} else if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
}

// Output runs a program and returns its standard output.
//
// Parameters:
//   - name: the program.
//   - args: the arguments.
func Output(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Stderr = os.Stderr
	// With cgo enabled, "go list" also shows the files that import "C".
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w", cmd, err)
	}
	return string(out), nil
}
