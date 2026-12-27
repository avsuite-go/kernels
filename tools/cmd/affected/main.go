// Command affected finds the packages that a change can break, so that CI tests only those packages.
//
// Usage, from the repository root:
//
//	affected [BASE]
//
// BASE is the Git revision to compare with. Without BASE, the program selects all packages.
// The output has the format of a GitHub Actions output file:
//
//	modules=[{"name":"ffmpeg","packages":"<import paths, with a space between them>"}]
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/avsuite-go/kernels/tools/internal/workspace"
)

// job is one entry of the CI matrix.
type job struct {
	Name     string `json:"name"`
	Packages string `json:"packages"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "affected:", err)
		os.Exit(1)
	}
}

// run writes the modules and the packages to test.
//
// Parameters:
//   - args: the command line without the program name.
//   - w: the destination.
func run(args []string, w io.Writer) error {
	if len(args) > 1 {
		return errors.New("usage: affected [BASE]")
	}
	root, err := workspace.Output("git", "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	root = strings.TrimSpace(root)
	modules, err := workspace.Modules()
	if err != nil {
		return err
	}
	packages, err := workspace.Packages(modules)
	if err != nil {
		return err
	}
	if len(args) == 1 {
		files, err := changedFiles(args[0])
		if err != nil {
			return err
		}
		packages = affected(modules, packages, root, files)
	}
	list, err := json.Marshal(jobs(modules, packages, root))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "modules=%s\n", list)
	return err
}

// changedFiles returns the files that are different from a revision. It leaves out go.work if only its list of
// modules is different, because a new module has no effect on the others.
//
// Parameters:
//   - base: the Git revision.
func changedFiles(base string) ([]string, error) {
	// --no-renames makes Git show both the old and the new path of a file.
	diff, err := workspace.Output("git", "diff", "--name-only", "--no-renames", base+"...HEAD")
	if err != nil {
		return nil, err
	}
	files := strings.Fields(diff)
	if i := slices.Index(files, "go.work"); i >= 0 {
		lines, err := workspace.Output("git", "diff", "--unified=0", base+"...HEAD", "--", "go.work")
		if err != nil {
			return nil, err
		}
		if !changesVersion(lines) {
			files = slices.Delete(files, i, i+1)
		}
	}
	return files, nil
}

// changesVersion tells if a difference of go.work changes the Go version or a replacement of a module.
//
// Parameters:
//   - diff: the output of "git diff".
func changesVersion(diff string) bool {
	for line := range strings.Lines(diff) {
		for _, word := range []string{"go ", "toolchain ", "godebug ", "replace "} {
			if strings.HasPrefix(line, "+"+word) || strings.HasPrefix(line, "-"+word) {
				return true
			}
		}
	}
	return false
}

// affected returns the packages whose tests can give a different result after a change.
//
// Parameters:
//   - modules: all modules of the workspace.
//   - packages: all packages of these modules.
//   - root: the absolute path of the repository.
//   - files: the changed files, relative to root.
func affected(modules []workspace.Module, packages []workspace.Package, root string, files []string) []workspace.Package {
	changed := map[string]bool{} // Packages whose importers can also change.
	retest := map[string]bool{}  // Packages with a change only in their tests.
	for _, file := range files {
		path := filepath.Join(root, file)
		if strings.HasSuffix(file, ".md") {
			continue // Documents do not change the result of a test.
		}
		if file == "go.work" || strings.HasPrefix(file, ".github/") {
			return packages
		}
		if p, found := owner(packages, path); found {
			if strings.HasSuffix(file, "_test.go") || strings.Contains(file, "testdata/") {
				retest[p.ImportPath] = true
			} else {
				changed[p.ImportPath] = true
			}
		}
		if m, found := moduleOf(modules, path); found && isModuleWide(m, path) {
			for _, p := range packages {
				if p.Module.Path == m.Path {
					changed[p.ImportPath] = true
				}
			}
		}
	}

	isChanged := func(path string) bool { return changed[path] }
	// Add the packages that import a changed package, until there are no more.
	for grew := true; grew; {
		grew = false
		for _, p := range packages {
			if !changed[p.ImportPath] && slices.ContainsFunc(p.Imports, isChanged) {
				changed[p.ImportPath] = true
				grew = true
			}
		}
	}
	var result []workspace.Package
	for _, p := range packages {
		if changed[p.ImportPath] || retest[p.ImportPath] || slices.ContainsFunc(p.AllImports(), isChanged) {
			result = append(result, p)
		}
	}
	return result
}

// isModuleWide tells if a file has an effect on all packages of its module.
//
// Parameters:
//   - m: the module that contains the file.
//   - path: the absolute path of the file.
func isModuleWide(m workspace.Module, path string) bool {
	return filepath.Dir(path) == m.Dir && slices.Contains([]string{"go.mod", "go.sum"}, filepath.Base(path))
}

// owner finds the package that contains a file. The file can be in a subdirectory, such as testdata.
//
// Parameters:
//   - packages: all packages.
//   - path: the absolute path of the file.
func owner(packages []workspace.Package, path string) (best workspace.Package, found bool) {
	for _, p := range packages {
		if within(p.Dir, path) && len(p.Dir) > len(best.Dir) {
			best, found = p, true
		}
	}
	return best, found
}

// moduleOf finds the module that contains a file.
//
// Parameters:
//   - modules: all modules.
//   - path: the absolute path of the file.
func moduleOf(modules []workspace.Module, path string) (workspace.Module, bool) {
	for _, m := range modules {
		if within(m.Dir, path) {
			return m, true
		}
	}
	return workspace.Module{}, false
}

// within tells if a directory contains a file, also in its subdirectories.
//
// Parameters:
//   - dir: the absolute path of the directory.
//   - path: the absolute path of the file.
func within(dir, path string) bool {
	return strings.HasPrefix(path, dir+string(filepath.Separator))
}

// jobs divides the packages into one job for each module. Modules without selected packages have no job.
//
// Parameters:
//   - modules: all modules.
//   - packages: the selected packages.
//   - root: the absolute path of the repository.
func jobs(modules []workspace.Module, packages []workspace.Package, root string) []job {
	result := []job{} // Not nil, because the workflow needs "[]" and not "null".
	for _, m := range modules {
		var paths []string
		for _, p := range packages {
			if p.Module.Path == m.Path {
				paths = append(paths, p.ImportPath)
			}
		}
		if len(paths) == 0 {
			continue
		}
		name, err := filepath.Rel(root, m.Dir)
		if err != nil {
			name = m.Dir
		}
		result = append(result, job{Name: filepath.ToSlash(name), Packages: strings.Join(paths, " ")})
	}
	return result
}
