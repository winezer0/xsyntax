package parse_php

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langutils"
	"strings"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

// AnalyzeDependentInfos 分析依赖信息
func (p *PHPLanguageParser) AnalyzeDependentInfos(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	dependentInfos := make(map[string]interface{})

	dependentInfos["namespaces"] = p.analyzeNamespaces(rootNode, sourceCode)
	dependentInfos["imports"] = p.analyzeImports(rootNode, sourceCode)
	dependentInfos["classes"] = p.analyzeClassDefinitions(rootNode, sourceCode)
	dependentInfos["functions"] = p.analyzeFunctionDefinitions(rootNode, sourceCode)

	return dependentInfos
}

// AnalyzeMethodInfos 分析方法信息
func (p *PHPLanguageParser) AnalyzeMethodInfos(rootNode *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{} {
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
				methodInfo := p.parseMethodInfo(node, sourceCode, dependentInfos)
				if methodInfo != nil {
					methodInfos = append(methodInfos, methodInfo)
				}
			}
		}
	}

	return methodInfos
}

// AnalyzeClassInfos 分析类信息
func (p *PHPLanguageParser) AnalyzeClassInfos(rootNode *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{} {
	var classInfos []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			name := p.query.CaptureNames()[capture.Index]
			if name == "class.def" || name == "interface.def" {
				node := &capture.Node
				classInfo := p.parseClassInfo(node, sourceCode, dependentInfos)
				if classInfo != nil {
					classInfos = append(classInfos, classInfo)
				}
			}
		}
	}

	return classInfos
}

// AnalyzeVariableInfos 分析变量信息
func (p *PHPLanguageParser) AnalyzeVariableInfos(rootNode *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{} {
	var variableInfos []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			name := p.query.CaptureNames()[capture.Index]
			if name == "variable" || name == "constant" {
				node := &capture.Node
				variableInfo := p.parseVariableInfo(node, sourceCode, dependentInfos)
				if variableInfo != nil {
					variableInfos = append(variableInfos, variableInfo)
				}
			}
		}
	}

	return variableInfos
}

