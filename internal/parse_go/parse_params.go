package parse_go

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"strings"
)

// parseGoParams 解析Go参数列表
func parseGoParams(node *treesitter.Node, src []byte) []symodels.ParamInfo {
	var ps []symodels.ParamInfo
	for i := 0; i < int(node.ChildCount()); i++ {
		ch := node.Child(uint(i))
		if ch.Kind() == "parameter_declaration" {
			nm := langutils.GetChildByFieldName(ch, "name")
			tp := langutils.GetChildByFieldName(ch, "type")
			var names []string
			addName := func(name string) {
				for _, existing := range names {
					if existing == name {
						return
					}
				}
				names = append(names, name)
			}
			if nm != nil {
				if nm.Kind() == "identifier_list" {
					for j := 0; j < int(nm.ChildCount()); j++ {
						c := nm.Child(uint(j))
						if c.Kind() == "identifier" || c.Kind() == "blank_identifier" {
							text := strings.TrimSpace(langutils.GetNodeText(c, src))
							if text != "" {
								addName(text)
							}
						}
					}
				} else {
					text := strings.TrimSpace(langutils.GetNodeText(nm, src))
					if text != "" {
						addName(text)
					}
				}
			}
			paramType := ""
			typeStart := uint(0)
			typeEnd := uint(0)
			if tp != nil {
				paramType = strings.TrimSpace(langutils.GetNodeText(tp, src))
				typeStart = tp.StartByte()
				typeEnd = tp.EndByte()
			}
			for j := 0; j < int(ch.ChildCount()); j++ {
				child := ch.Child(uint(j))
				if child.Kind() != "identifier" && child.Kind() != "blank_identifier" {
					continue
				}
				if tp != nil && child.StartByte() == typeStart && child.EndByte() == typeEnd {
					continue
				}
				text := strings.TrimSpace(langutils.GetNodeText(child, src))
				if text != "" {
					addName(text)
				}
			}
			if len(names) == 0 {
				if paramType != "" {
					ps = append(ps, symodels.ParamInfo{
						Name:  "",
						Type:  paramType,
						Index: len(ps),
					})
				}
				continue
			}
			for _, name := range names {
				if name == "" && paramType == "" {
					continue
				}
				ps = append(ps, symodels.ParamInfo{
					Name:  name,
					Type:  paramType,
					Index: len(ps),
				})
			}
		}
	}
	return ps
}
