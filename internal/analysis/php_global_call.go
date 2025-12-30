package analysis

import (
	"fmt"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/models"
)

// AnalyzeGlobalCodeCalls analyzes calls in the global scope
func (p *PHPLanguageParser) AnalyzeGlobalCodeCalls(rootNode *tree_sitter.Node, sourceCode []byte) map[string]interface{} {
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
	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	tree := parser.Parse(wrappedCode, nil)
	if tree == nil {
		return nil
	}
	defer tree.Close()

	newRoot := tree.RootNode()

	// Find calls using the existing query
	cursor := tree_sitter.NewQueryCursor()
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
					"name":       callName,
					"start_line": int(cnode.StartPosition().Row) + 1,
					"end_line":   int(cnode.EndPosition().Row) + 1,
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
	methodInfo[string(models.MethodName)] = "GLOBAL_CODE"
	methodInfo[string(models.MethodType)] = "global_code"
	methodInfo[string(models.MethodCalled)] = calls
	methodInfo[string(models.MethodStart)] = 1
	methodInfo[string(models.MethodEnd)] = len(strings.Split(string(globalCode), "\n"))

	// Default values
	methodInfo[string(models.MethodVisibility)] = "public"
	methodInfo[string(models.MethodModifiers)] = []string{}
	methodInfo[string(models.MethodParams)] = []map[string]interface{}{}
	methodInfo[string(models.MethodUniqID)] = fmt.Sprintf("global_code_%d", len(calls))

	return methodInfo
}
