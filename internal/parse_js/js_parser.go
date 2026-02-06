package parse_js

import (
	"fmt"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

type JavaScriptLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
}

func NewJavaScriptLanguageParser() (*JavaScriptLanguageParser, error) {
	lang := treesitter.NewLanguage(treesitterjs.Language())
	// Use our enhanced query from the queries package
	q, err := treesitter.NewQuery(lang, queries.JSQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.JSQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile JS queries: %v", err)
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.JSGlobalCalls)
	if err != nil {
		return nil, fmt.Errorf("failed to compile JS global call queries: %v", err)
	}
	return &JavaScriptLanguageParser{language: lang, query: q, globalQ: gq}, nil
}

func (p *JavaScriptLanguageParser) GetLanguage() *treesitter.Language { return p.language }

func (p *JavaScriptLanguageParser) GetFileExtensions() []string {
	return []string{".js", ".jsx", ".mjs", ".cjs"}
}

func (p *JavaScriptLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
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

	// Analyze methods and calls together to ensure proper nesting
	methods, calls := p.analyzeMethodsAndCalls(root, content, path)

	// Link calls to methods
	linkCallsToMethods(methods, calls)

	// Identify global calls (calls not inside any method)
	globalCalls := identifyGlobalCalls(root, methods, calls)
	if globalCalls != nil {
		methods = append(methods, *globalCalls)
	}

	classes := p.analyzeClassInfos(root, content, path)
	// Link methods to classes
	linkMethodsToClasses(classes, methods)

	vars := p.analyzeVariableInfos(root, content)

	parsedInfo := &symodels.ParsedInfo{
		File:          normalizedPath,
		Lang:          symodels.JavaScript,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}
