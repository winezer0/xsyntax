package parse_csharp

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *CSharpLanguageParser) identifyGlobalCalls(root *treesitter.Node, methods []symodels.MethodInfo, calls []tempCallInfo) *symodels.MethodInfo {
	var globalCalls []symodels.CalleeInfo

	for i := range calls {
		isContained := false
		for _, method := range methods {
			if calls[i].Start >= method.Start && calls[i].End <= method.End {
				isContained = true
				break
			}
		}
		if !isContained {
			info := calls[i].Info
			info.IsGlobal = true
			globalCalls = append(globalCalls, info)
		}
	}

	if len(globalCalls) > 0 {
		m := symodels.MethodInfo{
			Name:          symodels.GlobalCodeName,
			MethodType:    string(symodels.MethodTypeGlobal),
			Start:         1,
			End:           int(root.EndPosition().Row) + 1,
			CalledMethods: globalCalls,
			Modifiers:     []symodels.Modifier{symodels.ModifierPublic},
			FullName:      symodels.GlobalCodeName,
		}
		return &m
	}
	return nil
}
