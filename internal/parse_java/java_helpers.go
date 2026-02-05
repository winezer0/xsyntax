package parse_java

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
    "github.com/winezer0/xsyntax/symodels"
    "github.com/winezer0/xutils/logging"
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

// parseJavaParameters 解析Java参数列表
func parseJavaParameters(node *treesitter.Node, sourceCode []byte) []map[string]interface{} {
	var parameters []map[string]interface{}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if langutils.GetNodeType(child) == "formal_parameter" {
			param := make(map[string]interface{})

			// 获取参数名
			nameNode := langutils.GetChildByFieldName(child, "name")
			if nameNode != nil {
				param[string(symodels.ParamName)] = langutils.GetNodeText(nameNode, sourceCode)
			}

			// 获取参数类型
			typeNode := langutils.GetChildByFieldName(child, "type")
			if typeNode != nil {
				param[string(symodels.ParamType)] = langutils.GetNodeText(typeNode, sourceCode)
			}

			parameters = append(parameters, param)
		}
	}

	return parameters
}

// analyzeJavaImports 分析Java导入语句
func analyzeJavaImports(language *treesitter.Language, rootNode *treesitter.Node, sourceCode []byte) []string {
	var imports []string

	query, err := treesitter.NewQuery(language, `
		(import_declaration) @import
	`)
	if err != nil {
		logging.Errorf("创建Java导入查询失败: %v", err)
		return imports
	}
	defer query.Close()

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			node := capture.Node
			nameNode := langutils.GetChildByFieldName(&node, "name")
			if nameNode != nil {
				imports = append(imports, langutils.GetNodeText(nameNode, sourceCode))
			}
		}
	}

	return imports
}
