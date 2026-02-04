package parse_java

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
)

// parseJavaModifiers 解析Java修饰符
func parseJavaModifiers(node *treesitter.Node, sourceCode []byte) []string {
	var modifiers []string

	// 查找修饰符节点
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if langutils.GetNodeType(child) == "modifiers" {
			for j := 0; j < int(child.ChildCount()); j++ {
				modChild := child.Child(uint(j))
				modifiers = append(modifiers, langutils.GetNodeText(modChild, sourceCode))
			}
			break
		}
	}

	return modifiers
}
