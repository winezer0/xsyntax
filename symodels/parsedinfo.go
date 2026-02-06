package symodels

// ParsedInfo 解析结果信息
type ParsedInfo struct {
	File          string          `json:"file"`          // 文件路径
	Lang          LangType        `json:"lang"`          // 语言类型
	MethodInfos   []MethodInfo    `json:"methodInfos"`   // 方法信息
	ClassInfos    []ClassInfo     `json:"classInfos"`    // 类信息
	VariableInfos []VariableInfo  `json:"variableInfos"` // 变量信息
	DependInfos   []DependentInfo `json:"dependInfos"`   // 依赖信息
}
