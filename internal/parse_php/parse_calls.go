package parse_php

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

// analyzeGlobalCodeCalls analyzes calls in the global scope
// Replaced with direct AST traversal to avoid re-parsing issues and improve accuracy/performance
func (p *PHPLanguageParser) analyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) *symodels.MethodInfo {
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	var calls []symodels.CalleeInfo

	// Helper to check if a node is in global scope
	isGlobalScope := func(node *treesitter.Node) bool {
		curr := node.Parent()
		for curr != nil {
			kind := curr.Kind()
			// If we hit any of these, we are inside a definition, so not global
			if kind == "class_declaration" ||
				kind == "interface_declaration" ||
				kind == "trait_declaration" ||
				kind == "function_definition" ||
				kind == "anonymous_function_creation_expression" ||
				kind == "arrow_function" ||
				kind == "method_declaration" {
				return false
			}
			curr = curr.Parent()
		}
		return true
	}

	for match := matches.Next(); match != nil; match = matches.Next() {
		var callNode *treesitter.Node
		var callName string
		isCall := false

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			cnode := &capture.Node

			if cname == "call.name" || cname == "call.expr" {
				isCall = true
				callNode = cnode
				callName = langutils.GetNodeText(cnode, sourceCode)
			}
		}

		if isCall && callNode != nil {
			if isGlobalScope(callNode) {
				callInfo := symodels.CalleeInfo{
					Name:      callName,
					StartLine: int(callNode.StartPosition().Row) + 1,
					EndLine:   int(callNode.EndPosition().Row) + 1,
				}
				calls = append(calls, callInfo)
			}
		}
	}

	if len(calls) == 0 {
		return nil
	}

	// Create a method info for the global code
	methodInfo := symodels.MethodInfo{
		Name:          symodels.GlobalCodeName,
		MethodType:    string(symodels.MethodTypeGlobal),
		CalledMethods: calls,
		Start:         1,
		End:           int(rootNode.EndPosition().Row) + 1,
		Modifiers:     []symodels.Modifier{symodels.ModifierPublic},
		Params:        []symodels.ParamInfo{},
		UniqId:        fmt.Sprintf("global_code_%d", len(calls)),
		FullName:      symodels.GlobalCodeName,
	}

	return &methodInfo
}
