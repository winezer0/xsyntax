package symodels

type DependentInfo struct {
	Type       string `json:"type" yaml:"type"`
	Identifier string `json:"identifier" yaml:"identifier"`
	Alias      string `json:"alias,omitempty" yaml:"alias,omitempty"`
	StartLine  int    `json:"startLine,omitempty" yaml:"start_line,omitempty"`
	EndLine    int    `json:"endLine,omitempty" yaml:"end_line,omitempty"`
	RawImport  string `json:"rawImport,omitempty" yaml:"raw_import,omitempty"`
}
