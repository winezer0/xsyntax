package parse_ts

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *TypeScriptLanguageParser) analyzeClassInfos(root *treesitter.Node, src []byte, path string) []symodels.ClassInfo {
	var res []symodels.ClassInfo
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := symodels.ClassInfo{}
		var def *treesitter.Node
		isInterface := false
		isEnum := false
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "class.def" {
				def = &c.Node
			} else if name == "interface.def" {
				def = &c.Node
				isInterface = true
			} else if name == "enum.def" {
				def = &c.Node
				isEnum = true
			} else if name == "class.name" {
				info.Name = langutils.GetNodeText(&c.Node, src)
			}
		}
		if def != nil {
			if isInterface {
				info.IsInterface = true
			}
			if isEnum {
				info.IsEnum = true
			}
			info.Start = int(def.StartPosition().Row) + 1
			info.End = int(def.EndPosition().Row) + 1
			info.FullName = info.Name
			info.UniqID = langutils.GenClassID(path, info.Name, info.Start)
			res = append(res, info)
		}
	}
	return res
}
