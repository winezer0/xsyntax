package parse_py

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterpy "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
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

	// Pre-compile assignment query
	// Try simplified query to debug
	// In Python grammar, it's 'annotated_assignment' but maybe tree-sitter-python version matters.
	// We will try separate queries or use simpler matching if compilation fails.
	assignQStr := `
        (assignment) @assignment
    `
	// Try adding annotated_assignment if valid
	// Some tree-sitter-python versions don't have annotated_assignment in this way?
	// Or it might be expression_statement around it?
	// Let's stick to simple assignment first if full fails.
	// Actually, let's try to query expression_statement which might contain assignment
	assignQStrFull := `
        (assignment) @assignment
        (annotated_assignment) @assignment
    `
	aq, err := treesitter.NewQuery(lang, assignQStrFull)
	if err != nil {
		// If full fails, try simpler one.
		// If annotated_assignment is invalid node type, we skip it.
		// It implies we might miss type annotated assignments unless we find another way.
		fmt.Printf("WARN: Failed to compile assignQ full: %v, trying simple assignment only\n", err)
		aq, err = treesitter.NewQuery(lang, assignQStr)
		if err != nil {
			fmt.Printf("WARN: Failed to compile assignQ simple: %v\n", err)
		}
	}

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
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse: %s", path)
	}
	defer tree.Close()
	root := tree.RootNode()
	deps := p.analyzeDependentInfos(root, content)
	methods := p.analyzeMethodInfos(root, content)
	langutils.RewriteMethodIDs(path, methods)
	if globalCalls := p.analyzeGlobalCodeCalls(root, content); globalCalls != nil {
		methods = append(methods, globalCalls)
	}
	langutils.RewriteMethodIDs(path, methods)
	classes := p.analyzeClassInfos(root, content)
	vars := p.analyzeVariableInfos(root, content)
	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.Python,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}
