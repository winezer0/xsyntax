package parse_csharp

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *CSharpLanguageParser) analyzeDependentInfos(root *treesitter.Node, src []byte) []symodels.DependentInfo {
	var namespaces []symodels.ClassInfo
	classIndex := map[string]symodels.ClassInfo{}
	methodIndex := map[string]symodels.MethodInfo{}
	var importNames []string
	var namespaceNames []string
	var callNodes []treesitter.Node
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			captureName := p.query.CaptureNames()[capture.Index]
			node := capture.Node
			if captureName == "using.name" {
				path := normalizeCSharpNamespace(langutils.GetNodeText(&node, src))
				if path != "" {
					importNames = append(importNames, path)
				}
			} else if captureName == "namespace.name" {
				ns := normalizeCSharpNamespace(langutils.GetNodeText(&node, src))
				if ns != "" {
					namespaces = append(namespaces, symodels.ClassInfo{Name: ns})
					namespaceNames = append(namespaceNames, ns)
				}
			} else if captureName == "class.name" || captureName == "interface.name" || captureName == "struct.name" || captureName == "enum.name" {
				name := langutils.GetNodeText(&node, src)
				start := int(node.StartPosition().Row) + 1
				end := int(node.EndPosition().Row) + 1
				ns := normalizeCSharpNamespace(findCSharpNamespace(&node, src))
				if name != "" {
					if existing, ok := classIndex[name]; !ok || existing.Start == 0 {
						fullName := name
						if ns != "" {
							fullName = ns + "." + name
						}
						classIndex[name] = symodels.ClassInfo{
							Name:     name,
							FullName: fullName,
							Pkg:      ns,
							Start:    start,
							End:      end,
						}
					}
				}
			} else if captureName == "method.name" || captureName == "constructor.name" {
				name := langutils.GetNodeText(&node, src)
				start := int(node.StartPosition().Row) + 1
				end := int(node.EndPosition().Row) + 1
				methodType := string(symodels.MethodTypeGeneral)
				if captureName == "constructor.name" {
					methodType = string(symodels.MethodTypeConstruct)
				}
				ns := normalizeCSharpNamespace(findCSharpNamespace(&node, src))
				if name != "" {
					if existing, ok := methodIndex[name]; !ok || existing.Start == 0 {
						methodIndex[name] = symodels.MethodInfo{
							Name:       name,
							Start:      start,
							End:        end,
							MethodType: methodType,
							Namespace:  ns,
						}
					}
				}
			} else if captureName == "call.name" {
				callNodes = append(callNodes, node)
			}
		}
	}
	importNames = enrichCSharpImports(src, importNames)
	for i := range callNodes {
		node := callNodes[i]
		start := int(node.StartPosition().Row) + 1
		end := int(node.EndPosition().Row) + 1

		var creationNode *treesitter.Node
		var memberNode *treesitter.Node
		for cur := node.Parent(); cur != nil; cur = cur.Parent() {
			if creationNode == nil && cur.Kind() == "object_creation_expression" {
				creationNode = cur
			}
			if memberNode == nil && cur.Kind() == "member_access_expression" {
				memberNode = cur
			}
			if creationNode != nil && memberNode != nil {
				break
			}
		}

		if creationNode != nil {
			rawType := langutils.GetNodeText(&node, src)
			tname := normalizeCSharpTypeName(rawType)
			cn := resolveCSharpTypeName(rawType, tname, importNames, namespaceNames)
			if cn != "" {
				if existing, ok := classIndex[cn]; !ok || existing.Start == 0 {
					classIndex[cn] = symodels.ClassInfo{
						Name:     cn,
						FullName: cn,
						Pkg:      namespaceFromFullName(cn),
						Start:    start,
						End:      end,
					}
				}
			}
			continue
		}

		if memberNode != nil {
			recvNode := langutils.GetChildByFieldName(memberNode, "expression")
			rawRecv := langutils.GetNodeText(recvNode, src)
			recvText := normalizeCSharpTypeName(rawRecv)
			if recvText == "" || !isCSharpTypeLike(recvText) {
				continue
			}
			cn := resolveCSharpTypeName(rawRecv, recvText, importNames, namespaceNames)
			funcName := langutils.GetNodeText(&node, src)
			if cn == "" {
				continue
			}
			if existing, ok := classIndex[cn]; !ok || existing.Start == 0 {
				classIndex[cn] = symodels.ClassInfo{
					Name:     cn,
					FullName: cn,
					Pkg:      namespaceFromFullName(cn),
					Start:    start,
					End:      end,
				}
			}
			if funcName != "" {
				full := langutils.NormalizeFullName(cn, funcName)
				key := full
				if key == "" {
					key = funcName
				}
				if existing, ok := methodIndex[key]; !ok || existing.Start == 0 {
					methodIndex[key] = symodels.MethodInfo{
						Name:       funcName,
						Class:      cn,
						FullName:   full,
						Start:      start,
						End:        end,
						MethodType: string(symodels.MethodTypeGeneral),
						Namespace:  namespaceFromFullName(cn),
					}
				}
			}
		}
	}
	var classes []symodels.ClassInfo
	for _, c := range classIndex {
		classes = append(classes, c)
	}
	var functions []symodels.MethodInfo
	for _, f := range methodIndex {
		functions = append(functions, f)
	}
	var deps []symodels.DependentInfo
	for _, ns := range namespaces {
		if ns.Name == "" {
			continue
		}
		id := ns.Name
		deps = append(deps, symodels.DependentInfo{
			Type:       "namespace",
			Identifier: id,
			StartLine:  ns.Start,
			EndLine:    ns.End,
		})
	}
	for _, imp := range importNames {
		if imp == "" {
			continue
		}
		deps = append(deps, symodels.DependentInfo{
			Type:       "import",
			Identifier: imp,
		})
	}
	for _, c := range classes {
		if c.Name == "" {
			continue
		}
		name := c.FullName
		if name == "" {
			name = c.Name
		}
		deps = append(deps, symodels.DependentInfo{
			Type:       "class",
			Identifier: name,
			StartLine:  c.Start,
			EndLine:    c.End,
		})
	}
	for _, f := range functions {
		if f.Name == "" {
			continue
		}
		name := f.FullName
		if name == "" && f.Class != "" {
			name = f.Class + "." + f.Name
		}
		if name == "" {
			name = f.Name
		}
		deps = append(deps, symodels.DependentInfo{
			Type:       "function",
			Identifier: name,
			StartLine:  f.Start,
			EndLine:    f.End,
		})
	}
	return deps
}
