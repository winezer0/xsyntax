package parse_go

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesittergo "github.com/tree-sitter/tree-sitter-go/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

// GoLanguageParser Go语言解析器
type GoLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
}

// NewGoLanguageParser 创建Go语言解析器
func NewGoLanguageParser() (*GoLanguageParser, error) {
	lang := treesitter.NewLanguage(treesittergo.Language())
	q, err := treesitter.NewQuery(lang, queries.GoQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.GoQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile Go queries: %v", err)
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.GoGlobalCalls)
	if err != nil {
		return nil, fmt.Errorf("failed to compile Go global call queries: %v", err)
	}
	return &GoLanguageParser{language: lang, query: q, globalQ: gq}, nil
}

// GetLanguage 获取语言对象
func (p *GoLanguageParser) GetLanguage() *treesitter.Language { return p.language }

// GetFileExtensions 获取文件扩展名列表
func (p *GoLanguageParser) GetFileExtensions() []string { return []string{".go"} }

// ParseContent 解析文件
func (p *GoLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	normalizedPath := utils.NormalizeFilepath(path)
	parser := treesitter.NewParser()
	parser.SetLanguage(p.language)
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse Go file: %s", normalizedPath)
	}
	defer tree.Close()

	root := tree.RootNode()

	deps := p.analyzeDependentInfos(root, content)

	// Single pass analysis
	methods, classes, calls, vars := p.analyzeAll(root, content, path)
	pkgName := getGoPackageName(root, content)
	if pkgName != "" {
		for i := range classes {
			classes[i].Pkg = pkgName
		}
	}

	// Link calls
	p.linkCallsToMethods(methods, calls)

	// Link methods to classes
	p.linkMethodsToClasses(classes, methods)

	// Identify global calls
	globalCalls := p.identifyGlobalCalls(root, methods, calls)
	if globalCalls != nil {
		methods = append(methods, *globalCalls)
	}

	parsedInfo := &symodels.ParsedInfo{
		File:          normalizedPath,
		Lang:          symodels.Go,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}
