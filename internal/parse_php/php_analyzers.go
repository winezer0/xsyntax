package parse_php

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"strings"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

// analyzeDependentInfos 分析依赖信息
func (p *PHPLanguageParser) analyzeDependentInfos(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	dependentInfos := make(map[string]interface{})

	dependentInfos[string(symodels.DepsNamespaces)] = p.analyzeNamespaces(rootNode, sourceCode)
	dependentInfos[string(symodels.DepsImports)] = p.analyzeImports(rootNode, sourceCode)
	dependentInfos[string(symodels.DepsClasses)] = p.analyzeClassDefinitions(rootNode, sourceCode)
	dependentInfos[string(symodels.DepsFunctions)] = p.analyzeFunctionDefinitions(rootNode, sourceCode)

	return dependentInfos
}

// analyzeMethodInfos 分析方法信息
func (p *PHPLanguageParser) analyzeMethodInfos(rootNode *treesitter.Node, sourceCode []byte) []map[string]interface{} {
	var methodInfos []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			name := p.query.CaptureNames()[capture.Index]
			// Ensure we are looking at the definition node, not its children
			if name == "method.def" || name == "function.def" {
				node := &capture.Node
				methodInfo := p.parseMethodInfo(node, sourceCode)
				if methodInfo != nil {
					methodInfos = append(methodInfos, methodInfo)
				}
			}
		}
	}

	return methodInfos
}

// analyzeClassInfos 分析类信息
func (p *PHPLanguageParser) analyzeClassInfos(rootNode *treesitter.Node, sourceCode []byte) []map[string]interface{} {
	var classInfos []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			name := p.query.CaptureNames()[capture.Index]
			if name == "class.def" || name == "interface.def" {
				node := &capture.Node
				classInfo := p.parseClassInfo(node, sourceCode)
				if classInfo != nil {
					classInfos = append(classInfos, classInfo)
				}
			}
		}
	}

	return classInfos
}

// analyzeVariableInfos 分析变量信息
func (p *PHPLanguageParser) analyzeVariableInfos(rootNode *treesitter.Node, sourceCode []byte) []map[string]interface{} {
	var variableInfos []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			name := p.query.CaptureNames()[capture.Index]
			if name == "variable" || name == "constant" {
				node := &capture.Node
				variableInfo := p.parseVariableInfo(node, sourceCode)
				if variableInfo != nil {
					variableInfos = append(variableInfos, variableInfo)
				}
			}
		}
	}

	return variableInfos
}

