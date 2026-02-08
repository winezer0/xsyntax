package symodels

import "fmt"

// MethodInfo 方法信息
type MethodInfo struct {
	UniqId        string       `json:"uniqId"`   // 唯一ID
	Name          string       `json:"name"`     // 方法名
	File          string       `json:"file"`     // 文件路径
	Start         int          `json:"start"`    // 起始行
	End           int          `json:"end"`      // 结束行
	FullName      string       `json:"fullName"` // 完整名称
	IsNative      bool         `json:"isNative"` // 是否原生
	IsStatic      bool         `json:"isStatic,omitempty"`
	IsAbstract    bool         `json:"isAbstract,omitempty"`
	IsPublic      bool         `json:"isPublic,omitempty"`
	IsProtected   bool         `json:"isProtected,omitempty"`
	IsPrivate     bool         `json:"isPrivate,omitempty"`
	IsFinal       bool         `json:"isFinal,omitempty"`
	Params        []ParamInfo  `json:"params,omitempty"`        // 参数列表
	Class         string       `json:"class"`                   // 所属类
	Object        string       `json:"object,omitempty"`        // 关联对象
	CalledMethods []CalleeInfo `json:"calledMethods,omitempty"` // 调用关系
	Modifiers     []Modifier   `json:"modifiers,omitempty"`     // 修饰符
	Namespace     string       `json:"namespace,omitempty"`     // 命名空间
	Returns       []ReturnInfo `json:"returns"`                 // 返回信息
	MethodType    string       `json:"methodType,omitempty"`    // 方法类型
}

func (m *MethodInfo) UpdateMethodModifiers(modifiers []string) *MethodInfo {
	for _, modifier := range modifiers {
		if modifier == string(ModifierStatic) {
			m.IsStatic = true
		} else if modifier == string(ModifierAbstract) {
			m.IsAbstract = true
		} else if modifier == string(ModifierPublic) {
			m.IsPublic = true
		} else if modifier == string(ModifierProtected) {
			m.IsProtected = true
		} else if modifier == string(ModifierPrivate) {
			m.IsPrivate = true
		} else if modifier == string(ModifierFinal) {
			m.IsFinal = true
		}
	}
	return m
}

// UpdateMethodID 生成类唯一ID
func (m *MethodInfo) UpdateMethodID() string {
	return fmt.Sprintf("%s_method_%s_%d", GetPathHash(m.File), m.Name, m.Start)
}
