package parse_php

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"strings"
)

// analyzeMethodInfos 分析方法信息
func (p *PHPLanguageParser) analyzeMethodInfos(rootNode *treesitter.Node, sourceCode []byte, path string) []symodels.MethodInfo {
	var methodInfos []symodels.MethodInfo

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			name := p.query.CaptureNames()[capture.Index]
			// Ensure we are looking at the definition node, not its children
			if name == "method.def" || name == "function.def" {
				node := &capture.Node
				methodInfo := p.parseMethodInfo(node, sourceCode, path)
				if methodInfo != nil {
					methodInfos = append(methodInfos, *methodInfo)
				}
			}
		}
	}

	return methodInfos
}

// parseMethodInfo 解析方法信息
func (p *PHPLanguageParser) parseMethodInfo(node *treesitter.Node, sourceCode []byte, path string) *symodels.MethodInfo {
	methodInfo := symodels.MethodInfo{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, node, sourceCode)

	var parameters []symodels.ParamInfo
	var modifiers []symodels.Modifier
	var modifierStrings []string
	var calls []symodels.CalleeInfo

	isDirectChild := func(child *treesitter.Node) bool {
		return child.Parent() != nil && child.Parent().Id() == node.Id()
	}
	isParamChild := func(child *treesitter.Node) bool {
		parent := child.Parent()
		if parent != nil && parent.Parent() != nil && parent.Parent().Id() == node.Id() {
			return true
		}
		return false
	}

	for match := matches.Next(); match != nil; match = matches.Next() {
		currentParam := symodels.ParamInfo{}
		isParamMatch := false

		isCallMatch := false
		var callName string
		var callNode *treesitter.Node

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			cnode := &capture.Node

			if isDirectChild(cnode) {
				switch cname {
				case "method.name", "function.name":
					methodInfo.Name = langutils.GetNodeText(cnode, sourceCode)
				case "method.return_type", "function.return_type":
					returnType := langutils.GetNodeText(cnode, sourceCode)
					if returnType != "" {
						methodInfo.Returns = []symodels.ReturnInfo{{Type: returnType}}
					}
				case "method.visibility":
					vis := langutils.GetNodeText(cnode, sourceCode)
					if vis != "" {
						modifierStrings = append(modifierStrings, vis)
						modifiers = append(modifiers, symodels.Modifier(vis))
					}
				case "method.modifier.static", "method.modifier.abstract", "method.modifier.final", "method.modifier.readonly":
					mod := langutils.GetNodeText(cnode, sourceCode)
					if mod != "" {
						modifierStrings = append(modifierStrings, mod)
						modifiers = append(modifiers, symodels.Modifier(mod))
					}
				}
			}

			if strings.HasPrefix(cname, "param.") {
				if isParamChild(cnode) {
					isParamMatch = true
					if cname == "param.name" {
						currentParam.Name = langutils.GetNodeText(cnode, sourceCode)
					} else if cname == "param.type" {
						currentParam.Type = langutils.GetNodeText(cnode, sourceCode)
					} else if cname == "param.default" {
						currentParam.Default = langutils.GetNodeText(cnode, sourceCode)
					}
				}
			}

			if cname == "call.name" || cname == "call.expr" {
				isCallMatch = true
				callName = langutils.GetNodeText(cnode, sourceCode)
				callNode = cnode
			}
		}

		if isParamMatch && (currentParam.Name != "" || currentParam.Type != "" || currentParam.Default != "") {
			currentParam.Index = len(parameters)
			parameters = append(parameters, currentParam)
		}

		if isCallMatch && callNode != nil {
			callInfo := symodels.CalleeInfo{
				Name:      callName,
				StartLine: int(callNode.StartPosition().Row) + 1,
				EndLine:   int(callNode.EndPosition().Row) + 1,
			}
			calls = append(calls, callInfo)
		}
	}

	methodInfo.Params = parameters
	methodInfo.Modifiers = modifiers
	methodInfo.CalledMethods = calls

	paramsNode := langutils.GetChildByFieldName(node, "parameters")
	if paramsNode != nil {
		var parsedParams []symodels.ParamInfo
		for i := 0; i < int(paramsNode.ChildCount()); i++ {
			child := paramsNode.Child(uint(i))
			if child.Kind() != "parameter" && child.Kind() != "variadic_parameter" {
				continue
			}
			param := symodels.ParamInfo{}
			nameNode := child.ChildByFieldName("name")
			if nameNode != nil {
				pName := langutils.GetNodeText(nameNode, sourceCode)
				paramText := langutils.GetNodeText(child, sourceCode)
				if strings.Contains(paramText, "...") && !strings.HasPrefix(pName, "...") {
					param.IsVariadic = true
				}
				param.Name = pName
			}
			typeNode := child.ChildByFieldName("type")
			if typeNode != nil {
				tstr := langutils.GetNodeText(typeNode, sourceCode)
				nullable := false
				tn := strings.TrimSpace(tstr)
				if strings.HasPrefix(tn, "?") {
					nullable = true
					tn = strings.TrimPrefix(tn, "?")
				}
				tn = strings.ReplaceAll(tn, " | ", "|")
				tn = strings.ReplaceAll(tn, " |", "|")
				tn = strings.ReplaceAll(tn, "| ", "|")
				param.Type = tstr
				param.TypeNormalized = tn
				if nullable {
					param.IsNullable = true
				}
			}
			defNode := child.ChildByFieldName("default_value")
			if defNode == nil {
				defNode = child.ChildByFieldName("default")
			}
			if defNode == nil {
				defNode = child.ChildByFieldName("value")
			}
			if defNode != nil {
				param.Default = langutils.GetNodeText(defNode, sourceCode)
			}
			if param.Name != "" || param.Type != "" || param.Default != "" {
				param.Index = len(parsedParams)
				parsedParams = append(parsedParams, param)
			}
		}
		if len(parsedParams) > 0 {
			methodInfo.Params = parsedParams
		}
	}

	startPos := node.StartPosition()
	endPos := node.EndPosition()
	methodInfo.Start = int(startPos.Row) + 1
	methodInfo.End = int(endPos.Row) + 1

	hasVisibility := false
	for _, mod := range modifierStrings {
		if mod == string(symodels.ModifierPublic) || mod == string(symodels.ModifierProtected) || mod == string(symodels.ModifierPrivate) {
			hasVisibility = true
			break
		}
	}
	if !hasVisibility {
		modifierStrings = append(modifierStrings, string(symodels.ModifierPublic))
		modifiers = append(modifiers, symodels.ModifierPublic)
		methodInfo.Modifiers = modifiers
	}

	methodName := methodInfo.Name
	nodeType := langutils.GetNodeType(node)
	methodType := string(symodels.MethodTypeGeneral)
	if nodeType == "method_declaration" {
		if methodName == "__construct" {
			methodType = string(symodels.MethodTypeConstruct)
		} else if len(methodName) >= 2 && methodName[:2] == "__" {
			methodType = string(symodels.MethodTypeMagic)
		} else {
			methodType = string(symodels.MethodTypeClass)
		}
	} else if nodeType == "function_definition" {
		methodType = string(symodels.MethodTypeGeneral)
	}
	methodInfo.MethodType = methodType
	methodInfo.UniqId = langutils.GenMethodID(path, methodName, methodInfo.Start)
	langutils.UpdateMethodModifiers(modifierStrings, &methodInfo)

	return &methodInfo
}
