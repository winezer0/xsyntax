package parse_php

import (
	"fmt"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterphp "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

// PHPLanguageParser PHP语言解析器
type PHPLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
}

// NewPHPLanguageParser 创建PHP语言解析器
func NewPHPLanguageParser() (*PHPLanguageParser, error) {
	lang := treesitter.NewLanguage(treesitterphp.LanguagePHP())
	q, err := treesitter.NewQuery(lang, queries.PHPQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.PHPQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile PHP queries: %v", err)
		}
	}
	return &PHPLanguageParser{
		language: lang,
		query:    q,
	}, nil
}

// GetLanguage 获取PHP语言对象
func (p *PHPLanguageParser) GetLanguage() *treesitter.Language {
	return p.language
}

// GetFileExtensions 获取PHP文件扩展名列表
func (p *PHPLanguageParser) GetFileExtensions() []string {
	return []string{".php", ".phtml", ".php5", ".php7", ".phps"}
}

// ParseContent 解析PHP文件
func (p *PHPLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	normalizedPath := utils.NormalizeFilepath(path)
	// 创建解析器
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	// 解析代码
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse: unable to generate syntax tree: %s", normalizedPath)
	}
	defer tree.Close()

	rootNode := tree.RootNode()
	// 如果有语法错误，我们仍然尝试解析，但记录警告（在实际调用者中处理）
	// 这里我们只负责生成AST并分析

	// 分析依赖信息
	dependentInfos := p.analyzeDependentInfos(rootNode, content, path)

	// 分析方法信息
	methodInfos := p.analyzeMethodInfos(rootNode, content, path)

	// 分析全局代码调用
	if globalCallInfo := p.analyzeGlobalCodeCalls(rootNode, content); globalCallInfo != nil {
		methodInfos = append(methodInfos, *globalCallInfo)
	}

	// 分析类信息
	classInfos := p.analyzeClassInfos(rootNode, content, path)

	// 分析变量信息
	variableInfos := p.analyzeVariableInfos(rootNode, content)
	classInfos, methodInfos = linkMethodsToClasses(classInfos, methodInfos)

	// 返回解析结果
	parsedInfo := &symodels.ParsedInfo{
		File:          normalizedPath,
		Lang:          symodels.PHP,
		MethodInfos:   methodInfos,
		ClassInfos:    classInfos,
		VariableInfos: variableInfos,
		DependInfos:   dependentInfos,
	}
	return parsedInfo, nil
}
