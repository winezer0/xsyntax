package symodels

// ParamInfo 强类型参数信息
type ParamInfo struct {
	Name           string `json:"name"`                     // 参数名
	Type           string `json:"type,omitempty"`           // 参数类型
	Default        string `json:"default,omitempty"`        // 默认值
	Index          int    `json:"index"`                    // 参数索引
	IsOptional     bool   `json:"isOptional,omitempty"`     // 是否可选
	IsRest         bool   `json:"isRest,omitempty"`         // 是否剩余参数
	IsVariadic     bool   `json:"isVariadic,omitempty"`     // 是否可变参数
	IsKwVariadic   bool   `json:"isKwVariadic,omitempty"`   // 是否关键字变参
	IsDestructured bool   `json:"isDestructured,omitempty"` // 是否解构
	IsNullable     bool   `json:"isNullable,omitempty"`     // 是否可空
	TypeNormalized string `json:"typeNormalized,omitempty"` // 规范化类型
}
