package parse_csharp

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	treesitter "github.com/tree-sitter/go-tree-sitter"
)

// AnalyzeDependentInfos 分析依赖信息
func (p *CSharpLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	var imports []string
	var namespaces []string

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			captureName := p.query.CaptureNames()[capture.Index]
			node := capture.Node

			if captureName == "using.name" {
				imports = append(imports, langutils.GetNodeText(&node, src))
			} else if captureName == "namespace.name" {
				namespaces = append(namespaces, langutils.GetNodeText(&node, src))
			}
		}
	}

	deps[string(symodels.DepsImports)] = imports
	deps[string(symodels.DepsNamespaces)] = namespaces
	return deps
}
