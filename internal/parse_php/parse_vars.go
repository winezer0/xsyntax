package parse_php

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

// analyzeVariableInfos 分析变量信息
func (p *PHPLanguageParser) analyzeVariableInfos(rootNode *treesitter.Node, sourceCode []byte) []symodels.VariableInfo {
	var variableInfos []symodels.VariableInfo

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			name := p.query.CaptureNames()[capture.Index]
			if name == "variable" || name == "constant" {
				node := &capture.Node
				variableInfo := p.parseVariableInfo(node, sourceCode)
				if variableInfo != nil {
					variableInfos = append(variableInfos, *variableInfo)
				}
			}
		}
	}

	return variableInfos
}

// parseVariableInfo 解析变量信息
func (p *PHPLanguageParser) parseVariableInfo(node *treesitter.Node, sourceCode []byte) *symodels.VariableInfo {
	variableInfo := symodels.VariableInfo{}

	variableInfo.Name = langutils.GetNodeText(node, sourceCode)

	startPos := node.StartPosition()
	endPos := node.EndPosition()
	variableInfo.Start = int(startPos.Row) + 1
	variableInfo.End = int(endPos.Row) + 1

	variableInfo.NameType = langutils.GetNodeType(node)

	return &variableInfo
}
