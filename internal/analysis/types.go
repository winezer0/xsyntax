package analysis

import (
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// ParsedInfo 解析结果信息
type ParsedInfo struct {
	MethodInfos   []map[string]interface{} `json:"METHOD_INFOS"`
	ClassInfos    []map[string]interface{} `json:"CLASS_INFOS"`
	VariableInfos []map[string]interface{} `json:"VARIABLE_INFOS"`
	DependInfos   map[string]interface{}   `json:"DEPEND_INFOS"`
}

// PHPParser PHP解析器结构体
type PHPParser struct {
	Parser      *tree_sitter.Parser
	Language    *tree_sitter.Language
	ProjectPath string
	ProjectRoot string
	ProjectName string
}

// ParserConfig 解析器配置
type ParserConfig struct {
	ProjectName string
	ProjectPath string
	Workers     int
	Languages   []string
	ExPathDirs  []string
}

// FileParseResult 文件解析结果
type FileParseResult struct {
	RelativePath string
	ParsedInfo   *ParsedInfo
	Error        error
}

// MethodInfo 方法信息
type MethodInfo struct {
	UniqID          string                   `json:"UNIQ_ID"`
	File            string                   `json:"FILE"`
	Namespace       string                   `json:"NAMESPACE"`
	Name            string                   `json:"NAME"`
	FullName        string                   `json:"FULLNAME"`
	Start           int                      `json:"START"`
	End             int                      `json:"END"`
	Visibility      PHPVisibility            `json:"VISIBILITY"`
	Modifiers       []PHPModifier            `json:"MODIFIERS"`
	Returns         []map[string]interface{} `json:"RETURNS"`
	Parameters      []map[string]interface{} `json:"PARAMETERS"`
	Class           string                   `json:"CLASS"`
	Object          string                   `json:"OBJECT"`
	IsNative        bool                     `json:"IS_NATIVE"`
	MethodTypeValue string                   `json:"METHOD_TYPE"`
	CalledMethods   []map[string]interface{} `json:"CALLED_METHODS"`
}

// ClassInfo 类信息
type ClassInfo struct {
	UniqID      string                   `json:"UNIQ_ID"`
	File        string                   `json:"FILE"`
	Name        string                   `json:"NAME"`
	Start       int                      `json:"START"`
	End         int                      `json:"END"`
	Namespace   string                   `json:"NAMESPACE"`
	Extends     string                   `json:"EXTENDS"`
	Interfaces  []string                 `json:"INTERFACES"`
	Visibility  PHPVisibility            `json:"VISIBILITY"`
	Modifiers   []PHPModifier            `json:"MODIFIERS"`
	Properties  []map[string]interface{} `json:"PROPERTIES"`
	Methods     []map[string]interface{} `json:"METHODS"`
	IsInterface bool                     `json:"IS_INTERFACE"`
}

// VariableInfo 变量信息
type VariableInfo struct {
	Start     int    `json:"START"`
	End       int    `json:"END"`
	Name      string `json:"NAME"`
	NameType  string `json:"NAME_TYPE"`
	Value     string `json:"VALUE"`
	ValueType string `json:"VALUE_TYPE"`
	FullText  string `json:"FULL_TEXT"`
	Function  string `json:"FUNCTION"`
}

// DependentInfo 依赖信息
type DependentInfo struct {
	Namespaces []map[string]interface{} `json:"namespaces"`
	Imports    []map[string]interface{} `json:"imports"`
	Classes    []map[string]interface{} `json:"classes"`
	Functions  []map[string]interface{} `json:"functions"`
}

// LanguageType 支持的编程语言类型（统一枚举）
type LanguageType string

const (
	PHP        LanguageType = "php"
	Java       LanguageType = "java"
	Go         LanguageType = "go"
	CSharp     LanguageType = "csharp"
	ASPX       LanguageType = "aspx"
	ASP        LanguageType = "asp"
	JavaScript LanguageType = "javascript"
	TypeScript LanguageType = "typescript"
	Python     LanguageType = "python"
)
