package parse_java

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *JavaLanguageParser) identifyGlobalCalls(root *treesitter.Node, methods []symodels.MethodInfo, calls []tempCallInfo) *symodels.MethodInfo {
	var globalCallList []symodels.CalleeInfo

	for _, call := range calls {
		assigned := false
		for _, method := range methods {
			mStart := method.Start
			mEnd := method.End
			if mStart <= call.Start && mEnd >= call.End {
				assigned = true
				break
			}
		}
		if !assigned {
			globalCallList = append(globalCallList, call.Data)
		}
	}

	if len(globalCallList) == 0 {
		return nil
	}

	methodInfo := symodels.MethodInfo{
		Name:          symodels.GlobalCodeName,
		MethodType:    string(symodels.MethodTypeGlobal),
		CalledMethods: globalCallList,
		Start:         1,
		End:           int(root.EndPosition().Row) + 1,
		UniqId:        fmt.Sprintf("global_code_%d", len(globalCallList)),
		Modifiers:     []symodels.Modifier{symodels.ModifierPublic},
		FullName:      symodels.GlobalCodeName,
	}
	return &methodInfo
}
