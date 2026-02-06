package parse_ts

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	treesitterts "github.com/tree-sitter/tree-sitter-typescript/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

type TypeScriptLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
	varQ     *treesitter.Query
}

func NewTypeScriptLanguageParser() (*TypeScriptLanguageParser, error) {
	// 优先使用 TypeScript 专用 grammar，失败回退到 JS grammar
	var lang *treesitter.Language
	tsPtr := treesitterts.LanguageTypescript()
	if tsPtr != nil {
		lang = treesitter.NewLanguage(tsPtr)
	}
	if lang == nil {
		lang = treesitter.NewLanguage(treesitterjs.Language())
	}
	q, err := treesitter.NewQuery(lang, queries.TSQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.TSQueryLight)
		if err != nil {
			// 回退到JS查询
			lang = treesitter.NewLanguage(treesitterjs.Language())
			q, err = treesitter.NewQuery(lang, queries.JSQueryStrict)
			if err != nil {
				q, err = treesitter.NewQuery(lang, queries.JSQueryLight)
				if err != nil {
					return nil, fmt.Errorf("failed to compile TS queries: %v", err)
				}
			}
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.TSGlobalCalls)
	if err != nil {
		// 回退到JS查询
		gq, err = treesitter.NewQuery(lang, queries.JSGlobalCalls)
		if err != nil {
			return nil, fmt.Errorf("failed to compile TS global call queries: %v", err)
		}
	}

	// 预编译变量查询
	varQStr := `
        (variable_declaration (variable_declarator name: (identifier) @name) @decl)
        (lexical_declaration (variable_declarator name: (identifier) @name) @decl)
    `
	vq, err := treesitter.NewQuery(lang, varQStr)
	if err != nil {
		// 如果是 JS grammar 且不支持某些 TS 结构，尝试简化查询?
		// 这里简单处理，如果失败则 varQ 为 nil
		vq = nil
	}

	return &TypeScriptLanguageParser{language: lang, query: q, globalQ: gq, varQ: vq}, nil
}

func (p *TypeScriptLanguageParser) GetLanguage() *treesitter.Language { return p.language }

func (p *TypeScriptLanguageParser) GetFileExtensions() []string { return []string{".ts", ".tsx"} }

func (p *TypeScriptLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	normalizedPath := utils.NormalizeFilepath(path)
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse: %s", normalizedPath)
	}
	defer tree.Close()
	root := tree.RootNode()
	deps := p.analyzeDependentInfos(root, content)
	methods := p.analyzeMethodInfos(root, content, path)
	if globalCalls := p.analyzeGlobalCodeCalls(root, content); globalCalls != nil {
		methods = append(methods, *globalCalls)
	}
	classes := p.analyzeClassInfos(root, content, path)
	vars := p.analyzeVariableInfos(root, content)
	classes, methods = linkMethodsToClasses(classes, methods)

	parsedInfo := &symodels.ParsedInfo{
		File:          normalizedPath,
		Lang:          symodels.TypeScript,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}
