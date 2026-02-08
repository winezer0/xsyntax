package symodels

import "fmt"

// ClassInfo 类信息
type ClassInfo struct {
	UniqID      string         `json:"uniqId"` // 唯一ID
	File        string         `json:"file"`   // 文件路径
	Name        string         `json:"name"`   // 类名
	FullName    string         `json:"fullName,omitempty"`
	Pkg         string         `json:"pkg,omitempty" yaml:"pkg,omitempty"`
	Start       int            `json:"start"`                 // 起始行
	End         int            `json:"end"`                   // 结束行
	Extends     string         `json:"extends"`               // 继承类
	Interfaces  []string       `json:"interfaces"`            // 实现接口
	Modifiers   []Modifier     `json:"modifiers,omitempty"`   // 修饰符
	Properties  []PropertyInfo `json:"properties,omitempty"`  // 属性列表
	Methods     []MethodInfo   `json:"methods"`               // 方法列表
	IsInterface bool           `json:"isInterface,omitempty"` // 是否接口
	IsEnum      bool           `json:"isEnum,omitempty"`      // 是否枚举
	IsAbstract  bool           `json:"isAbstract,omitempty"`  // 是否抽象类
}

// UpdateClassID 生成类唯一ID
func (c *ClassInfo) UpdateClassID() string {
	return fmt.Sprintf("%s_class_%s_%d", GetPathHash(c.File), c.Name, c.Start)
}
