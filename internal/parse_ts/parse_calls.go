package parse_ts

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *TypeScriptLanguageParser) analyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) *symodels.MethodInfo {
	var calls []symodels.CalleeInfo
	query := p.globalQ
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		var callNode *treesitter.Node
		var nameNode *treesitter.Node

		for _, capture := range match.Captures {
			cname := query.CaptureNames()[capture.Index]
			if cname == "call" {
				n := capture.Node
				callNode = &n
			} else if cname == "name" {
				n := capture.Node
				nameNode = &n
			}
		}

		if callNode != nil && nameNode != nil {
			if !p.isInsideFunctionOrClass(callNode) {
				nm := langutils.GetNodeText(nameNode, sourceCode)
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.TypeScript)
				calls = append(calls, symodels.CalleeInfo{
					Name:      nm,
					FuncName:  fname,
					Receiver:  recv,
					CallKind:  kind,
					StartLine: int(callNode.StartPosition().Row) + 1,
					EndLine:   int(callNode.EndPosition().Row) + 1,
				})
			}
		}
	}

	if len(calls) == 0 {
		return nil
	}

	methodInfo := symodels.MethodInfo{
		Name:          symodels.GlobalCodeName,
		MethodType:    string(symodels.MethodTypeGlobal),
		CalledMethods: calls,
		Start:         1,
		End:           int(rootNode.EndPosition().Row) + 1,
		UniqId:        fmt.Sprintf("global_code_%d", len(calls)),
		Modifiers:     []symodels.Modifier{symodels.ModifierPublic},
		FullName:      symodels.GlobalCodeName,
	}

	return &methodInfo
}

func (p *TypeScriptLanguageParser) isInsideFunctionOrClass(node *treesitter.Node) bool {
	curr := node.Parent()
	for curr != nil {
		t := curr.Kind()
		if t == "function_declaration" ||
			t == "method_definition" ||
			t == "class_declaration" ||
			t == "arrow_function" ||
			t == "function_expression" ||
			t == "interface_declaration" {
			return true
		}
		curr = curr.Parent()
	}
	return false
}
