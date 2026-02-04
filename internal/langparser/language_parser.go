package langparser

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/parse_csharp"
	"github.com/winezer0/xsyntax/internal/parse_go"
	"github.com/winezer0/xsyntax/internal/parse_java"
	"github.com/winezer0/xsyntax/internal/parse_js"
	"github.com/winezer0/xsyntax/internal/parse_php"
	"github.com/winezer0/xsyntax/internal/parse_py"
	"github.com/winezer0/xsyntax/internal/parse_ts"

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
	ParseContent(filepath string, content []byte) (*symodels.ParsedResult, error)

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

// NewLangParser 创建指定语言的解析器
func NewLangParser(langType symodels.LangType) (LangParser, error) {
	switch langType {
	case symodels.PHP:
		return parse_php.NewPHPLanguageParser(), nil
	case symodels.Java:
		return parse_java.NewJavaLanguageParser(), nil
	case symodels.Go:
		return parse_go.NewGoLanguageParser(), nil
	case symodels.CSharp:
		return parse_csharp.NewCSharpLanguageParser(), nil
	case symodels.JavaScript:
		return parse_js.NewJavaScriptLanguageParser(), nil
	case symodels.TypeScript:
		return parse_ts.NewTypeScriptLanguageParser(), nil
	case symodels.Python:
		return parse_py.NewPythonLanguageParser(), nil
	default:
		return nil, fmt.Errorf("不支持的语言类型: %s", langType)
	}
}
