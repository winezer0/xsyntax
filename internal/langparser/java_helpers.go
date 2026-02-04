package langparser

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
)

// parseJavaModifiers 解析Java修饰符
func parseJavaModifiers(node *treesitter.Node, sourceCode []byte) []string {
	var modifiers []string

	// 查找修饰符节点
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if getNodeType(child) == "modifiers" {
			for j := 0; j < int(child.ChildCount()); j++ {
				modChild := child.Child(uint(j))
				modifiers = append(modifiers, getNodeText(modChild, sourceCode))
			}
			break
		}
	}

	return modifiers
}