// parseMethodInfo 解析方法信息
func (p *PHPLanguageParser) parseMethodInfo(node *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) map[string]interface{} {
	methodInfo := make(map[string]interface{})

	// Default values
	methodInfo[string(symodels.MethodModifiers)] = []string{}
	methodInfo[string(symodels.MethodParams)] = []map[string]interface{}{}
	methodInfo[string(symodels.MethodCalled)] = []map[string]interface{}{}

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
					methodInfo[string(symodels.MethodName)] = p.getNodeText(cnode, sourceCode)
				case "method.return_type", "function.return_type":
					methodInfo["return_type"] = p.getNodeText(cnode, sourceCode)
				case "method.visibility":
					methodInfo[string(symodels.MethodVisibility)] = p.getNodeText(cnode, sourceCode)
				case "method.modifier.static", "method.modifier.abstract", "method.modifier.final", "method.modifier.readonly":
					modifiers = append(modifiers, p.getNodeText(cnode, sourceCode))
				}
			}

			// Params
			if strings.HasPrefix(cname, "param.") {
				if isParamChild(cnode) {
					isParamMatch = true
					if cname == "param.name" {
						currentParam["name"] = p.getNodeText(cnode, sourceCode)
					} else if cname == "param.type" {
						currentParam["type"] = p.getNodeText(cnode, sourceCode)
					} else if cname == "param.default" {
						currentParam["default"] = p.getNodeText(cnode, sourceCode)
					}
				}
			}

			// Calls (Deep search allowed)
			if cname == "call.name" || cname == "call.expr" {
				isCallMatch = true
				callName = p.getNodeText(cnode, sourceCode)
				callNode = cnode
			}
		}

		if isParamMatch && len(currentParam) > 0 {
			currentParam["index"] = len(parameters)
			parameters = append(parameters, currentParam)
		}

		if isCallMatch && callNode != nil {
			callInfo := map[string]interface{}{
				"name":       callName,
				"start_line": int(callNode.StartPosition().Row) + 1,
				"end_line":   int(callNode.EndPosition().Row) + 1,
			}
			calls = append(calls, callInfo)
		}
	}

	methodInfo[string(symodels.MethodParams)] = parameters
	methodInfo[string(symodels.MethodModifiers)] = modifiers
	methodInfo[string(symodels.MethodCalled)] = calls

	// Position
	startPos := node.StartPosition()
	endPos := node.EndPosition()
	methodInfo[string(symodels.MethodStart)] = int(startPos.Row) + 1
	methodInfo[string(symodels.MethodEnd)] = int(endPos.Row) + 1

	// Default visibility
	if _, ok := methodInfo[string(symodels.MethodVisibility)]; !ok {
		methodInfo[string(symodels.MethodVisibility)] = "public"
	}

	// Method Type Logic
	methodName := ""
	if name, ok := methodInfo[string(symodels.MethodName)].(string); ok {
		methodName = name
	}
	nodeType := p.getNodeType(node)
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
func (p *PHPLanguageParser) parseClassInfo(node *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) map[string]interface{} {
	classInfo := make(map[string]interface{})

	classInfo[string(symodels.ClassModifiers)] = []string{}
	classInfo["visibility"] = "public" // Default?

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

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			cnode := &capture.Node

			// Class Details
			if isDirectChild(cnode) || isMember(cnode) {
				// Note: base_clause is a child. The name inside is grandchild.
				// Our query: (base_clause (qualified_name) @class.extends)
				// qualified_name -> base_clause -> class
				if cname == "class.name" || cname == "interface.name" {
					classInfo[string(symodels.ClassName)] = p.getNodeText(cnode, sourceCode)
				} else if cname == "class.extends" || cname == "interface.extends" {
					if isInterface(cnode) {
						classInfo[string(symodels.ClassExtends)] = p.getNodeText(cnode, sourceCode)
					}
				} else if cname == "class.implements" {
					if isInterface(cnode) {
						interfaces = append(interfaces, p.getNodeText(cnode, sourceCode))
					}
				} else if cname == "class.modifier.final" || cname == "class.modifier.abstract" || cname == "class.modifier.readonly" {
					if isDirectChild(cnode) {
						modifiers = append(modifiers, p.getNodeText(cnode, sourceCode))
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
					mInfo := p.parseMethodInfo(cnode, sourceCode, dependentInfos)
					if mInfo != nil {
						methods = append(methods, mInfo)
					}
				}
			}

			// Properties
			if strings.HasPrefix(cname, "property.") {
				// property_declaration -> body -> class
				// Wait, property_declaration is the node.
				// My query: (property_declaration ... (property_element (variable_name) @property.name))
				// The capture @property.name is grandchild of property_declaration.
				// property_declaration is child of body.
				// So @property.name is great-grandchild.

				// Let's check ownership of the property_declaration node?
				// But we only have the capture node.
				// We need to find if the property belongs to this class.

				// Simplified: if cname is property.name, check its ancestors.
				// But easier: check if property.def (the declaration) is a member.
				// But capture might not include property.def if I didn't capture it?
				// My scm has: `) @property.def`
				// So yes, I have the definition node.

				// If I see property.def capture, I check if it's a member.
				// Then I extract details from OTHER captures in the same match.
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
			currProp["modifiers"] = []string{}

			// Now extract details from this match
			for _, capture := range match.Captures {
				cname := p.query.CaptureNames()[capture.Index]
				cnode := &capture.Node

				if cname == "property.name" {
					currProp[string(symodels.VarName)] = p.getNodeText(cnode, sourceCode)
				} else if cname == "property.default" {
					currProp[string(symodels.VarDefault)] = p.getNodeText(cnode, sourceCode)
				} else if cname == "property.visibility" {
					currProp[string(symodels.VarVisibility)] = p.getNodeText(cnode, sourceCode)
				} else if cname == "property.static" || cname == "property.readonly" {
					modifiers = append(modifiers, p.getNodeText(cnode, sourceCode))
				}
			}
			currProp["modifiers"] = modifiers

			// Default visibility
			if _, ok := currProp[string(symodels.VarVisibility)]; !ok {
				currProp[string(symodels.VarVisibility)] = "public"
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

	classInfo[string(symodels.ClassIsInterface)] = p.getNodeType(node) == "interface_declaration"

	startPos := node.StartPosition()
	endPos := node.EndPosition()
	classInfo[string(symodels.ClassStart)] = int(startPos.Row) + 1
	classInfo[string(symodels.ClassEnd)] = int(endPos.Row) + 1

	classInfo[string(symodels.ClassUniqID)] = p.generateClassID(classInfo)

	return classInfo
}

// parseVariableInfo 解析变量信息
func (p *PHPLanguageParser) parseVariableInfo(node *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) map[string]interface{} {
	variableInfo := make(map[string]interface{})

	variableInfo[string(symodels.VarName)] = p.getNodeText(node, sourceCode)

	startPos := node.StartPosition()
	endPos := node.EndPosition()
	variableInfo[string(symodels.VarStart)] = int(startPos.Row) + 1
	variableInfo[string(symodels.VarEnd)] = int(endPos.Row) + 1

	variableInfo[string(symodels.VarNameType)] = p.getNodeType(node)
	variableInfo["full_text"] = p.getNodeText(node, sourceCode)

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
				name = p.getNodeText(&capture.Node, sourceCode)
			}
		}

		if isNS && nsNode != nil {
			nsInfo := make(map[string]interface{})
			nsInfo["name"] = name
			startPos := nsNode.StartPosition()
			endPos := nsNode.EndPosition()
			nsInfo["start"] = int(startPos.Row) + 1
			nsInfo["end"] = int(endPos.Row) + 1
			namespaces = append(namespaces, nsInfo)
		}
	}
	return namespaces
}

