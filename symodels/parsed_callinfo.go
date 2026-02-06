package symodels

// CalleeInfo 强类型调用信息
type CalleeInfo struct {
	Name              string `json:"name"`
	FuncName          string `json:"funcName,omitempty"`
	Receiver          string `json:"receiver,omitempty"`
	StartLine         int    `json:"startLine"`
	EndLine           int    `json:"endLine"`
	CallKind          string `json:"callKind,omitempty"`
	IsGlobal          bool   `json:"isGlobal,omitempty"`
	RelativeStartLine int    `json:"relativeStartLine,omitempty" yaml:"relative_start_line,omitempty"`
	RelativeEndLine   int    `json:"relativeEndLine,omitempty" yaml:"relative_end_line,omitempty"`
	AbsoluteStartLine int    `json:"absoluteStartLine,omitempty" yaml:"absolute_start_line,omitempty"`
	AbsoluteEndLine   int    `json:"absoluteEndLine,omitempty" yaml:"absolute_end_line,omitempty"`
}
