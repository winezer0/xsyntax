package parse_java

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"strings"
)

func (p *JavaLanguageParser) analyzeAll(root *treesitter.Node, src []byte, deps []symodels.DependentInfo, path string) ([]symodels.MethodInfo, []symodels.ClassInfo, []tempCallInfo, []symodels.VariableInfo) {
	var methods []symodels.MethodInfo
	var classes []symodels.ClassInfo
	var calls []tempCallInfo
	var vars []symodels.VariableInfo

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, root, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		// Prepare capture map for this match
		captures := make(map[string]*treesitter.Node)
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			n := c.Node
			captures[name] = &n
		}

		// Check for Method
		if node, ok := captures["method.def"]; ok {
			methods = append(methods, p.extractMethod(node, src, captures, false, path))
		} else if node, ok := captures["constructor.def"]; ok {
			methods = append(methods, p.extractMethod(node, src, captures, true, path))
		}

		// Check for Class/Interface/Enum
		if node, ok := captures["class.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures, "class", deps, path))
		} else if node, ok := captures["interface.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures, "interface", deps, path))
		} else if node, ok := captures["enum.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures, "enum", deps, path))
		}

		// Check for Calls
		if node, ok := captures["call.name"]; ok {
			callExpr := node.Parent()
			if callExpr == nil {
				callExpr = node
			}
			methodCallNode := findAncestor(callExpr, "method_invocation")
			creationNode := findAncestor(callExpr, "object_creation_expression")
			activeNode := callExpr
			if methodCallNode != nil {
				activeNode = methodCallNode
			}
			isConstructorCall := creationNode != nil
			if isConstructorCall {
				activeNode = creationNode
			}

			nm := langutils.GetNodeText(node, src)
			fullName := nm
			if methodCallNode != nil {
				if recvNode := langutils.GetChildByFieldName(methodCallNode, "object"); recvNode != nil {
					recvText := langutils.GetNodeText(recvNode, src)
					if recvText != "" {
						fullName = recvText + "." + nm
					}
				}
			}
			recv, fname, kind := langutils.NormalizeCallName(fullName, symodels.Java)
			if isConstructorCall {
				normalizedName := normalizeTypeName(nm)
				recv = ""
				fname = normalizedName
				kind = string(symodels.CallKindConstructor)
				fullName = normalizedName
			}

			c := symodels.CalleeInfo{
				Name:      fullName,
				FuncName:  fname,
				Receiver:  recv,
				CallKind:  kind,
				StartLine: int(activeNode.StartPosition().Row) + 1,
				EndLine:   int(activeNode.EndPosition().Row) + 1,
			}
			calls = append(calls, tempCallInfo{
				Data:  c,
				Start: int(activeNode.StartPosition().Row) + 1,
				End:   int(activeNode.EndPosition().Row) + 1,
			})
		} else if node, ok := captures["call.explicit"]; ok {
			// Explicit constructor invocation (this/super)
			name := "this" // Default
			for i := 0; i < int(node.ChildCount()); i++ {
				child := node.Child(uint(i))
				txt := langutils.GetNodeText(child, src)
				if txt == "this" || txt == "super" {
					name = txt
					break
				}
			}

			c := symodels.CalleeInfo{
				Name:      name,
				FuncName:  name,
				Receiver:  "",
				CallKind:  string(symodels.CallKindConstructor),
				StartLine: int(node.StartPosition().Row) + 1,
				EndLine:   int(node.EndPosition().Row) + 1,
			}
			calls = append(calls, tempCallInfo{
				Data:  c,
				Start: int(node.StartPosition().Row) + 1,
				End:   int(node.EndPosition().Row) + 1,
			})
		} else if node, ok := captures["call.expression"]; ok {
			// Object creation expression captured; derive type name from 'type' field
			typeNode := langutils.GetChildByFieldName(node, "type")
			nm := ""
			if typeNode != nil {
				nm = langutils.GetNodeText(typeNode, src)
			}
			if nm == "" {
				nm = langutils.GetNodeText(node, src)
			}
			normalizedName := normalizeTypeName(nm)
			recv, fname, _ := langutils.NormalizeCallName(normalizedName, symodels.Java)
			c := symodels.CalleeInfo{
				Name:      normalizedName,
				FuncName:  fname,
				Receiver:  recv,
				CallKind:  string(symodels.CallKindConstructor),
				StartLine: int(node.StartPosition().Row) + 1,
				EndLine:   int(node.EndPosition().Row) + 1,
			}
			calls = append(calls, tempCallInfo{
				Data:  c,
				Start: int(node.StartPosition().Row) + 1,
				End:   int(node.EndPosition().Row) + 1,
			})
		}

		// Check for Variables
		if node, ok := captures["field.def"]; ok {
			vars = append(vars, p.extractVar(node, src, captures, string(symodels.VarCategoryField)))
		} else if node, ok := captures["local.def"]; ok {
			vars = append(vars, p.extractVar(node, src, captures, string(symodels.VarCategoryLocal)))
		}
	}

	return methods, classes, calls, vars
}

func findAncestor(node *treesitter.Node, kind string) *treesitter.Node {
	for curr := node; curr != nil; curr = curr.Parent() {
		if curr.Kind() == kind {
			return curr
		}
	}
	return nil
}

func normalizeTypeName(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return trimmed
	}
	if idx := strings.Index(trimmed, "<"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	return strings.TrimSpace(trimmed)
}
