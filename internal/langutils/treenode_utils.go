package langutils

import treesitter "github.com/tree-sitter/go-tree-sitter"

// GetChildByFieldName 通过字段名获取子节点
func GetChildByFieldName(node *treesitter.Node, fieldName string) *treesitter.Node {
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		field := node.FieldNameForChild(uint32(i))
		if field == fieldName {
			return child
		}
	}
	return nil
}

// GetChildByType 通过类型获取子节点
func GetChildByType(node *treesitter.Node, nodeType string) *treesitter.Node {
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if GetNodeType(child) == nodeType {
			return child
		}
	}
	return nil
}

// GetNodeType 获取节点类型
func GetNodeType(node *treesitter.Node) string {
	if node == nil {
		return ""
	}
	return node.Kind()
}

// GetNodeText 获取节点文本
func GetNodeText(node *treesitter.Node, sourceCode []byte) string {
	if node == nil {
		return ""
	}
	return node.Utf8Text(sourceCode)
}
