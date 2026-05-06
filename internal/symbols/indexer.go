package symbols

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// Index provides an in-memory symbol index for fast codebase navigation.
// It uses regex-based parsing to extract symbols from Go, TypeScript, and Python files
// without CGO dependencies.
type Index struct {
	mu          sync.RWMutex
	files       map[string]*FileIndex // path → FileIndex
	byName      map[string][]*Symbol  // name → matching symbols
	projectRoot string
}

// NewIndex creates a new symbol index rooted at the given directory.
func NewIndex(projectRoot string) *Index {
	return &Index{
		files:       make(map[string]*FileIndex),
		byName:      make(map[string][]*Symbol),
		projectRoot: projectRoot,
	}
}

// BuildIndex walks the project directory and indexes all supported source files.
// Returns the number of files indexed.
func (idx *Index) BuildIndex() (int, error) {
	count := 0
	err := filepath.WalkDir(idx.projectRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip hidden dirs, vendor, node_modules, etc.
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "vendor" || name == "node_modules" ||
				name == "__pycache__" || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		switch ext {
		case ".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".rs":
			if err := idx.indexFile(path); err == nil {
				count++
			}
		}
		return nil
	})

	return count, err
}

// RebuildFile re-indexes a single file.
func (idx *Index) RebuildFile(path string) error {
	return idx.indexFile(path)
}

// Query searches the index by name pattern, kind, and/or path.
func (idx *Index) Query(params QueryParams) ([]Symbol, error) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	var results []Symbol

	if params.NamePattern != "" {
		// Search by name
		pattern, err := regexp.Compile("(?i)" + params.NamePattern)
		if err != nil {
			return nil, fmt.Errorf("invalid name pattern: %w", err)
		}

		for name, symbols := range idx.byName {
			if pattern.MatchString(name) {
				for _, sym := range symbols {
					if idx.matchesFilter(sym, params) {
						results = append(results, *sym)
					}
				}
			}
		}
	} else if params.Path != "" {
		// Search by path
		fi, ok := idx.files[params.Path]
		if !ok {
			return nil, nil
		}
		for _, sym := range fi.Exports {
			if idx.matchesFilter(&sym, params) {
				results = append(results, sym)
			}
		}
	} else {
		// Return all matching symbols
		for _, symbols := range idx.byName {
			for _, sym := range symbols {
				if idx.matchesFilter(sym, params) {
					results = append(results, *sym)
				}
			}
		}
	}

	return results, nil
}

// DependentsOf returns files that import the given file.
func (idx *Index) DependentsOf(path string) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	fi, ok := idx.files[path]
	if !ok {
		return nil
	}
	return fi.Dependents
}

// FileExports returns all exported symbols for a given file.
func (idx *Index) FileExports(path string) []Symbol {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	fi, ok := idx.files[path]
	if !ok {
		return nil
	}
	return fi.Exports
}

func (idx *Index) matchesFilter(sym *Symbol, params QueryParams) bool {
	if params.Kind != "" && sym.Kind != params.Kind {
		return false
	}
	if params.Exported != nil && sym.Exported != *params.Exported {
		return false
	}
	if params.Path != "" && !strings.Contains(sym.File, params.Path) {
		return false
	}
	return true
}

func (idx *Index) indexFile(path string) error {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go":
		return idx.indexGoFile(path)
	case ".ts", ".tsx", ".js", ".jsx":
		return idx.indexTSFile(path)
	case ".py":
		return idx.indexPythonFile(path)
	case ".rs":
		return idx.indexRustFile(path)
	}
	return nil
}

// Go symbol patterns
var (
	goFuncRegex    = regexp.MustCompile(`^func\s+(?:\([^)]+\)\s+)?(\w+)\s*(\([^)]*\))`)
	goMethodRegex  = regexp.MustCompile(`^func\s+\(([^)]+)\)\s+(\w+)\s*(\([^)]*\))`)
	goTypeRegex    = regexp.MustCompile(`^type\s+(\w+)\s+(struct|interface)`)
	goVarRegex     = regexp.MustCompile(`^var\s+(\w+)`)
	goConstRegex   = regexp.MustCompile(`^const\s+(\w+)`)
	goImportRegex  = regexp.MustCompile(`^\s+"([^"]+)"`)
	goPackageRegex = regexp.MustCompile(`^package\s+(\w+)`)
)