// analyzeImports 分析导入语句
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
				importInfo["type"] = p.getNodeType(node)
				importInfo["full_text"] = p.getNodeText(node, sourceCode)
				startPos := node.StartPosition()
				endPos := node.EndPosition()
				importInfo["start"] = int(startPos.Row) + 1
				importInfo["end"] = int(endPos.Row) + 1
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
				name = p.getNodeText(&capture.Node, sourceCode)
			}
		}

		if isClass && classNode != nil {
			classInfo := make(map[string]interface{})
			classInfo["name"] = name
			classInfo["type"] = p.getNodeType(classNode)
			startPos := classNode.StartPosition()
			endPos := classNode.EndPosition()
			classInfo["start"] = int(startPos.Row) + 1
			classInfo["end"] = int(endPos.Row) + 1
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
				name = p.getNodeText(&capture.Node, sourceCode)
			}
		}

		if isFunc && funcNode != nil {
			funcInfo := make(map[string]interface{})
			funcInfo["name"] = name
			startPos := funcNode.StartPosition()
			endPos := funcNode.EndPosition()
			funcInfo["start"] = int(startPos.Row) + 1
			funcInfo["end"] = int(endPos.Row) + 1
			functions = append(functions, funcInfo)
		}
	}
	return functions
}

// Helper methods
func (p *PHPLanguageParser) getNodeText(node *treesitter.Node, sourceCode []byte) string {
	if node == nil {
		return ""
	}
	return node.Utf8Text(sourceCode)
}

func (p *PHPLanguageParser) generateMethodID(methodInfo map[string]interface{}) string {
	name, _ := methodInfo[string(symodels.MethodName)].(string)
	start, _ := methodInfo[string(symodels.MethodStart)].(int)
	return fmt.Sprintf("method_%s_%d", name, start)
}

func (p *PHPLanguageParser) generateClassID(classInfo map[string]interface{}) string {
	name, _ := classInfo[string(symodels.ClassName)].(string)
	start, _ := classInfo[string(symodels.ClassStart)].(int)
	return fmt.Sprintf("class_%s_%d", name, start)
}

func (p *PHPLanguageParser) getNodeType(node *treesitter.Node) string {
	if node == nil {
		return ""
	}
	return node.Kind()
}
