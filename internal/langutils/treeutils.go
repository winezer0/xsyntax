package langutils

import tree_sitter "github.com/tree-sitter/go-tree-sitter"

// GetChildByFieldName 通过字段名获取子节点
func GetChildByFieldName(node *tree_sitter.Node, fieldName string) *tree_sitter.Node {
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
func GetChildByType(node *tree_sitter.Node, nodeType string) *tree_sitter.Node {
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if GetNodeType(child) == nodeType {
			return child
		}
	}
	return nil
}

// GetNodeType 获取节点类型
func GetNodeType(node *tree_sitter.Node) string {
	if node == nil {
		return ""
	}
	return node.Kind()
}

// GetNodeText 获取节点文本
func GetNodeText(node *tree_sitter.Node, sourceCode []byte) string {
	if node == nil {
		return ""
	}
	return node.Utf8Text(sourceCode)
}
