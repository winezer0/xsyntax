package langparser

// TreeSitterAdapter Tree-Sitter适配器接口
type TreeSitterAdapter interface {
	// CreateParser 创建解析器
	CreateParser() interface{}

	// SetLanguage 设置语言
	SetLanguage(parser interface{}, language interface{})

	// Parse 解析代码
	Parse(parser interface{}, sourceCode []byte) interface{}

	// GetRootNode 获取根节点
	GetRootNode(tree interface{}) interface{}

	// CreateQuery 创建查询
	CreateQuery(language interface{}, queryString string) (interface{}, error)

	// ExecuteQuery 执行查询
	ExecuteQuery(query interface{}, rootNode interface{}) []interface{}

	// Close 关闭资源
	Close(resource interface{})
}

// ASTNodeAdapter AST节点适配器接口
type ASTNodeAdapter interface {
	// Type 获取节点类型
	Type() string

	// Text 获取节点文本
	Text(sourceCode []byte) string

	// StartPosition 获取开始位置
	StartPosition() Position

	// EndPosition 获取结束位置
	EndPosition() Position

	// HasError 是否有错误
	HasError() bool

	// ChildCount 获取子节点数量
	ChildCount() int

	// Child 获取子节点
	Child(index int) ASTNodeAdapter

	// ChildByFieldName 通过字段名获取子节点
	ChildByFieldName(fieldName string) ASTNodeAdapter

	// ChildByType 通过类型获取子节点
	ChildByType(nodeType string) ASTNodeAdapter
}

// Position 位置信息
type Position struct {
	Row    int
	Column int
}
