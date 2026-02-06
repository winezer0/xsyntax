package parse_js

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *JavaScriptLanguageParser) analyzeVariableInfos(root *treesitter.Node, src []byte) []symodels.VariableInfo {
	var res []symodels.VariableInfo
	cur := treesitter.NewQueryCursor()
	defer cur.Close()

	// Improved query for variables including destructuring and class fields (public/private)
	q, err := treesitter.NewQuery(p.language, `
        (variable_declaration (variable_declarator name: (identifier) @name) @decl)
        (lexical_declaration (variable_declarator name: (identifier) @name) @decl)
        (field_definition property: (property_identifier) @name) @decl
        (public_field_definition property: (property_identifier) @name) @decl
    `)
	if err != nil {
		return nil
	}
	defer q.Close()
	m := cur.Matches(q, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		var nameNode *treesitter.Node
		var declNode *treesitter.Node
		for _, c := range match.Captures {
			cname := q.CaptureNames()[c.Index]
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
			info := symodels.VariableInfo{
				NameType: declNode.Kind(),
				Start:    int(s.Row) + 1,
				End:      int(e.Row) + 1,
			}
			if nameNode != nil {
				info.Name = langutils.GetNodeText(nameNode, src)
			}
			if declNode.Kind() == "field_definition" || declNode.Kind() == "public_field_definition" {
				info.Category = string(symodels.VarCategoryField)
			} else {
				info.Category = string(symodels.VarCategoryLocal)
			}
			res = append(res, info)
		}
	}
	return res
}
