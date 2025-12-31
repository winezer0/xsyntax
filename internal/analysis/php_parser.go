package analysis

import (
	"fmt"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

// PHPLanguageParser PHP语言解析器
type PHPLanguageParser struct {
	language *tree_sitter.Language
	query    *tree_sitter.Query
}

// NewPHPLanguageParser 创建PHP语言解析器
func NewPHPLanguageParser() *PHPLanguageParser {
	lang := tree_sitter.NewLanguage(tree_sitter_php.LanguagePHP())
	q, err := tree_sitter.NewQuery(lang, queries.PHPQueryStrict)
	if err != nil {
		q, err = tree_sitter.NewQuery(lang, queries.PHPQueryLight)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile PHP queries: %v", err))
		}
	}
	return &PHPLanguageParser{
		language: lang,
		query:    q,
	}
}

// GetLanguage 获取PHP语言对象
func (p *PHPLanguageParser) GetLanguage() *tree_sitter.Language {
	return p.language
}

// GetFileExtensions 获取PHP文件扩展名列表
func (p *PHPLanguageParser) GetFileExtensions() []string {
	return []string{".php", ".phtml", ".php5", ".php7", ".phps"}
}

// ParseFile 解析PHP文件
func (p *PHPLanguageParser) ParseFile(filePath string, sourceCode []byte) (*symodels.FileParseResult, error) {
	// 创建解析器
	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	// 解析代码
	tree := parser.Parse(sourceCode, nil)
	if tree == nil {
		return nil, fmt.Errorf("解析失败，无法生成语法树: %s", filePath)
	}
	defer tree.Close()

	rootNode := tree.RootNode()
	// 如果有语法错误，我们仍然尝试解析，但记录警告（在实际调用者中处理）
	// 这里我们只负责生成AST并分析

	// 分析依赖信息
	dependentInfos := p.AnalyzeDependentInfos(rootNode, sourceCode)

	// 分析方法信息
	methodInfos := p.AnalyzeMethodInfos(rootNode, sourceCode, dependentInfos)

	// 分析全局代码调用
	if globalCallInfo := p.AnalyzeGlobalCodeCalls(rootNode, sourceCode); globalCallInfo != nil {
		methodInfos = append(methodInfos, globalCallInfo)
	}

	// 分析类信息
	classInfos := p.AnalyzeClassInfos(rootNode, sourceCode, dependentInfos)

	// 分析变量信息
	variableInfos := p.AnalyzeVariableInfos(rootNode, sourceCode, dependentInfos)

	// 返回解析结果
	parsedInfo := &symodels.ParsedInfo{
		MethodInfos:   methodInfos,
		ClassInfos:    classInfos,
		VariableInfos: variableInfos,
		DependInfos:   dependentInfos,
	}
	return &symodels.FileParseResult{
		RelativePath: filePath,
		ParsedInfo:   parsedInfo,
	}, nil
}
