package parse_js

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *JavaScriptLanguageParser) analyzeClassInfos(root *treesitter.Node, src []byte, path string) []symodels.ClassInfo {
	var res []symodels.ClassInfo
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := symodels.ClassInfo{}
		var def *treesitter.Node
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "class.def" {
				def = &c.Node
				info.Start = int(c.Node.StartPosition().Row) + 1
				info.End = int(c.Node.EndPosition().Row) + 1
			} else if name == "class.name" {
				info.Name = langutils.GetNodeText(&c.Node, src)
			}
		}
		if def != nil {
			info.FullName = info.Name
			info.UniqID = langutils.GenClassID(path, info.Name, info.Start)
			res = append(res, info)
		}
	}
	return res
}
