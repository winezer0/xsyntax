package parse_js

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func extractParams(paramsNode *treesitter.Node, src []byte) []symodels.ParamInfo {
	var params []symodels.ParamInfo
	var nodes []*treesitter.Node
	if paramsNode.Kind() == "formal_parameters" {
		count := int(paramsNode.ChildCount())
		for i := 0; i < count; i++ {
			nodes = append(nodes, paramsNode.Child(uint(i)))
		}
	} else {
		nodes = append(nodes, paramsNode)
	}

	paramIndex := 0
	for _, child := range nodes {
		text := langutils.GetNodeText(child, src)
		if text == "(" || text == ")" || text == "," {
			continue
		}
		var pName string
		var pDefault string
		var isOptional bool
		var isRest bool
		var isDestructured bool

		switch child.Kind() {
		case "identifier":
			pName = text
		case "assignment_pattern":
			left := child.ChildByFieldName("left")
			right := child.ChildByFieldName("right")
			if left != nil {
				pName = langutils.GetNodeText(left, src)
			}
			if right != nil {
				pDefault = langutils.GetNodeText(right, src)
			}
			isOptional = true
		case "rest_pattern":
			arg := child.ChildByFieldName("argument")
			if arg != nil {
				pName = langutils.GetNodeText(arg, src)
			} else if child.ChildCount() > 0 {
				pName = langutils.GetNodeText(child.Child(0), src)
			}
			isRest = true
		case "object_pattern", "array_pattern":
			pName = text
			isDestructured = true
		default:
			pName = text
		}

		if pName == "" {
			continue
		}
		paramInfo := symodels.ParamInfo{
			Name:           pName,
			Index:          paramIndex,
			Default:        pDefault,
			IsOptional:     isOptional,
			IsRest:         isRest,
			IsDestructured: isDestructured,
		}
		params = append(params, paramInfo)
		paramIndex++
	}
	return params
}
