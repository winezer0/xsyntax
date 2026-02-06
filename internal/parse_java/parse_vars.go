package parse_java

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *JavaLanguageParser) extractVar(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, kind string) symodels.VariableInfo {
	info := symodels.VariableInfo{}

	if n, ok := captures[kind+".name"]; ok {
		info.Name = langutils.GetNodeText(n, src)
	}

	typeNode := langutils.GetChildByFieldName(node, "type")
	if typeNode != nil {
		info.ValueType = langutils.GetNodeText(typeNode, src)
	}

	info.Start = int(node.StartPosition().Row) + 1
	info.End = int(node.EndPosition().Row) + 1
	info.NameType = node.Kind()
	info.Category = kind

	modifiers := parseJavaModifiers(node, src)
	for _, m := range modifiers {
		if m == string(symodels.ModifierAbstract) {
			info.IsStatic = true
		} else if m == string(symodels.ModifierPublic) {
			info.IsPublic = true
		}
	}

	return info
}
