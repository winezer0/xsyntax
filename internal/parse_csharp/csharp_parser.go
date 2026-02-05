package parse_csharp

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langutils"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesittercsharp "github.com/tree-sitter/tree-sitter-c_sharp/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

// CSharpLanguageParser C#语言解析器
type CSharpLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
}

// NewCSharpLanguageParser 创建C#语言解析器
func NewCSharpLanguageParser() *CSharpLanguageParser {
	lang := treesitter.NewLanguage(treesittercsharp.Language())
	q, err := treesitter.NewQuery(lang, queries.CSharpQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.CSharpQueryLight)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile C# queries: %v", err))
		}
	}
	return &CSharpLanguageParser{
		language: lang,
		query:    q,
	}
}

func (p *CSharpLanguageParser) GetLanguage() *treesitter.Language {
	return p.language
}

func (p *CSharpLanguageParser) GetFileExtensions() []string {
	return []string{".cs"}
}

// ParseContent 解析文件
func (p *CSharpLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse C# file: %s", path)
	}
	defer tree.Close()

	rootNode := tree.RootNode()

	methodInfos := p.AnalyzeMethodInfos(rootNode, content, nil)
	if globalCalls := p.AnalyzeGlobalCodeCalls(rootNode, content); globalCalls != nil {
		methodInfos = append(methodInfos, globalCalls)
	}
	classInfos := p.AnalyzeClassInfos(rootNode, content, nil)
	variableInfos := p.AnalyzeVariableInfos(rootNode, content, nil)
	dependInfos := p.AnalyzeDependentInfos(rootNode, content)

	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.CSharp,
		MethodInfos:   methodInfos,
		ClassInfos:    classInfos,
		VariableInfos: variableInfos,
		DependInfos:   dependInfos,
	}

	return parsedInfo, nil
}

// AnalyzeMethodInfos 分析方法信息
func (p *CSharpLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var methods []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		info := make(map[string]interface{})
		var defNode *treesitter.Node
		var pNames []string
		var pTypes []string

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			n := capture.Node
			switch cname {
			case "method.def":
				tn := n
				defNode = &tn
				info[string(symodels.MethodType)] = string(symodels.MethodTypeGeneral)
			case "constructor.def":
				tn := n
				defNode = &tn
				info[string(symodels.MethodType)] = string(symodels.MethodTypeConstruct)
			case "method.name", "constructor.name":
				info[string(symodels.MethodName)] = langutils.GetNodeText(&n, src)
			case "param.name":
				pNames = append(pNames, langutils.GetNodeText(&n, src))
			case "param.type":
				pTypes = append(pTypes, langutils.GetNodeText(&n, src))
			}
		}

		if defNode != nil {
			s := defNode.StartPosition()
			e := defNode.EndPosition()
			info[string(symodels.MethodStart)] = int(s.Row) + 1
			info[string(symodels.MethodEnd)] = int(e.Row) + 1
			// 返回类型
			if ret := langutils.GetChildByFieldName(defNode, "type"); ret != nil {
				info[string(symodels.MethodReturns)] = langutils.GetNodeText(ret, src)
			}
			// 参数组合为 name/type 结构
			if len(pNames) > 0 || len(pTypes) > 0 {
				max := len(pNames)
				if len(pTypes) > max {
					max = len(pTypes)
				}
				var params []map[string]interface{}
				for i := 0; i < max; i++ {
					var nval, tval string
					if i < len(pNames) {
						nval = pNames[i]
					}
					if i < len(pTypes) {
						tval = pTypes[i]
					}
					params = append(params, map[string]interface{}{string(symodels.ParamName): nval, string(symodels.ParamType): tval})
				}
				info[string(symodels.MethodParams)] = params
			}
			body := langutils.GetChildByFieldName(defNode, "body")
			if body != nil {
				info[string(symodels.MethodCalled)] = p.analyzeCalls(body, src)
			} else {
				info[string(symodels.MethodCalled)] = []map[string]interface{}{}
			}
			info[string(symodels.MethodUniqID)] = generateCSharpMethodID(info)
			methods = append(methods, info)
		}
	}
	return methods
}

