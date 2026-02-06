package parse_py

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *PythonLanguageParser) analyzeVariableInfos(root *treesitter.Node, src []byte) []symodels.VariableInfo {
	var res []symodels.VariableInfo
	cur := treesitter.NewQueryCursor()
	defer cur.Close()

	// 1. Assignments
	if p.assignQ != nil {
		m := cur.Matches(p.assignQ, root, src)
		for match := m.Next(); match != nil; match = m.Next() {
			var declNode *treesitter.Node
			for _, c := range match.Captures {
				cname := p.assignQ.CaptureNames()[c.Index]
				// fmt.Printf("DEBUG Assign: Capture %s: %s\n", cname, langutils.GetNodeText(&c.Node, src))
				if cname == "assignment" {
					n := c.Node
					declNode = &n
				}
			}
			if declNode != nil {
				// We have the assignment node. Need to extract left side.
				// For annotated_assignment: (annotated_assignment left: (identifier) type: (type) right: (expression))
				// For assignment: (assignment left: (pattern_list ...) right: (expression_list ...)) or (assignment left: (identifier) ...)

				// Try "left" field first
				// Note: if annotated_assignment failed to compile, we might only match (assignment).
				// If tree-sitter-python parses "x: int = 1" as something else (e.g. expression_statement -> assignment is NOT matching),
				// then we miss it.
				// However, if "x = 1" is matched, we get it.

				leftNode := declNode.ChildByFieldName("left")
				if leftNode == nil {
					// Sometimes structure is different?
					// Try first child if it's not "left"
					if declNode.ChildCount() > 0 {
						leftNode = declNode.Child(0)
					}
				}

				if leftNode != nil {
					nameText := langutils.GetNodeText(leftNode, src)

					s := declNode.StartPosition()
					e := declNode.EndPosition()
					info := symodels.VariableInfo{
						Name:     nameText,
						NameType: "assignment",
						Start:    int(s.Row) + 1,
						End:      int(e.Row) + 1,
					}
					res = append(res, info)
				}
			}
		}
	}

	// 2. Params
	if p.paramsQ != nil {
		m := cur.Matches(p.paramsQ, root, src)
		for match := m.Next(); match != nil; match = m.Next() {
			var plist *treesitter.Node
			for _, c := range match.Captures {
				cname := p.paramsQ.CaptureNames()[c.Index]
				if cname == "plist" {
					n := c.Node
					plist = &n
				}
			}
			if plist != nil {
				// Iterate children of parameters node
				for i := 0; i < int(plist.ChildCount()); i++ {
					child := plist.Child(uint(i))
					var pName string
					// Same logic as in AnalyzeMethodInfos
					if child.Kind() == "identifier" {
						pName = langutils.GetNodeText(child, src)
					} else {
						nameChild := child.ChildByFieldName("name")
						if nameChild != nil {
							pName = langutils.GetNodeText(nameChild, src)
						}
					}

					if pName != "" {
						s := child.StartPosition()
						e := child.EndPosition()
						info := symodels.VariableInfo{
							Name:     pName,
							NameType: string(symodels.VarCategoryParam),
							Start:    int(s.Row) + 1,
							End:      int(e.Row) + 1,
						}
						res = append(res, info)
					}
				}
			}
		}
	}
	return res
}
