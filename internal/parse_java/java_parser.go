package parse_java

import (
	"fmt"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterjava "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"
)

// JavaLanguageParser 实现 LangParser 接口，用于 Java 语言解析。
type JavaLanguageParser struct {
	language      *treesitter.Language
	query         *treesitter.Query
	globalBlocksQ *treesitter.Query
	globalCallsQ  *treesitter.Query
}

// tempCallInfo holds temporary information about a function call during parsing.
type tempCallInfo struct {
	Data  symodels.CalleeInfo
	Start int
	End   int
}

// NewJavaLanguageParser creates a new instance of JavaLanguageParser.
// It initializes the Tree-sitter language and compiles the necessary queries.
func NewJavaLanguageParser() (*JavaLanguageParser, error) {
	language := treesitter.NewLanguage(treesitterjava.Language())
	q, err := treesitter.NewQuery(language, queries.JavaQueryStrict)
	if err != nil {
		logging.Warnf("Failed to compile JavaQueryStrict: %v", err)
		q, err = treesitter.NewQuery(language, queries.JavaQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile Java queries: %v", err)
		}
	}
	gbq, err := treesitter.NewQuery(language, queries.JavaGlobalBlocks)
	if err != nil {
		return nil, fmt.Errorf("failed to compile Java global blocks queries: %v", err)
	}
	gcq, err := treesitter.NewQuery(language, queries.JavaGlobalCalls)
	if err != nil {
		return nil, fmt.Errorf("failed to compile Java global calls queries: %v", err)
	}
	return &JavaLanguageParser{
		language:      language,
		query:         q,
		globalBlocksQ: gbq,
		globalCallsQ:  gcq,
	}, nil
}

// GetLanguage returns the Tree-sitter language object for Java.
func (p *JavaLanguageParser) GetLanguage() *treesitter.Language {
	return p.language
}

// GetFileExtensions returns the list of file extensions supported by this parser.
func (p *JavaLanguageParser) GetFileExtensions() []string {
	return []string{".java", ".jsp", ".jspx"}
}

// ParseContent 解析给定的 Java 源代码并返回提取的符号信息。
// 它执行语法树的完整遍历以提取方法、类、变量和依赖项。
func (p *JavaLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	normalizedPath := utils.NormalizeFilepath(path)
	// Create parser
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	// Parse code
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, nil
	}
	defer tree.Close()

	rootNode := tree.RootNode()

	// Analyze dependent info
	dependentInfos := p.analyzeDependentInfos(rootNode, content)

	// Analyze all (methods, classes, calls, vars)
	methods, classes, calls, vars := p.analyzeAll(rootNode, content, dependentInfos, path)

	// Link calls to methods
	p.linkCallsToMethods(methods, calls)

	// Link methods to classes
	p.linkMethodsToClasses(classes, methods)

	// Identify global calls
	globalCalls := p.identifyGlobalCalls(rootNode, methods, calls)
	if globalCalls != nil {
		methods = append(methods, *globalCalls)
	}

	applyJavaCallTypeResolution(methods, classes, vars, dependentInfos)

	parsedInfo := &symodels.ParsedInfo{
		File:          normalizedPath,
		Lang:          symodels.Java,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   dependentInfos,
	}

	return parsedInfo, nil
}
