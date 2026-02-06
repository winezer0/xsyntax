package parse_ts

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *TypeScriptLanguageParser) analyzeVariableInfos(root *treesitter.Node, src []byte) []symodels.VariableInfo {
	if p.varQ == nil {
		return nil
	}
	var res []symodels.VariableInfo
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.varQ, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		var nameNode *treesitter.Node
		var declNode *treesitter.Node
		for _, c := range match.Captures {
			cname := p.varQ.CaptureNames()[c.Index]
			if cname == "name" {
				n := c.Node
				nameNode = &n
			}
			if cname == "decl" {
				n := c.Node
				declNode = &n
			}
		}
		if declNode != nil {
			s := declNode.StartPosition()
			e := declNode.EndPosition()
			info := symodels.VariableInfo{}
			if nameNode != nil {
				info.Name = langutils.GetNodeText(nameNode, src)
			}
			info.NameType = declNode.Kind()
			info.Start = int(s.Row) + 1
			info.End = int(e.Row) + 1
			res = append(res, info)
		}
	}
	return res
}
