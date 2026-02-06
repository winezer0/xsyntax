package parse_py

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterpy "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"
)

type PythonLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
	assignQ  *treesitter.Query
	paramsQ  *treesitter.Query
}

func NewPythonLanguageParser() (*PythonLanguageParser, error) {
	lang := treesitter.NewLanguage(treesitterpy.Language())
	q, err := treesitter.NewQuery(lang, queries.PyQueryStrict)
	if err != nil {
		logging.Warnf("Failed to compile PyQueryStrict: %v", err)
		q, err = treesitter.NewQuery(lang, queries.PyQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile Py queries: %v", err)
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.PyGlobalCalls)
	if err != nil {
		return nil, fmt.Errorf("failed to compile Py global call queries: %v", err)
	}

	assignQStr := `
        (assignment) @assignment
    `
	if lang.IdForNodeKind("annotated_assignment", true) != 0 {
		assignQStr += `
        (annotated_assignment) @assignment
    `
	}
	aq, _ := treesitter.NewQuery(lang, assignQStr)

	// Pre-compile parameters query (for variable analysis)
	paramsQStr := `
        (function_definition parameters: (parameters) @plist)
    `
	pq, _ := treesitter.NewQuery(lang, paramsQStr)

	return &PythonLanguageParser{language: lang, query: q, globalQ: gq, assignQ: aq, paramsQ: pq}, nil
}

func (p *PythonLanguageParser) GetLanguage() *treesitter.Language { return p.language }
func (p *PythonLanguageParser) GetFileExtensions() []string       { return []string{".py"} }

func (p *PythonLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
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
		Lang:          symodels.Python,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}
