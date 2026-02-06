package parse_js

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"strings"
)

func extractModifiers(node *treesitter.Node, src []byte) []symodels.Modifier {
	var modifiers []symodels.Modifier
	// Look at children for "static", "async"
	count := int(node.ChildCount())
	for i := 0; i < count; i++ {
		child := node.Child(uint(i))
		text := langutils.GetNodeText(child, src)
		if strings.EqualFold(text, string(symodels.ModifierStatic)) {
			modifiers = append(modifiers, symodels.ModifierStatic)
		}
	}
	return modifiers
}
