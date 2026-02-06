package parse_js

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

// analyzeMethodsAndCalls collects all methods and calls in one pass (or using the same query)
func (p *JavaScriptLanguageParser) analyzeMethodsAndCalls(root *treesitter.Node, src []byte, path string) ([]symodels.MethodInfo, []callInfo) {
	var methods []symodels.MethodInfo
	var calls []callInfo

	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)

	for match := m.Next(); match != nil; match = m.Next() {
		var methodDef *treesitter.Node
		var callNode *treesitter.Node
		var methodName string
		var paramsNode *treesitter.Node
		var callName string

		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "function.def" || name == "method.def" {
				methodDef = &c.Node
			} else if name == "function.name" || name == "method.name" || name == "class.name" {
				methodName = langutils.GetNodeText(&c.Node, src)
			} else if name == "function.params" {
				paramsNode = &c.Node
			} else if name == "call.expression" {
				callNode = &c.Node
			} else if name == "call.name" {
				callName = langutils.GetNodeText(&c.Node, src)
			}
		}

		if methodDef != nil {
			methodInfo := symodels.MethodInfo{}
			start := int(methodDef.StartPosition().Row) + 1
			end := int(methodDef.EndPosition().Row) + 1

			if methodName == "" {
				// Try to find name in parent for arrow functions assigned to variables?
				// Or just name it anonymous
				if methodDef.Kind() == "arrow_function" {
					methodName = "anonymous_arrow"
				} else {
					methodName = "anonymous"
				}
			}

			methodInfo.Name = methodName
			methodInfo.Start = start
			methodInfo.End = end
			if methodDef.Kind() == "method_definition" {
				methodInfo.MethodType = string(symodels.MethodTypeClass)
			} else {
				methodInfo.MethodType = string(symodels.MethodTypeGeneral)
			}

			// Extract parameters
			if paramsNode != nil {
				methodInfo.Params = extractParams(paramsNode, src)
			}

			// Generate ID
			methodInfo.UniqId = langutils.GenMethodID(path, methodName, start)
			methodInfo.CalledMethods = []symodels.CalleeInfo{}

			// Check modifiers
			modifiers := extractModifiers(methodDef, src)
			if len(modifiers) > 0 {
				var modifierStrings []string
				for _, m := range modifiers {
					methodInfo.Modifiers = append(methodInfo.Modifiers, m)
					modifierStrings = append(modifierStrings, string(m))
				}
				langutils.UpdateMethodModifiers(modifierStrings, &methodInfo)
			}

			methods = append(methods, methodInfo)
		}

		if callNode != nil {
			recv, fname, kind := langutils.NormalizeCallName(callName, symodels.JavaScript)
			c := symodels.CalleeInfo{
				Name:      callName,
				FuncName:  fname,
				Receiver:  recv,
				CallKind:  kind,
				StartLine: int(callNode.StartPosition().Row) + 1,
				EndLine:   int(callNode.EndPosition().Row) + 1,
			}
			calls = append(calls, callInfo{
				Data:  c,
				Start: int(callNode.StartPosition().Row) + 1,
				End:   int(callNode.EndPosition().Row) + 1,
			})
		}
	}
	return methods, calls
}
