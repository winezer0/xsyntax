package langparser

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

// LangParser 语言解析器接口
type LangParser interface {
	// GetLanguage 获取语言对象
	GetLanguage() *treesitter.Language

	// GetFileExtensions 获取文件扩展名列表
	GetFileExtensions() []string

	// ParseContent 解析文件
	ParseContent(path string, content []byte) (*symodels.ParsedInfo, error)

	// AnalyzeMethodInfos 分析方法信息
	AnalyzeMethodInfos(rootNode *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{}

	// AnalyzeClassInfos 分析类信息
	AnalyzeClassInfos(rootNode *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{}

	// AnalyzeVariableInfos 分析变量信息
	AnalyzeVariableInfos(rootNode *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{}

	// AnalyzeDependentInfos 分析依赖信息
	AnalyzeDependentInfos(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{}

	// AnalyzeGlobalCodeCalls 分析全局代码调用
	AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{}
}