func (idx *Index) indexGoFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	fi := &FileIndex{
		Path:    path,
		Exports: make([]Symbol, 0),
		Imports: make([]string, 0),
	}

	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Package
		if matches := goPackageRegex.FindStringSubmatch(line); matches != nil {
			continue
		}

		// Imports
		if matches := goImportRegex.FindStringSubmatch(line); matches != nil {
			fi.Imports = append(fi.Imports, matches[1])
			continue
		}

		// Methods
		if matches := goMethodRegex.FindStringSubmatch(line); matches != nil {
			receiver := matches[1]
			name := matches[2]
			sig := matches[3]
			fi.Exports = append(fi.Exports, Symbol{
				Name:      name,
				Kind:      "method",
				Signature: sig,
				Line:      lineNum,
				File:      path,
				Exported:  isExportedGo(name),
				Receiver:  receiver,
			})
			continue
		}

		// Functions
		if matches := goFuncRegex.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			sig := matches[2]
			fi.Exports = append(fi.Exports, Symbol{
				Name:      name,
				Kind:      "function",
				Signature: sig,
				Line:      lineNum,
				File:      path,
				Exported:  isExportedGo(name),
			})
			continue
		}

		// Types
		if matches := goTypeRegex.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			kind := matches[2]
			fi.Exports = append(fi.Exports, Symbol{
				Name:     name,
				Kind:     kind,
				Line:     lineNum,
				File:     path,
				Exported: isExportedGo(name),
			})
			continue
		}

		// Variables
		if matches := goVarRegex.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			fi.Exports = append(fi.Exports, Symbol{
				Name:     name,
				Kind:     "variable",
				Line:     lineNum,
				File:     path,
				Exported: isExportedGo(name),
			})
			continue
		}

		// Constants
		if matches := goConstRegex.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			fi.Exports = append(fi.Exports, Symbol{
				Name:     name,
				Kind:     "constant",
				Line:     lineNum,
				File:     path,
				Exported: isExportedGo(name),
			})
		}
	}

	idx.mu.Lock()
	idx.files[path] = fi
	for i := range fi.Exports {
		idx.byName[fi.Exports[i].Name] = append(idx.byName[fi.Exports[i].Name], &fi.Exports[i])
	}
	idx.mu.Unlock()

	return scanner.Err()
}

// TypeScript/JavaScript patterns
var (
	tsFuncRegex      = regexp.MustCompile(`(?:export\s+)?(?:async\s+)?function\s+(\w+)\s*(\([^)]*\))`)
	tsArrowRegex     = regexp.MustCompile(`(?:export\s+)?(?:const|let|var)\s+(\w+)\s*=\s*(?:async\s+)?\([^)]*\)\s*(?::\s*[^=]+)?\s*=>`)
	tsClassRegex     = regexp.MustCompile(`(?:export\s+)?(?:abstract\s+)?class\s+(\w+)`)
	tsInterfaceRegex = regexp.MustCompile(`(?:export\s+)?interface\s+(\w+)`)
	tsTypeRegex      = regexp.MustCompile(`(?:export\s+)?type\s+(\w+)\s*=`)
	tsImportRegex    = regexp.MustCompile(`import\s+.*from\s+['"]([^'"]+)['"]`)
)

func (idx *Index) indexTSFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	fi := &FileIndex{
		Path:    path,
		Exports: make([]Symbol, 0),
		Imports: make([]string, 0),
	}

	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		exported := strings.Contains(line, "export ")

		if matches := tsImportRegex.FindStringSubmatch(line); matches != nil {
			fi.Imports = append(fi.Imports, matches[1])
			continue
		}

		if matches := tsFuncRegex.FindStringSubmatch(line); matches != nil {
			fi.Exports = append(fi.Exports, Symbol{
				Name: matches[1], Kind: "function", Signature: matches[2],
				Line: lineNum, File: path, Exported: exported,
			})
			continue
		}

		if matches := tsClassRegex.FindStringSubmatch(line); matches != nil {
			fi.Exports = append(fi.Exports, Symbol{
				Name: matches[1], Kind: "class",
				Line: lineNum, File: path, Exported: exported,
			})
			continue
		}

		if matches := tsInterfaceRegex.FindStringSubmatch(line); matches != nil {
			fi.Exports = append(fi.Exports, Symbol{
				Name: matches[1], Kind: "interface",
				Line: lineNum, File: path, Exported: exported,
			})
			continue
		}

		if matches := tsTypeRegex.FindStringSubmatch(line); matches != nil {
			fi.Exports = append(fi.Exports, Symbol{
				Name: matches[1], Kind: "type",
				Line: lineNum, File: path, Exported: exported,
			})
		}
	}

	idx.mu.Lock()
	idx.files[path] = fi
	for i := range fi.Exports {
		idx.byName[fi.Exports[i].Name] = append(idx.byName[fi.Exports[i].Name], &fi.Exports[i])
	}
	idx.mu.Unlock()

	return scanner.Err()
}

