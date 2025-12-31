package analysis

import (
	"fmt"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

// AnalyzeMethodInfos 分析Java方法信息
func (p *JavaLanguageParser) AnalyzeMethodInfos(rootNode *tree_sitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{} {
	var methodInfos []map[string]interface{}
	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			if cname == "method.def" || cname == "constructor.def" {
				node := capture.Node
				methodInfo := parseJavaMethodInfo(&node, sourceCode, dependentInfos)
				if methodInfo != nil {
					methodInfos = append(methodInfos, methodInfo)
				}
			}
		}
	}
	return methodInfos
}

// parseJavaMethodInfo 解析Java方法信息
func parseJavaMethodInfo(node *tree_sitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) map[string]interface{} {
	methodInfo := make(map[string]interface{})

	// 获取方法名
	nameNode := getChildByFieldName(node, "name")
	if nameNode != nil {
		methodInfo[string(symodels.MethodName)] = getNodeText(nameNode, sourceCode)
	}

	// 获取位置信息
	startPos := node.StartPosition()
	endPos := node.EndPosition()
	methodInfo[string(symodels.MethodStart)] = int(startPos.Row) + 1
	methodInfo[string(symodels.MethodEnd)] = int(endPos.Row) + 1

	// 获取参数信息
	parametersNode := getChildByFieldName(node, "parameters")
	if parametersNode != nil {
		parameters := parseJavaParameters(parametersNode, sourceCode)
		methodInfo[string(symodels.MethodParams)] = parameters
	}

	// 获取返回类型
	returnTypeNode := getChildByFieldName(node, "type")
	if returnTypeNode != nil {
		methodInfo["return_type"] = getNodeText(returnTypeNode, sourceCode)
	}

	// 判断是否构造函数
	isConstructor := node.Kind() == "constructor_declaration"
	methodInfo["is_constructor"] = isConstructor

	// 设置方法类型
	methodType := symodels.MethodTypeGeneral
	if isConstructor {
		methodType = symodels.MethodTypeConstruct
	}
	methodInfo[string(symodels.MethodType)] = methodType

	// 获取修饰符
	modifiers := parseJavaModifiers(node, sourceCode)
	methodInfo[string(symodels.MethodModifiers)] = modifiers

	// 判断修饰符
	for _, modifier := range modifiers {
		if modifier == "static" {
			methodInfo[string(symodels.MethodIsStatic)] = true
		} else if modifier == "abstract" {
			methodInfo[string(symodels.MethodIsAbstract)] = true
		} else if modifier == "public" {
			methodInfo[string(symodels.MethodIsPublic)] = true
		}
	}

	// 分析方法调用关系
	// 为了使用统一DSL查询，这里通过解析器实例进行调用捕获
	jp := NewJavaLanguageParser()
	methodInfo[string(symodels.MethodCalled)] = jp.analyzeCalls(node, sourceCode)

	// 生成唯一ID
	methodInfo[string(symodels.MethodUniqID)] = generateMethodID(methodInfo)

	return methodInfo
}

// parseJavaParameters 解析Java参数列表
func parseJavaParameters(node *tree_sitter.Node, sourceCode []byte) []map[string]interface{} {
	var parameters []map[string]interface{}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if getNodeType(child) == "formal_parameter" {
			param := make(map[string]interface{})

			// 获取参数名
			nameNode := getChildByFieldName(child, "name")
			if nameNode != nil {
				param["name"] = getNodeText(nameNode, sourceCode)
			}

			// 获取参数类型
			typeNode := getChildByFieldName(child, "type")
			if typeNode != nil {
				param["type"] = getNodeText(typeNode, sourceCode)
			}

			parameters = append(parameters, param)
		}
	}

	return parameters
}

// analyzeJavaCalls 解析Java方法体内调用信息
func (p *JavaLanguageParser) analyzeCalls(scope *tree_sitter.Node, src []byte) []map[string]interface{} {
	var calls []map[string]interface{}
	cur := tree_sitter.NewQueryCursor()
	defer cur.Close()

	// 使用统一DSL查询，捕获 @call.name
	matches := cur.Matches(p.query, scope, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, c := range match.Captures {
			// 仅处理调用名捕获
			// 注意：CaptureNames 来自同一个查询对象
			names := p.query.CaptureNames()
			name := names[c.Index]
			if name == "call.name" {
				n := c.Node
				nm := getNodeText(&n, src)
				recv, fname, kind := NormalizeCallName(nm, symodels.Java)
				calls = append(calls, map[string]interface{}{
					"name":       nm,
					"func_name":  fname,
					"receiver":   recv,
					"call_kind":  kind,
					"start_line": int(n.StartPosition().Row) + 1,
					"end_line":   int(n.EndPosition().Row) + 1,
				})
			}
		}
	}
	return calls
}

// generateMethodID 生成方法唯一ID
func generateMethodID(methodInfo map[string]interface{}) string {
	name, _ := methodInfo[string(symodels.MethodName)].(string)
	start, _ := methodInfo[string(symodels.MethodStart)].(int)
	return fmt.Sprintf("method_%s_%d", name, start)
}
