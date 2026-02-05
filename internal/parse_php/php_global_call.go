package parse_php

import (
	"fmt"
	"strings"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

// AnalyzeGlobalCodeCalls analyzes calls in the global scope
func (p *PHPLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	if !p.HasGlobalCode(rootNode) {
		return nil
	}

	globalCode := p.GetGlobalCodeParts(rootNode, sourceCode)
	if len(globalCode) == 0 {
		return nil
	}

	// Wrap in PHP tag to ensure correct parsing
	wrappedCode := append([]byte("<?php\n"), globalCode...)

	// Create a temporary parser for the global code
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	tree := parser.Parse(wrappedCode, nil)
	if tree == nil {
		return nil
	}
	defer tree.Close()

	newRoot := tree.RootNode()

	// Find calls using the existing query
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, newRoot, wrappedCode)

	var calls []map[string]interface{}

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			cnode := &capture.Node

			if cname == "call.name" || cname == "call.expr" {
				callName := p.getNodeText(cnode, wrappedCode)
				callInfo := map[string]interface{}{
					string(symodels.CallName):  callName,
					string(symodels.CallStart): int(cnode.StartPosition().Row) + 1,
					string(symodels.CallEnd):   int(cnode.EndPosition().Row) + 1,
				}
				calls = append(calls, callInfo)
			}
		}
	}

	if len(calls) == 0 {
		return nil
	}

	// Create a "fake" method info for the global code
	methodInfo := make(map[string]interface{})
	methodInfo[string(symodels.MethodName)] = symodels.GlobalCodeName
	methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeGlobal)
	methodInfo[string(symodels.MethodCalled)] = calls
	methodInfo[string(symodels.MethodStart)] = 1
	methodInfo[string(symodels.MethodEnd)] = len(strings.Split(string(globalCode), "\n"))

	// Default values
	methodInfo[string(symodels.MethodVisibility)] = string(symodels.ModifierPublic)
	methodInfo[string(symodels.MethodModifiers)] = []string{}
	methodInfo[string(symodels.MethodParams)] = []map[string]interface{}{}
	methodInfo[string(symodels.MethodUniqID)] = fmt.Sprintf("global_code_%d", len(calls))

	return methodInfo
}
