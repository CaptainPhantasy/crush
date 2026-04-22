package symbols

// Symbol represents a named code element extracted from source files.
type Symbol struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`      // "function", "type", "interface", "variable", "constant", "method"
	Signature string `json:"signature"` // e.g. "(x int, y int) error"
	Line      int    `json:"line"`
	File      string `json:"file"`
	Exported  bool   `json:"exported"`
	Receiver  string `json:"receiver,omitempty"` // for methods: "(*Type)" or "(Type)"
}

// FileIndex holds the symbol index for a single file.
type FileIndex struct {
	Path       string   `json:"path"`
	Exports    []Symbol `json:"exports"`
	Imports    []string `json:"imports"`
	Dependents []string `json:"dependents,omitempty"`
}

// QueryParams defines parameters for querying the symbol index.
type QueryParams struct {
	Path        string `json:"path,omitempty"`
	NamePattern string `json:"name_pattern,omitempty"`
	Kind        string `json:"kind,omitempty"`
	Exported    *bool  `json:"exported,omitempty"`
	Depth       int    `json:"depth,omitempty"` // directory traversal depth
}
