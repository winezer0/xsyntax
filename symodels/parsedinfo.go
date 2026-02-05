package symodels

// ParsedInfo 解析结果信息
type ParsedInfo struct {
	File          string                   `json:"file"`
	Lang          LangType                 `json:"lang"`
	MethodInfos   []map[string]interface{} `json:"methodInfos"`
	ClassInfos    []map[string]interface{} `json:"classInfos"`
	VariableInfos []map[string]interface{} `json:"variableInfos"`
	DependInfos   map[string]interface{}   `json:"dependInfos"`
}

// MethodInfo 方法信息
type MethodInfo struct {
	UniqId          string                   `json:"uniqId"`
	File            string                   `json:"file"`
	Namespace       string                   `json:"namespace"`
	Name            string                   `json:"name"`
	FullName        string                   `json:"fullName"`
	Start           int                      `json:"start"`
	End             int                      `json:"end"`
	Visibility      Visibility               `json:"visibility"`
	Modifiers       []Modifier               `json:"modifiers"`
	Returns         []map[string]interface{} `json:"returns"`
	Parameters      []map[string]interface{} `json:"parameters"`
	Class           string                   `json:"class"`
	Object          string                   `json:"object"`
	IsNative        bool                     `json:"isNative"`
	MethodTypeValue string                   `json:"methodType"`
	CalledMethods   []map[string]interface{} `json:"calledMethods"`
}

// ClassInfo 类信息
type ClassInfo struct {
	UniqID      string                   `json:"uniqId"`
	File        string                   `json:"file"`
	Name        string                   `json:"name"`
	Start       int                      `json:"start"`
	End         int                      `json:"end"`
	Namespace   string                   `json:"namespace"`
	Extends     string                   `json:"extends"`
	Interfaces  []string                 `json:"interfaces"`
	Visibility  Visibility               `json:"visibility"`
	Modifiers   []Modifier               `json:"modifiers"`
	Properties  []map[string]interface{} `json:"properties"`
	Methods     []map[string]interface{} `json:"methods"`
	IsInterface bool                     `json:"isInterface"`
}

// VariableInfo 变量信息
type VariableInfo struct {
	Start     int    `json:"start"`
	End       int    `json:"end"`
	Name      string `json:"name"`
	NameType  string `json:"nameType"`
	Value     string `json:"value"`
	ValueType string `json:"valueType"`
	FullText  string `json:"fullText"`
	Function  string `json:"function"`
}

// DependentInfo 依赖信息
type DependentInfo struct {
	Namespaces []map[string]interface{} `json:"namespaces"`
	Imports    []map[string]interface{} `json:"imports"`
	Classes    []map[string]interface{} `json:"classes"`
	Functions  []map[string]interface{} `json:"functions"`
}