// parseMethodInfo 解析方法信息
func (p *PHPLanguageParser) parseMethodInfo(node *treesitter.Node, sourceCode []byte) map[string]interface{} {
	methodInfo := make(map[string]interface{})

	// Default values
	methodInfo[string(symodels.MethodModifiers)] = []string{}
	methodInfo[string(symodels.MethodParams)] = []map[string]interface{}{}
	methodInfo[string(symodels.MethodCalledMethods)] = []map[string]interface{}{}

	// Run query on the method node to extract details
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, node, sourceCode)

	var parameters []map[string]interface{}
	var modifiers []string
	var calls []map[string]interface{}

	// Helper to check if a node is a direct child (or close enough)
	isDirectChild := func(child *treesitter.Node) bool {
		return child.Parent() != nil && child.Parent().Id() == node.Id()
	}
	// Parameters are children of formal_parameters which is child of method
	isParamChild := func(child *treesitter.Node) bool {
		// simple_parameter -> formal_parameters -> method
		parent := child.Parent()
		if parent != nil && parent.Parent() != nil && parent.Parent().Id() == node.Id() {
			return true
		}
		return false
	}

	for match := matches.Next(); match != nil; match = matches.Next() {
		// Process captures

		// Parameter collection buffer for current match
		currentParam := make(map[string]interface{})
		isParamMatch := false

		isCallMatch := false
		var callName string
		var callNode *treesitter.Node

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			cnode := &capture.Node

			// Method Details
			if isDirectChild(cnode) {
				// Only if direct child (name, return type) or modifier
				switch cname {
				case "method.name", "function.name":
					methodInfo[string(symodels.MethodName)] = langutils.GetNodeText(cnode, sourceCode)
				case "method.return_type", "function.return_type":
					methodInfo[string(symodels.MethodReturns)] = langutils.GetNodeText(cnode, sourceCode)
				case "method.visibility":
					methodInfo[string(symodels.MethodModifiers)] = langutils.GetNodeText(cnode, sourceCode)
				case "method.modifier.static", "method.modifier.abstract", "method.modifier.final", "method.modifier.readonly":
					modifiers = append(modifiers, langutils.GetNodeText(cnode, sourceCode))
				}
			}

			// Params
			if strings.HasPrefix(cname, "param.") {
				if isParamChild(cnode) {
					isParamMatch = true
					if cname == "param.name" {
						currentParam[string(symodels.ParamName)] = langutils.GetNodeText(cnode, sourceCode)
					} else if cname == "param.type" {
						currentParam[string(symodels.ParamType)] = langutils.GetNodeText(cnode, sourceCode)
					} else if cname == "param.default" {
						currentParam[string(symodels.ParamDefault)] = langutils.GetNodeText(cnode, sourceCode)
					}
				}
			}

			// Calls (Deep search allowed)
			if cname == "call.name" || cname == "call.expr" {
				isCallMatch = true
				callName = langutils.GetNodeText(cnode, sourceCode)
				callNode = cnode
			}
		}

		if isParamMatch && len(currentParam) > 0 {
			currentParam[string(symodels.ParamIndex)] = len(parameters)
			parameters = append(parameters, currentParam)
		}

		if isCallMatch && callNode != nil {
			callInfo := map[string]interface{}{
				string(symodels.CallName):  callName,
				string(symodels.CallStart): int(callNode.StartPosition().Row) + 1,
				string(symodels.CallEnd):   int(callNode.EndPosition().Row) + 1,
			}
			calls = append(calls, callInfo)
		}
	}

	methodInfo[string(symodels.MethodParams)] = parameters
	methodInfo[string(symodels.MethodModifiers)] = modifiers
	methodInfo[string(symodels.MethodCalledMethods)] = calls

	// 直接从 AST 提取参数（覆盖 query 的简单捕获）
	paramsNode := langutils.GetChildByFieldName(node, "parameters")
	if paramsNode != nil {
		var parsedParams []map[string]interface{}
		for i := 0; i < int(paramsNode.ChildCount()); i++ {
			child := paramsNode.Child(uint(i))
			if child.Kind() != "parameter" && child.Kind() != "variadic_parameter" {
				continue
			}
			param := map[string]interface{}{}
			nameNode := child.ChildByFieldName("name")
			if nameNode != nil {
				pName := langutils.GetNodeText(nameNode, sourceCode)
				paramText := langutils.GetNodeText(child, sourceCode)
				if strings.Contains(paramText, "...") && !strings.HasPrefix(pName, "...") {
					param[string(symodels.ParamIsVariadic)] = true
				}
				param[string(symodels.ParamName)] = pName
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
				param[string(symodels.ParamType)] = tstr
				param[string(symodels.ParamTypeNormalized)] = tn
				if nullable {
					param[string(symodels.ParamIsNullable)] = true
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
				param[string(symodels.ParamDefault)] = langutils.GetNodeText(defNode, sourceCode)
			}
			if len(param) > 0 {
				param[string(symodels.ParamIndex)] = len(parsedParams)
				parsedParams = append(parsedParams, param)
			}
		}
		if len(parsedParams) > 0 {
			methodInfo[string(symodels.MethodParams)] = parsedParams
		}
	}

	// Position
	startPos := node.StartPosition()
	endPos := node.EndPosition()
	methodInfo[string(symodels.MethodStart)] = int(startPos.Row) + 1
	methodInfo[string(symodels.MethodEnd)] = int(endPos.Row) + 1

	// Default visibility
	if _, ok := methodInfo[string(symodels.MethodModifiers)]; !ok {
		methodInfo[string(symodels.MethodModifiers)] = string(symodels.ModifierPublic)
	}

	// Method Type Logic
	methodName := ""
	if name, ok := methodInfo[string(symodels.MethodName)].(string); ok {
		methodName = name
	}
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
	methodInfo[string(symodels.MethodType)] = methodType

	methodInfo[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(methodInfo)

	return methodInfo
}

// parseClassInfo 解析类信息
func (p *PHPLanguageParser) parseClassInfo(node *treesitter.Node, sourceCode []byte) map[string]interface{} {
	classInfo := make(map[string]interface{})
	classInfo[string(symodels.ClassModifiers)] = string(symodels.ModifierPublic) // Default?

	// Run query on class node
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, node, sourceCode)

	var methods []map[string]interface{}
	var properties []map[string]interface{}
	var interfaces []string
	var modifiers []string

	// Ownership check
	isDirectChild := func(child *treesitter.Node) bool {
		return child.Parent() != nil && child.Parent().Id() == node.Id()
	}
	// Methods/Props are children of 'body' which is child of class
	isMember := func(child *treesitter.Node) bool {
		parent := child.Parent() // body
		if parent != nil && parent.Parent() != nil && parent.Parent().Id() == node.Id() {
			return true
		}
		return false
	}
	// Interface clause: class_declaration -> class_interface_clause -> name
	// OR class_declaration -> class_interface_clause -> qualified_name
	// But capture is @class.implements
	// @class.implements matches the name node.
	// Its parent is class_interface_clause. Parent.Parent is class.
	isInterface := func(child *treesitter.Node) bool {
		parent := child.Parent()
		if parent != nil && parent.Parent() != nil && parent.Parent().Id() == node.Id() {
			return true
		}
		return false
	}

	for match := matches.Next(); match != nil; match = matches.Next() {
		// Properties
		isPropMatch := false
		currProp := make(map[string]interface{})
		var propModifiers []string

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			cnode := &capture.Node

			// Class Details
			if isDirectChild(cnode) || isMember(cnode) {
				// Note: base_clause is a child. The name inside is grandchild.
				// Our query: (base_clause (qualified_name) @class.extends)
				// qualified_name -> base_clause -> class
				if cname == "class.name" || cname == "interface.name" {
					classInfo[string(symodels.ClassName)] = langutils.GetNodeText(cnode, sourceCode)
				} else if cname == "class.extends" || cname == "interface.extends" {
					if isInterface(cnode) {
						classInfo[string(symodels.ClassExtends)] = langutils.GetNodeText(cnode, sourceCode)
					}
				} else if cname == "class.implements" {
					if isInterface(cnode) {
						interfaces = append(interfaces, langutils.GetNodeText(cnode, sourceCode))
					}
				} else if cname == "class.modifier.final" || cname == "class.modifier.abstract" || cname == "class.modifier.readonly" {
					if isDirectChild(cnode) {
						modifiers = append(modifiers, langutils.GetNodeText(cnode, sourceCode))
					}
				}
			}

			// Members: Methods and Properties
			if cname == "method.def" {
				// If this method is a direct member of this class
				if isMember(cnode) {
					// We can't easily recurse `parseMethodInfo` here because we are iterating matches.
					// `parseMethodInfo` also runs a query.
					// Calling it is fine.
					mInfo := p.parseMethodInfo(cnode, sourceCode)
					if mInfo != nil {
						methods = append(methods, mInfo)
					}
				}
			}
		}

		// Re-iterate captures to process property if this match is a property match
		var propDef *treesitter.Node
		for _, capture := range match.Captures {
			if p.query.CaptureNames()[capture.Index] == "property.def" {
				propDef = &capture.Node
				break
			}
		}

		if propDef != nil && isMember(propDef) {
			// This is a property of this class
			isPropMatch = true
			currProp[string(symodels.ClassModifiers)] = []string{}

			// Now extract details from this match
			for _, capture := range match.Captures {
				cname := p.query.CaptureNames()[capture.Index]
				cnode := &capture.Node

				if cname == "property.name" {
					currProp[string(symodels.VarName)] = langutils.GetNodeText(cnode, sourceCode)
				} else if cname == "property.default" {
					currProp[string(symodels.VarDefault)] = langutils.GetNodeText(cnode, sourceCode)
				} else if cname == "property.visibility" {
					vis := langutils.GetNodeText(cnode, sourceCode)
					currProp[string(symodels.VarModifiers)] = vis
					propModifiers = append(propModifiers, vis)
				} else if cname == "property.static" || cname == "property.readonly" {
					propModifiers = append(propModifiers, langutils.GetNodeText(cnode, sourceCode))
				}
			}
			currProp[string(symodels.ClassModifiers)] = propModifiers

			// Default visibility
			if _, ok := currProp[string(symodels.VarModifiers)]; !ok {
				currProp[string(symodels.VarModifiers)] = string(symodels.ModifierPublic)
				// Add public to modifiers if not present?
				// If no visibility modifier was found, it is public.
				// Should we add "public" to modifiers list explicitly?
				// Usually yes for consistency.
				// Check if "public" is already in modifiers? (No, because we just checked visibility key)
				// But wait, if user didn't write "public" (e.g. "var $x;"), it's public.
				// If I add "public" here, it reflects the effective visibility.
				// Let's add it.
				propModifiers = append(propModifiers, string(symodels.ModifierPublic))
				currProp[string(symodels.ClassModifiers)] = propModifiers
			}

			// Position
			startPos := propDef.StartPosition()
			endPos := propDef.EndPosition()
			currProp[string(symodels.VarStart)] = int(startPos.Row) + 1
			currProp[string(symodels.VarEnd)] = int(endPos.Row) + 1
		}

		if isPropMatch {
			properties = append(properties, currProp)
		}
	}

	classInfo[string(symodels.ClassMethods)] = methods
	classInfo[string(symodels.ClassProperties)] = properties
	classInfo[string(symodels.ClassInterfaces)] = interfaces
	classInfo[string(symodels.ClassModifiers)] = modifiers

	classInfo[string(symodels.ClassIsInterface)] = langutils.GetNodeType(node) == "interface_declaration"

	startPos := node.StartPosition()
	endPos := node.EndPosition()
	classInfo[string(symodels.ClassStart)] = int(startPos.Row) + 1
	classInfo[string(symodels.ClassEnd)] = int(endPos.Row) + 1

	classInfo[string(symodels.ClassUniqID)] = langutils.GenerateClassID(classInfo)

	return classInfo
}