// Python patterns
var (
	pyFuncRegex   = regexp.MustCompile(`^(\s*)(?:async\s+)?def\s+(\w+)\s*(\([^)]*\))`)
	pyClassRegex  = regexp.MustCompile(`^class\s+(\w+)`)
	pyImportRegex = regexp.MustCompile(`^(?:from|import)\s+(\S+)`)
)

func (idx *Index) indexPythonFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	fi := &FileIndex{
		Path:    path,
		Exports: make([]Symbol, 0),
		Imports: make([]string, 0),
	}

	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if matches := pyImportRegex.FindStringSubmatch(line); matches != nil {
			fi.Imports = append(fi.Imports, matches[1])
			continue
		}

		if matches := pyClassRegex.FindStringSubmatch(line); matches != nil {
			fi.Exports = append(fi.Exports, Symbol{
				Name: matches[1], Kind: "class",
				Line: lineNum, File: path, Exported: !strings.HasPrefix(matches[1], "_"),
			})
			continue
		}

		if matches := pyFuncRegex.FindStringSubmatch(line); matches != nil {
			name := matches[2]
			fi.Exports = append(fi.Exports, Symbol{
				Name: name, Kind: "function", Signature: matches[3],
				Line: lineNum, File: path, Exported: !strings.HasPrefix(name, "_"),
			})
		}
	}

	idx.mu.Lock()
	idx.files[path] = fi
	for i := range fi.Exports {
		idx.byName[fi.Exports[i].Name] = append(idx.byName[fi.Exports[i].Name], &fi.Exports[i])
	}
	idx.mu.Unlock()

	return scanner.Err()
}

// Rust patterns
var (
	rustFnRegex     = regexp.MustCompile(`^\s*(?:pub\s+)?(?:async\s+)?fn\s+(\w+)\s*(\([^)]*\))`)
	rustStructRegex = regexp.MustCompile(`^\s*(?:pub\s+)?struct\s+(\w+)`)
	rustEnumRegex   = regexp.MustCompile(`^\s*(?:pub\s+)?enum\s+(\w+)`)
	rustImplRegex   = regexp.MustCompile(`^impl\s+(?:<[^>]+>\s+)?(\w+)`)
	rustUseRegex    = regexp.MustCompile(`^\s*use\s+([^;]+);`)
)

func (idx *Index) indexRustFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	fi := &FileIndex{
		Path:    path,
		Exports: make([]Symbol, 0),
		Imports: make([]string, 0),
	}

	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		exported := strings.Contains(line, "pub ")

		if matches := rustUseRegex.FindStringSubmatch(line); matches != nil {
			fi.Imports = append(fi.Imports, matches[1])
			continue
		}

		if matches := rustFnRegex.FindStringSubmatch(line); matches != nil {
			fi.Exports = append(fi.Exports, Symbol{
				Name: matches[1], Kind: "function", Signature: matches[2],
				Line: lineNum, File: path, Exported: exported,
			})
			continue
		}

		if matches := rustStructRegex.FindStringSubmatch(line); matches != nil {
			fi.Exports = append(fi.Exports, Symbol{
				Name: matches[1], Kind: "struct",
				Line: lineNum, File: path, Exported: exported,
			})
			continue
		}

		if matches := rustEnumRegex.FindStringSubmatch(line); matches != nil {
			fi.Exports = append(fi.Exports, Symbol{
				Name: matches[1], Kind: "enum",
				Line: lineNum, File: path, Exported: exported,
			})
		}
	}

	idx.mu.Lock()
	idx.files[path] = fi
	for i := range fi.Exports {
		idx.byName[fi.Exports[i].Name] = append(idx.byName[fi.Exports[i].Name], &fi.Exports[i])
	}
	idx.mu.Unlock()

	return scanner.Err()
}

func isExportedGo(name string) bool {
	return len(name) > 0 && name[0] >= 'A' && name[0] <= 'Z'
}
