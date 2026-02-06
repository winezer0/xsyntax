package parse_java

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *JavaLanguageParser) extractMethod(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, isConstructor bool, path string) symodels.MethodInfo {
	methodInfo := symodels.MethodInfo{}

	if nameNode, ok := captures["method.name"]; ok {
		methodInfo.Name = langutils.GetNodeText(nameNode, src)
	} else if nameNode, ok := captures["constructor.name"]; ok {
		methodInfo.Name = langutils.GetNodeText(nameNode, src)
	}

	methodInfo.Start = int(node.StartPosition().Row) + 1
	methodInfo.End = int(node.EndPosition().Row) + 1

	paramsNode := langutils.GetChildByFieldName(node, "parameters")
	if paramsNode != nil {
		methodInfo.Params = parseJavaParameters(paramsNode, src)
	}

	if !isConstructor {
		typeNode := langutils.GetChildByFieldName(node, "type")
		if typeNode != nil {
			typeText := langutils.GetNodeText(typeNode, src)
			if typeText != "" {
				methodInfo.Returns = []symodels.ReturnInfo{{Type: typeText}}
			}
		}
	}

	if isConstructor {
		methodInfo.MethodType = string(symodels.MethodTypeConstruct)
	} else {
		methodInfo.MethodType = string(symodels.MethodTypeGeneral)
	}

	modifiers := parseJavaModifiers(node, src)
	for _, m := range modifiers {
		methodInfo.Modifiers = append(methodInfo.Modifiers, symodels.Modifier(m))
	}
	langutils.UpdateMethodModifiers(modifiers, &methodInfo)

	methodInfo.UniqId = langutils.GenMethodID(path, methodInfo.Name, methodInfo.Start)
	methodInfo.CalledMethods = []symodels.CalleeInfo{}
	return methodInfo
}
