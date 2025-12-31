package analysis

import (
	"fmt"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_c_sharp "github.com/tree-sitter/tree-sitter-c_sharp/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

// CSharpLanguageParser C#语言解析器
type CSharpLanguageParser struct {
	language *tree_sitter.Language
	query    *tree_sitter.Query
}

// NewCSharpLanguageParser 创建C#语言解析器
func NewCSharpLanguageParser() *CSharpLanguageParser {
	lang := tree_sitter.NewLanguage(tree_sitter_c_sharp.Language())
	q, err := tree_sitter.NewQuery(lang, queries.CSharpQueryStrict)
	if err != nil {
		q, err = tree_sitter.NewQuery(lang, queries.CSharpQueryLight)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile C# queries: %v", err))
		}
	}
	return &CSharpLanguageParser{
		language: lang,
		query:    q,
	}
}

func (p *CSharpLanguageParser) GetLanguage() *tree_sitter.Language {
	return p.language
}

func (p *CSharpLanguageParser) GetFileExtensions() []string {
	return []string{".cs"}
}

// ParseFile 解析文件
func (p *CSharpLanguageParser) ParseFile(filePath string, src []byte) (*symodels.FileParseResult, error) {
	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	tree := parser.Parse(src, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse C# file: %s", filePath)
	}
	defer tree.Close()

	rootNode := tree.RootNode()

	methodInfos := p.AnalyzeMethodInfos(rootNode, src, nil)
	if globalCalls := p.AnalyzeGlobalCodeCalls(rootNode, src); globalCalls != nil {
		methodInfos = append(methodInfos, globalCalls)
	}
	classInfos := p.AnalyzeClassInfos(rootNode, src, nil)
	variableInfos := p.AnalyzeVariableInfos(rootNode, src, nil)
	dependInfos := p.AnalyzeDependentInfos(rootNode, src)

	parsedInfo := &symodels.ParsedInfo{
		MethodInfos:   methodInfos,
		ClassInfos:    classInfos,
		VariableInfos: variableInfos,
		DependInfos:   dependInfos,
	}

	return &symodels.FileParseResult{
		RelativePath: filePath,
		ParsedInfo:   parsedInfo,
	}, nil
}

// AnalyzeMethodInfos 分析方法信息
func (p *CSharpLanguageParser) AnalyzeMethodInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var methods []map[string]interface{}
	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		info := make(map[string]interface{})
		var defNode *tree_sitter.Node
		var pNames []string
		var pTypes []string

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			n := capture.Node
			switch cname {
			case "method.def":
				tn := n
				defNode = &tn
				info[string(symodels.MethodType)] = symodels.MethodTypeGeneral
			case "constructor.def":
				tn := n
				defNode = &tn
				info[string(symodels.MethodType)] = symodels.MethodTypeConstruct
			case "method.name", "constructor.name":
				info[string(symodels.MethodName)] = getNodeText(&n, src)
			case "param.name":
				pNames = append(pNames, getNodeText(&n, src))
			case "param.type":
				pTypes = append(pTypes, getNodeText(&n, src))
			}
		}

		if defNode != nil {
			s := defNode.StartPosition()
			e := defNode.EndPosition()
			info[string(symodels.MethodStart)] = int(s.Row) + 1
			info[string(symodels.MethodEnd)] = int(e.Row) + 1
			// 返回类型
			if ret := getChildByFieldName(defNode, "type"); ret != nil {
				info[string(symodels.MethodReturns)] = getNodeText(ret, src)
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
					params = append(params, map[string]interface{}{"name": nval, "type": tval})
				}
				info[string(symodels.MethodParams)] = params
			}
			body := getChildByFieldName(defNode, "body")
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
func (p *CSharpLanguageParser) parseParams(node *tree_sitter.Node, src []byte) []string {
	var params []string
	count := int(node.NamedChildCount())
	for i := 0; i < count; i++ {
		child := node.NamedChild(uint(i))
		if getNodeType(child) == "parameter" {
			// type + name
			params = append(params, getNodeText(child, src))
		}
	}
	return params
}

// analyzeCalls 分析调用
func (p *CSharpLanguageParser) analyzeCalls(body *tree_sitter.Node, src []byte) []map[string]interface{} {
	var calls []map[string]interface{}
	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, body, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			node := capture.Node
			name := p.query.CaptureNames()[capture.Index]

			if name == "call.name" {
				callInfo := map[string]interface{}{
					"name":       getNodeText(&node, src),
					"start_line": int(node.StartPosition().Row) + 1,
					"end_line":   int(node.EndPosition().Row) + 1,
				}
				calls = append(calls, callInfo)
			}
		}
	}

	return calls
}

// AnalyzeClassInfos 分析类信息
func (p *CSharpLanguageParser) AnalyzeClassInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var classes []map[string]interface{}
	cursor := tree_sitter.NewQueryCursor()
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
				classInfo[string(symodels.ClassName)] = getNodeText(&node, src)
			}
		}
		if len(classInfo) > 0 {
			classes = append(classes, classInfo)
		}
	}
	return classes
}

// AnalyzeVariableInfos 分析变量信息
func (p *CSharpLanguageParser) AnalyzeVariableInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var variables []map[string]interface{}
	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		varInfo := make(map[string]interface{})
		for _, capture := range match.Captures {
			captureName := p.query.CaptureNames()[capture.Index]
			node := capture.Node
			if captureName == "field.def" || captureName == "property.def" {
				varInfo["category"] = captureName
				varInfo["start_line"] = int(node.StartPosition().Row) + 1
				varInfo["end_line"] = int(node.EndPosition().Row) + 1
			} else if captureName == "field.name" || captureName == "property.name" {
				varInfo[string(symodels.VarName)] = getNodeText(&node, src)
			}
		}
		if len(varInfo) > 0 {
			variables = append(variables, varInfo)
		}
	}
	return variables
}

// AnalyzeDependentInfos 分析依赖信息
func (p *CSharpLanguageParser) AnalyzeDependentInfos(root *tree_sitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	var imports []string
	var namespaces []string

	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			captureName := p.query.CaptureNames()[capture.Index]
			node := capture.Node

			if captureName == "using.name" {
				imports = append(imports, getNodeText(&node, src))
			} else if captureName == "namespace.name" {
				namespaces = append(namespaces, getNodeText(&node, src))
			}
		}
	}

	deps["imports"] = imports
	deps["namespaces"] = namespaces
	return deps
}

// AnalyzeGlobalCodeCalls 分析全局代码调用 (C#通常没有全局脚本代码)
func (p *CSharpLanguageParser) AnalyzeGlobalCodeCalls(rootNode *tree_sitter.Node, sourceCode []byte) map[string]interface{} {
	return nil
}

// generateCSharpMethodID 生成方法唯一ID
func generateCSharpMethodID(methodInfo map[string]interface{}) string {
	name, _ := methodInfo[string(symodels.MethodName)].(string)
	start, _ := methodInfo[string(symodels.MethodStart)].(int)
	return fmt.Sprintf("method_%s_%d", name, start)
}
