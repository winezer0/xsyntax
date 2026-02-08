package symodels

// PropertyInfo 类的属性信息 强类型属性信息
type PropertyInfo struct {
	Name      string   `json:"name"`              // 属性名
	StartLine int      `json:"startLine"`         // 起始行
	EndLine   int      `json:"endLine"`           // 结束行
	Type      string   `json:"type,omitempty"`    // 属性类型
	IsStatic  bool     `json:"isStatic,omitempty"` // 是否静态
	IsPublic  bool     `json:"isPublic,omitempty"` // 是否公共
	Modifiers []string `json:"modifiers,omitempty"` // 修饰符
	Default   string   `json:"default,omitempty"` // 默认值
}
