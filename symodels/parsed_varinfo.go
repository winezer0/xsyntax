package symodels

// VariableInfo 变量信息
type VariableInfo struct {
	Name      string `json:"name"`                // 变量名
	NameType  string `json:"nameType"`            // 名称类型
	Start     int    `json:"start"`               // 起始行
	End       int    `json:"end"`                 // 结束行
	Value     string `json:"value"`               // 变量值
	ValueType string `json:"valueType"`           // 值类型
	FullText  string `json:"fullText"`            // 完整文本
	Function  string `json:"function,omitempty"`  // 所属函数

	IsStatic  bool     `json:"isStatic,omitempty"` // 是否静态
	IsPublic  bool     `json:"isPublic,omitempty"` // 是否公共
	Modifiers []string `json:"modifiers,omitempty"` // 修饰符
	Category  string   `json:"category,omitempty"`  // 变量类别
	Default   string   `json:"default,omitempty"`   // 默认值
}