// parseParams 解析参数列表
func (p *CSharpLanguageParser) parseParams(node *treesitter.Node, src []byte) []string {
	var params []string
	count := int(node.NamedChildCount())
	for i := 0; i < count; i++ {
		child := node.NamedChild(uint(i))
		if langutils.GetNodeType(child) == "parameter" {
			// type + name
			params = append(params, langutils.GetNodeText(child, src))
		}
	}
	return params
}

// analyzeCalls 分析调用
func (p *CSharpLanguageParser) analyzeCalls(body *treesitter.Node, src []byte) []map[string]interface{} {
	var calls []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, body, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			node := capture.Node
			name := p.query.CaptureNames()[capture.Index]

			if name == "call.name" {
				callInfo := map[string]interface{}{
					string(symodels.CallName):  langutils.GetNodeText(&node, src),
					string(symodels.CallStart): int(node.StartPosition().Row) + 1,
					string(symodels.CallEnd):   int(node.EndPosition().Row) + 1,
				}
				calls = append(calls, callInfo)
			}
		}
	}

	return calls
}

// AnalyzeClassInfos 分析类信息
func (p *CSharpLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var classes []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		classInfo := make(map[string]interface{})
		for _, capture := range match.Captures {
			captureName := p.query.CaptureNames()[capture.Index]
			node := capture.Node
			if captureName == "class.def" || captureName == "interface.def" || captureName == "struct.def" || captureName == "enum.def" {
				classInfo["type"] = captureName
				classInfo["start_line"] = int(node.StartPosition().Row) + 1
				classInfo["end_line"] = int(node.EndPosition().Row) + 1
			} else if captureName == "class.name" || captureName == "interface.name" || captureName == "struct.name" || captureName == "enum.name" {
				classInfo[string(symodels.ClassName)] = langutils.GetNodeText(&node, src)
			}
		}
		if len(classInfo) > 0 {
			classes = append(classes, classInfo)
		}
	}
	return classes
}

// AnalyzeVariableInfos 分析变量信息
func (p *CSharpLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var variables []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		varInfo := make(map[string]interface{})
		for _, capture := range match.Captures {
			captureName := p.query.CaptureNames()[capture.Index]
			node := capture.Node
			if captureName == "field.def" || captureName == "property.def" {
				varInfo[string(symodels.VarCategory)] = captureName
				varInfo[string(symodels.VarStart)] = int(node.StartPosition().Row) + 1
				varInfo[string(symodels.VarEnd)] = int(node.EndPosition().Row) + 1
			} else if captureName == "field.name" || captureName == "property.name" {
				varInfo[string(symodels.VarName)] = langutils.GetNodeText(&node, src)
			}
		}
		if len(varInfo) > 0 {
			variables = append(variables, varInfo)
		}
	}
	return variables
}

// AnalyzeDependentInfos 分析依赖信息
func (p *CSharpLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	var imports []string
	var namespaces []string

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			captureName := p.query.CaptureNames()[capture.Index]
			node := capture.Node

			if captureName == "using.name" {
				imports = append(imports, langutils.GetNodeText(&node, src))
			} else if captureName == "namespace.name" {
				namespaces = append(namespaces, langutils.GetNodeText(&node, src))
			}
		}
	}

	deps[string(symodels.DepsImports)] = imports
	deps[string(symodels.DepsNamespaces)] = namespaces
	return deps
}

// AnalyzeGlobalCodeCalls 分析全局代码调用 (C#通常没有全局脚本代码)
func (p *CSharpLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	return nil
}

// generateCSharpMethodID 生成方法唯一ID
func generateCSharpMethodID(methodInfo map[string]interface{}) string {
	name, _ := methodInfo[string(symodels.MethodName)].(string)
	start, _ := methodInfo[string(symodels.MethodStart)].(int)
	return fmt.Sprintf("method_%s_%d", name, start)
}