// parseVariableInfo 解析变量信息
func (p *PHPLanguageParser) parseVariableInfo(node *treesitter.Node, sourceCode []byte) map[string]interface{} {
	variableInfo := make(map[string]interface{})

	variableInfo[string(symodels.VarName)] = langutils.GetNodeText(node, sourceCode)

	startPos := node.StartPosition()
	endPos := node.EndPosition()
	variableInfo[string(symodels.VarStart)] = int(startPos.Row) + 1
	variableInfo[string(symodels.VarEnd)] = int(endPos.Row) + 1

	variableInfo[string(symodels.VarNameType)] = langutils.GetNodeType(node)

	return variableInfo
}

// analyzeNamespaces 分析命名空间
func (p *PHPLanguageParser) analyzeNamespaces(rootNode *treesitter.Node, sourceCode []byte) []map[string]interface{} {
	var namespaces []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		var nsNode *treesitter.Node
		var name string
		isNS := false

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			if cname == "namespace.def" {
				isNS = true
				nsNode = &capture.Node
			} else if cname == "namespace.name" {
				name = langutils.GetNodeText(&capture.Node, sourceCode)
			}
		}

		if isNS && nsNode != nil {
			nsInfo := make(map[string]interface{})
			nsInfo[string(symodels.ClassName)] = name
			startPos := nsNode.StartPosition()
			endPos := nsNode.EndPosition()
			nsInfo[string(symodels.ClassStart)] = int(startPos.Row) + 1
			nsInfo[string(symodels.ClassEnd)] = int(endPos.Row) + 1
			namespaces = append(namespaces, nsInfo)
		}
	}
	return namespaces
}

