package parse_go

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

type tempCallInfo struct {
	Data  symodels.CalleeInfo
	Start int
	End   int
}

func (p *GoLanguageParser) analyzeAll(root *treesitter.Node, src []byte, path string) ([]symodels.MethodInfo, []symodels.ClassInfo, []tempCallInfo, []symodels.VariableInfo) {
	var methods []symodels.MethodInfo
	var classes []symodels.ClassInfo
	var calls []tempCallInfo
	var vars []symodels.VariableInfo
	seenMethods := make(map[string]bool)

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		captures := make(map[string]*treesitter.Node)
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			n := c.Node
			captures[name] = &n
		}

		// Method / Function
		if node, ok := captures["function.def"]; ok {
			methodName := ""
			if n, ok := captures["function.name"]; ok {
				methodName = langutils.GetNodeText(n, src)
			}
			start := int(node.StartPosition().Row) + 1
			end := int(node.EndPosition().Row) + 1
			key := fmt.Sprintf("func:%s:%d:%d", methodName, start, end)
			if !seenMethods[key] {
				seenMethods[key] = true
				methods = append(methods, p.extractMethod(node, src, captures, false, path))
			}
		} else if node, ok := captures["method.def"]; ok {
			methodName := ""
			if n, ok := captures["method.name"]; ok {
				methodName = langutils.GetNodeText(n, src)
			}
			start := int(node.StartPosition().Row) + 1
			end := int(node.EndPosition().Row) + 1
			key := fmt.Sprintf("method:%s:%d:%d", methodName, start, end)
			if !seenMethods[key] {
				seenMethods[key] = true
				methods = append(methods, p.extractMethod(node, src, captures, true, path))
			}
		}

		// Struct (Type definition)
		if node, ok := captures["struct.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures, path))
		}

		// Calls
		if node, ok := captures["call.name"]; ok {
			// node is the identifier (function name)
			// we need call expression range
			callExpr := node.Parent()
			if callExpr == nil {
				callExpr = node
			}

			nm := langutils.GetNodeText(node, src)
			recv, fname, kind := langutils.NormalizeCallName(nm, symodels.Go)

			c := symodels.CalleeInfo{
				Name:      nm,
				FuncName:  fname,
				Receiver:  recv,
				CallKind:  kind,
				StartLine: int(callExpr.StartPosition().Row) + 1,
				EndLine:   int(callExpr.EndPosition().Row) + 1,
			}
			calls = append(calls, tempCallInfo{
				Data:  c,
				Start: int(callExpr.StartPosition().Row) + 1,
				End:   int(callExpr.EndPosition().Row) + 1,
			})
		}

		// Vars
		if node, ok := captures["var.def"]; ok {
			vars = append(vars, p.extractVar(node, src, captures, "var"))
		} else if node, ok := captures["const.def"]; ok {
			vars = append(vars, p.extractVar(node, src, captures, "const"))
		}
	}

	return methods, classes, calls, vars
}
