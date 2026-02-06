package parse_csharp

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesittercsharp "github.com/tree-sitter/tree-sitter-c_sharp/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

// CSharpLanguageParser C#语言解析器
type CSharpLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
}

// NewCSharpLanguageParser 创建C#语言解析器
func NewCSharpLanguageParser() (*CSharpLanguageParser, error) {
	lang := treesitter.NewLanguage(treesittercsharp.Language())
	q, err := treesitter.NewQuery(lang, queries.CSharpQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.CSharpQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile C# queries: %v", err)
		}
	}
	return &CSharpLanguageParser{
		language: lang,
		query:    q,
	}, nil
}

func (p *CSharpLanguageParser) GetLanguage() *treesitter.Language {
	return p.language
}

func (p *CSharpLanguageParser) GetFileExtensions() []string {
	return []string{".cs"}
}

// ParseContent 解析文件
func (p *CSharpLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	normalizedPath := utils.NormalizeFilepath(path)
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse C# file: %s", normalizedPath)
	}
	defer tree.Close()

	rootNode := tree.RootNode()

	deps := p.analyzeDependentInfos(rootNode, content)

	// Single pass analysis
	methods, classes, calls, vars := p.analyzeAll(rootNode, content, path)

	// Link calls
	methods = p.linkCallsToMethods(methods, calls)

	// Link methods to classes
	classes, methods = p.linkMethodsToClasses(classes, methods)

	// Identify global/top-level calls
	if globalCalls := p.identifyGlobalCalls(rootNode, methods, calls); globalCalls != nil {
		methods = append(methods, *globalCalls)
	}

	parsedInfo := &symodels.ParsedInfo{
		File:          normalizedPath,
		Lang:          symodels.CSharp,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}

	return parsedInfo, nil
}
