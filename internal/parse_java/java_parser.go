package parse_java

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langutils"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterjava "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

// JavaLanguageParser Java语言解析器
type JavaLanguageParser struct {
	language      *treesitter.Language
	query         *treesitter.Query
	globalBlocksQ *treesitter.Query
	globalCallsQ  *treesitter.Query
}

// NewJavaLanguageParser 创建Java语言解析器
func NewJavaLanguageParser() *JavaLanguageParser {
	language := treesitter.NewLanguage(treesitterjava.Language())
	q, err := treesitter.NewQuery(language, queries.JavaQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(language, queries.JavaQueryLight)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile Java queries: %v", err))
		}
	}
	gbq, err := treesitter.NewQuery(language, queries.JavaGlobalBlocks)
	if err != nil {
		panic(fmt.Sprintf("Failed to compile Java global blocks queries: %v", err))
	}
	gcq, err := treesitter.NewQuery(language, queries.JavaGlobalCalls)
	if err != nil {
		panic(fmt.Sprintf("Failed to compile Java global calls queries: %v", err))
	}
	return &JavaLanguageParser{
		language:      language,
		query:         q,
		globalBlocksQ: gbq,
		globalCallsQ:  gcq,
	}
}

// GetLanguage 获取语言对象
func (p *JavaLanguageParser) GetLanguage() *treesitter.Language {
	return p.language
}

// GetFileExtensions 获取文件扩展名列表
func (p *JavaLanguageParser) GetFileExtensions() []string {
	return []string{".java"}
}

// ParseContent 解析文件
func (p *JavaLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	// 创建解析器
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	// 解析代码
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, nil
	}
	defer tree.Close()

	rootNode := tree.RootNode()

	// 分析依赖信息
	dependentInfos := p.AnalyzeDependentInfos(rootNode, content)

	// 分析方法信息
	methodInfos := p.AnalyzeMethodInfos(rootNode, content, dependentInfos)
	langutils.RewriteMethodIDs(path, methodInfos)
	if globalCalls := p.AnalyzeGlobalCodeCalls(rootNode, content); globalCalls != nil {
		methodInfos = append(methodInfos, globalCalls)
	}

	// 分析类信息
	classInfos := p.AnalyzeClassInfos(rootNode, content, dependentInfos)

	// 分析变量信息
	variableInfos := p.AnalyzeVariableInfos(rootNode, content, dependentInfos)

	// 返回解析结果
	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.Java,
		MethodInfos:   methodInfos,
		ClassInfos:    classInfos,
		VariableInfos: variableInfos,
		DependInfos:   dependentInfos,
	}

	return parsedInfo, nil
}

// AnalyzeGlobalCodeCalls 分析全局代码调用 (Java static blocks)
func (p *JavaLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	var calls []map[string]interface{}

	query := p.globalBlocksQ

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			node := capture.Node
			// Analyze calls inside this static block
			blockCalls := p.analyzeCalls(&node, sourceCode)
			calls = append(calls, blockCalls...)
		}
	}

	if len(calls) == 0 {
		return nil
	}

	methodInfo := make(map[string]interface{})
	methodInfo[string(symodels.MethodName)] = symodels.GlobalCodeName
	methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeGlobal)
	methodInfo[string(symodels.MethodCalled)] = calls
	methodInfo[string(symodels.MethodStart)] = 1
	methodInfo[string(symodels.MethodEnd)] = int(rootNode.EndPosition().Row) + 1
	methodInfo[string(symodels.MethodUniqID)] = fmt.Sprintf("global_code_%d", len(calls))
	methodInfo[string(symodels.MethodVisibility)] = string(symodels.ModifierPublic)
	methodInfo[string(symodels.BlockTypeKey)] = string(symodels.BlockTypeStaticInit)

	return methodInfo
}

// analyzeCalls is now using the one defined in java_methods.go
// If we need a custom one for static blocks, we can reuse it since it takes a scope node.
// However, the analyzeCalls in java_methods.go uses p.query which is the main query.
// The main query might have captures like @call.name.
// Let's verify if @call.name is present in JavaQueryStrict/Light.
// Assuming it is, we can reuse p.analyzeCalls directly.
