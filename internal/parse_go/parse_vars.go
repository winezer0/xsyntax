package parse_go

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *GoLanguageParser) extractVar(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, kind string) symodels.VariableInfo {
	varInfo := symodels.VariableInfo{}

	if n, ok := captures[kind+".name"]; ok {
		varInfo.Name = langutils.GetNodeText(n, src)
	}

	if n, ok := captures[kind+".type"]; ok {
		varInfo.ValueType = langutils.GetNodeText(n, src)
	}

	varInfo.Start = int(node.StartPosition().Row) + 1
	varInfo.End = int(node.EndPosition().Row) + 1
	varInfo.NameType = kind

	if kind == "const" {
		varInfo.Category = string(symodels.VarCategoryConstant)
	}

	// Check first char of name for Public/Private
	if name := varInfo.Name; len(name) > 0 {
		first := name[0]
		if first >= 'A' && first <= 'Z' {
			varInfo.IsPublic = true
		}
	}

	return varInfo
}
