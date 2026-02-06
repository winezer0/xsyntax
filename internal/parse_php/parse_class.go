package parse_php

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

// parseClassInfo 解析类信息
func (p *PHPLanguageParser) parseClassInfo(node *treesitter.Node, sourceCode []byte, path string) *symodels.ClassInfo {
	classInfo := symodels.ClassInfo{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, node, sourceCode)

	var methods []symodels.MethodInfo
	var properties []symodels.PropertyInfo
	var interfaces []string
	var modifiers []symodels.Modifier
	var modifierStrings []string

	isDirectChild := func(child *treesitter.Node) bool {
		return child.Parent() != nil && child.Parent().Id() == node.Id()
	}
	isMember := func(child *treesitter.Node) bool {
		parent := child.Parent()
		if parent != nil && parent.Parent() != nil && parent.Parent().Id() == node.Id() {
			return true
		}
		return false
	}
	isInterface := func(child *treesitter.Node) bool {
		parent := child.Parent()
		if parent != nil && parent.Parent() != nil && parent.Parent().Id() == node.Id() {
			return true
		}
		return false
	}

	for match := matches.Next(); match != nil; match = matches.Next() {
		isPropMatch := false
		currProp := symodels.PropertyInfo{}
		var propModifiers []string

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			cnode := &capture.Node

			if isDirectChild(cnode) || isMember(cnode) {
				if cname == "class.name" || cname == "interface.name" {
					classInfo.Name = langutils.GetNodeText(cnode, sourceCode)
				} else if cname == "class.extends" || cname == "interface.extends" {
					if isInterface(cnode) {
						classInfo.Extends = langutils.GetNodeText(cnode, sourceCode)
					}
				} else if cname == "class.implements" {
					if isInterface(cnode) {
						interfaces = append(interfaces, langutils.GetNodeText(cnode, sourceCode))
					}
				} else if cname == "class.modifier.final" || cname == "class.modifier.abstract" || cname == "class.modifier.readonly" {
					if isDirectChild(cnode) {
						mod := langutils.GetNodeText(cnode, sourceCode)
						if mod != "" {
							modifierStrings = append(modifierStrings, mod)
							modifiers = append(modifiers, symodels.Modifier(mod))
						}
					}
				}
			}

			if cname == "method.def" {
				if isMember(cnode) {
					mInfo := p.parseMethodInfo(cnode, sourceCode, path)
					if mInfo != nil {
						methods = append(methods, *mInfo)
					}
				}
			}
		}

		var propDef *treesitter.Node
		for _, capture := range match.Captures {
			if p.query.CaptureNames()[capture.Index] == "property.def" {
				propDef = &capture.Node
				break
			}
		}

		if propDef != nil && isMember(propDef) {
			isPropMatch = true

			for _, capture := range match.Captures {
				cname := p.query.CaptureNames()[capture.Index]
				cnode := &capture.Node

				if cname == "property.name" {
					currProp.Name = langutils.GetNodeText(cnode, sourceCode)
				} else if cname == "property.default" {
					currProp.Default = langutils.GetNodeText(cnode, sourceCode)
				} else if cname == "property.visibility" {
					vis := langutils.GetNodeText(cnode, sourceCode)
					if vis != "" {
						propModifiers = append(propModifiers, vis)
					}
				} else if cname == "property.static" || cname == "property.readonly" {
					mod := langutils.GetNodeText(cnode, sourceCode)
					if mod != "" {
						propModifiers = append(propModifiers, mod)
					}
				}
			}

			hasVisibility := false
			for _, mod := range propModifiers {
				if mod == string(symodels.ModifierPublic) || mod == string(symodels.ModifierProtected) || mod == string(symodels.ModifierPrivate) {
					hasVisibility = true
					break
				}
			}
			if !hasVisibility {
				propModifiers = append(propModifiers, string(symodels.ModifierPublic))
			}

			currProp.Modifiers = propModifiers
			for _, mod := range propModifiers {
				if mod == string(symodels.ModifierPublic) {
					currProp.IsPublic = true
				}
				if mod == string(symodels.ModifierStatic) {
					currProp.IsStatic = true
				}
			}

			startPos := propDef.StartPosition()
			endPos := propDef.EndPosition()
			currProp.StartLine = int(startPos.Row) + 1
			currProp.EndLine = int(endPos.Row) + 1
		}

		if isPropMatch {
			properties = append(properties, currProp)
		}
	}

	classInfo.Methods = methods
	classInfo.Properties = properties
	classInfo.Interfaces = interfaces
	classInfo.Modifiers = modifiers
	classInfo.IsInterface = langutils.GetNodeType(node) == "interface_declaration"
	for _, mod := range modifierStrings {
		if mod == string(symodels.ModifierAbstract) {
			classInfo.IsAbstract = true
			break
		}
	}

	startPos := node.StartPosition()
	endPos := node.EndPosition()
	classInfo.Start = int(startPos.Row) + 1
	classInfo.End = int(endPos.Row) + 1
	classInfo.FullName = classInfo.Name
	classInfo.UniqID = langutils.GenClassID(path, classInfo.Name, classInfo.Start)

	return &classInfo
}

// analyzeClassInfos 分析类信息
func (p *PHPLanguageParser) analyzeClassInfos(rootNode *treesitter.Node, sourceCode []byte, path string) []symodels.ClassInfo {
	var classInfos []symodels.ClassInfo

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			name := p.query.CaptureNames()[capture.Index]
			if name == "class.def" || name == "interface.def" {
				node := &capture.Node
				classInfo := p.parseClassInfo(node, sourceCode, path)
				if classInfo != nil {
					classInfos = append(classInfos, *classInfo)
				}
			}
		}
	}

	return classInfos
}

// analyzeNamespaces 分析命名空间
func (p *PHPLanguageParser) analyzeNamespaces(rootNode *treesitter.Node, sourceCode []byte) []symodels.ClassInfo {
	var namespaces []symodels.ClassInfo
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
			nsInfo := symodels.ClassInfo{}
			nsInfo.Name = name
			startPos := nsNode.StartPosition()
			endPos := nsNode.EndPosition()
			nsInfo.Start = int(startPos.Row) + 1
			nsInfo.End = int(endPos.Row) + 1
			nsInfo.FullName = nsInfo.Name
			namespaces = append(namespaces, nsInfo)
		}
	}
	return namespaces
}

// analyzeClassDefinitions (Lightweight for dependency info)
func (p *PHPLanguageParser) analyzeClassDefinitions(rootNode *treesitter.Node, sourceCode []byte, path string) []symodels.ClassInfo {
	var classes []symodels.ClassInfo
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
			classInfo := symodels.ClassInfo{}
			classInfo.Name = name
			classInfo.IsInterface = langutils.GetNodeType(classNode) == "interface_declaration"
			startPos := classNode.StartPosition()
			endPos := classNode.EndPosition()
			classInfo.Start = int(startPos.Row) + 1
			classInfo.End = int(endPos.Row) + 1
			classInfo.FullName = classInfo.Name
			classInfo.UniqID = langutils.GenClassID(path, classInfo.Name, classInfo.Start)
			classes = append(classes, classInfo)
		}
	}
	return classes
}
