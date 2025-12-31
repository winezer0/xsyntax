package analysis

import (
	"fmt"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

// LanguageParser 语言解析器接口
type LanguageParser interface {
	// GetLanguage 获取语言对象
	GetLanguage() *tree_sitter.Language

	// GetFileExtensions 获取文件扩展名列表
	GetFileExtensions() []string

	// ParseFile 解析文件
	ParseFile(filePath string, sourceCode []byte) (*symodels.FileParseResult, error)

	// AnalyzeMethodInfos 分析方法信息
	AnalyzeMethodInfos(rootNode *tree_sitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{}

	// AnalyzeClassInfos 分析类信息
	AnalyzeClassInfos(rootNode *tree_sitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{}

	// AnalyzeVariableInfos 分析变量信息
	AnalyzeVariableInfos(rootNode *tree_sitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{}

	// AnalyzeDependentInfos 分析依赖信息
	AnalyzeDependentInfos(rootNode *tree_sitter.Node, sourceCode []byte) map[string]interface{}

	// AnalyzeGlobalCodeCalls 分析全局代码调用
	AnalyzeGlobalCodeCalls(rootNode *tree_sitter.Node, sourceCode []byte) map[string]interface{}
}

// NewLanguageParser 创建指定语言的解析器
func NewLanguageParser(langType symodels.LanguageType) (LanguageParser, error) {
	switch langType {
	case symodels.PHP:
		return NewPHPLanguageParser(), nil
	case symodels.Java:
		return NewJavaLanguageParser(), nil
	case symodels.Go:
		return NewGoLanguageParser(), nil
	case symodels.CSharp:
		return NewCSharpLanguageParser(), nil
	case symodels.JavaScript:
		return NewJavaScriptLanguageParser(), nil
	case symodels.TypeScript:
		return NewTypeScriptLanguageParser(), nil
	case symodels.Python:
		return NewPythonLanguageParser(), nil
	default:
		return nil, fmt.Errorf("不支持的语言类型: %s", langType)
	}
}

// 通用辅助函数

// getChildByFieldName 通过字段名获取子节点
func getChildByFieldName(node *tree_sitter.Node, fieldName string) *tree_sitter.Node {
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		field := node.FieldNameForChild(uint32(i))
		if field == fieldName {
			return child
		}
	}
	return nil
}

// getChildByType 通过类型获取子节点
func getChildByType(node *tree_sitter.Node, nodeType string) *tree_sitter.Node {
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if getNodeType(child) == nodeType {
			return child
		}
	}
	return nil
}

// getNodeType 获取节点类型
func getNodeType(node *tree_sitter.Node) string {
	if node == nil {
		return ""
	}
	return node.Kind()
}

// getNodeText 获取节点文本
func getNodeText(node *tree_sitter.Node, sourceCode []byte) string {
	if node == nil {
		return ""
	}
	return node.Utf8Text(sourceCode)
}