// analyzeImports 分析导入语句
// TODO 需要修复，deps应该保留导入的类信息  DepsImports    DepInfoField = "imports"    // 依赖的导入信息 	DepsNamespaces DepInfoField = "namespaces" // 依赖的命名空间信息
func (p *PHPLanguageParser) analyzeImports(rootNode *treesitter.Node, sourceCode []byte) []map[string]interface{} {
	var imports []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			if cname == "import.use" || cname == "import.include" || cname == "import.require" {
				node := &capture.Node
				importInfo := make(map[string]interface{})
				importInfo[string(symodels.DepsImports)] = langutils.GetNodeText(node, sourceCode)
				imports = append(imports, importInfo)
			}
		}
	}
	return imports
}

// analyzeClassDefinitions (Lightweight for dependency info)
func (p *PHPLanguageParser) analyzeClassDefinitions(rootNode *treesitter.Node, sourceCode []byte) []map[string]interface{} {
	var classes []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		var classNode *treesitter.Node
		var name string
		isClass := false

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			if cname == "class.def" || cname == "interface.def" {
				isClass = true
				classNode = &capture.Node
			} else if cname == "class.name" || cname == "interface.name" {
				name = langutils.GetNodeText(&capture.Node, sourceCode)
			}
		}

		if isClass && classNode != nil {
			classInfo := make(map[string]interface{})
			classInfo[string(symodels.ClassName)] = name
			classInfo[string(symodels.ClassType)] = langutils.GetNodeType(classNode)
			startPos := classNode.StartPosition()
			endPos := classNode.EndPosition()
			classInfo[string(symodels.ClassStart)] = int(startPos.Row) + 1
			classInfo[string(symodels.ClassEnd)] = int(endPos.Row) + 1
			classes = append(classes, classInfo)
		}
	}
	return classes
}

// analyzeFunctionDefinitions (Lightweight)
func (p *PHPLanguageParser) analyzeFunctionDefinitions(rootNode *treesitter.Node, sourceCode []byte) []map[string]interface{} {
	var functions []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		var funcNode *treesitter.Node
		var name string
		isFunc := false

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			if cname == "function.def" {
				isFunc = true
				funcNode = &capture.Node
			} else if cname == "function.name" {
				name = langutils.GetNodeText(&capture.Node, sourceCode)
			}
		}

		if isFunc && funcNode != nil {
			funcInfo := make(map[string]interface{})
			funcInfo[string(symodels.MethodName)] = name
			startPos := funcNode.StartPosition()
			endPos := funcNode.EndPosition()
			funcInfo[string(symodels.MethodStart)] = int(startPos.Row) + 1
			funcInfo[string(symodels.MethodEnd)] = int(endPos.Row) + 1
			functions = append(functions, funcInfo)
		}
	}
	return functions
}
