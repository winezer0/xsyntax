package analysis

import (
	"fmt"

	"github.com/winezer0/xsyntax/internal/logging"
	"github.com/winezer0/xsyntax/models"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// AnalyzeClassInfos 分析Java类信息
func (p *JavaLanguageParser) AnalyzeClassInfos(rootNode *tree_sitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{} {
	var classInfos []map[string]interface{}
	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		info := make(map[string]interface{})
		var defNode *tree_sitter.Node
		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			n := capture.Node
			switch cname {
			case "class.def", "interface.def", "enum.def":
				defNode = &n
				// 位置
				info[string(models.ClassStart)] = int(n.StartPosition().Row) + 1
				info[string(models.ClassEnd)] = int(n.EndPosition().Row) + 1
				// 类型标记
				info[string(models.ClassIsInterface)] = n.Kind() == "interface_declaration"
				info[string(models.ClassIsEnum)] = n.Kind() == "enum_declaration"
			case "class.name", "interface.name", "enum.name":
				info[string(models.ClassName)] = getNodeText(&n, sourceCode)
			case "class.extends", "interface.extends":
				info[string(models.ClassExtends)] = getNodeText(&n, sourceCode)
			case "class.implements":
				// 多接口抓取时多次追加
				if arr, ok := info[string(models.ClassInterfaces)].([]string); ok {
					info[string(models.ClassInterfaces)] = append(arr, getNodeText(&n, sourceCode))
				} else {
					info[string(models.ClassInterfaces)] = []string{getNodeText(&n, sourceCode)}
				}
			}
		}
		if defNode != nil {
			// 包信息
			if packages, ok := dependentInfos["packages"].([]string); ok && len(packages) > 0 {
				info[string(models.ClassNamespace)] = packages[0]
			}
			info[string(models.ClassUniqID)] = generateClassID(info)
			classInfos = append(classInfos, info)
		}
	}
	return classInfos
}

// AnalyzeVariableInfos 分析Java变量信息
func (p *JavaLanguageParser) AnalyzeVariableInfos(rootNode *tree_sitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{} {
	var variableInfos []map[string]interface{}
	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			if cname == "field.def" || cname == "local.def" {
				node := capture.Node
				variableInfo := parseJavaVariableInfo(&node, sourceCode, dependentInfos)
				if variableInfo != nil {
					variableInfos = append(variableInfos, variableInfo)
				}
			}
		}
	}
	return variableInfos
}

// AnalyzeDependentInfos 分析Java依赖信息
func (p *JavaLanguageParser) AnalyzeDependentInfos(rootNode *tree_sitter.Node, sourceCode []byte) map[string]interface{} {
	dependentInfos := make(map[string]interface{})
	var packages []string
	var imports []string
	var classes []string

	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			n := capture.Node
			if cname == "package.def" {
				if nameNode := getChildByFieldName(&n, "name"); nameNode != nil {
					packages = append(packages, getNodeText(nameNode, sourceCode))
				}
			} else if cname == "import.def" {
				if nameNode := getChildByFieldName(&n, "name"); nameNode != nil {
					imports = append(imports, getNodeText(nameNode, sourceCode))
				}
			} else if cname == "class.name" || cname == "interface.name" || cname == "enum.name" {
				classes = append(classes, getNodeText(&n, sourceCode))
			}
		}
	}
	dependentInfos["packages"] = packages
	// fallback if imports not captured by current grammar variant
	if len(imports) == 0 {
		imports = analyzeJavaImports(p.language, rootNode, sourceCode)
	}
	dependentInfos["imports"] = CleanImports(imports)
	dependentInfos["classes"] = classes
	return dependentInfos
}

// parseJavaClassInfo 解析Java类信息
func parseJavaClassInfo(node *tree_sitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) map[string]interface{} {
	classInfo := make(map[string]interface{})
	// 名称与类型
	if nameNode := getChildByFieldName(node, "name"); nameNode != nil {
		classInfo[string(models.ClassName)] = getNodeText(nameNode, sourceCode)
	}
	nodeType := node.Kind()
	classInfo[string(models.ClassIsInterface)] = nodeType == "interface_declaration"
	classInfo[string(models.ClassIsEnum)] = nodeType == "enum_declaration"
	// 位置
	startPos := node.StartPosition()
	endPos := node.EndPosition()
	classInfo[string(models.ClassStart)] = int(startPos.Row) + 1
	classInfo[string(models.ClassEnd)] = int(endPos.Row) + 1
	// 从严格查询捕获中尝试继承/接口（在 AnalyzeClassInfos 中通过 captures 注入）
	// 包信息
	if packages, ok := dependentInfos["packages"].([]string); ok && len(packages) > 0 {
		classInfo[string(models.ClassNamespace)] = packages[0]
	}
	// 修饰符
	modifiers := parseJavaModifiers(node, sourceCode)
	for _, modifier := range modifiers {
		if modifier == "abstract" {
			classInfo[string(models.ClassIsAbstract)] = true
		}
	}
	// 唯一ID
	classInfo[string(models.ClassUniqID)] = generateClassID(classInfo)
	return classInfo
}

// parseJavaVariableInfo 解析Java变量信息
func parseJavaVariableInfo(node *tree_sitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) map[string]interface{} {
	variableInfo := make(map[string]interface{})

	// 获取变量名
	declaratorNode := getChildByType(node, "variable_declarator")
	if declaratorNode != nil {
		nameNode := getChildByFieldName(declaratorNode, "name")
		if nameNode != nil {
			variableInfo[string(models.VarName)] = getNodeText(nameNode, sourceCode)
		}
	}

	// 获取位置信息
	startPos := node.StartPosition()
	endPos := node.EndPosition()
	variableInfo[string(models.VarStart)] = int(startPos.Row) + 1
	variableInfo[string(models.VarEnd)] = int(endPos.Row) + 1

	// 获取变量类型
	typeNode := getChildByFieldName(node, "type")
	if typeNode != nil {
		variableInfo[string(models.VarType)] = getNodeText(typeNode, sourceCode)
	}

	// 获取变量类型
	variableInfo[string(models.VarNameType)] = node.Kind()

	// 获取修饰符
	modifiers := parseJavaModifiers(node, sourceCode)
	for _, modifier := range modifiers {
		if modifier == "static" {
			variableInfo[string(models.VarIsStatic)] = true
		} else if modifier == "public" {
			variableInfo[string(models.VarIsPublic)] = true
		}
	}

	return variableInfo
}

// parseJavaInterfaces 解析Java接口列表
func parseJavaInterfaces(node *tree_sitter.Node, sourceCode []byte) []string {
	var interfaces []string
	// 保留，若严格查询不可用时作为兜底
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if getNodeType(child) == "interface_type_list" {
			for j := 0; j < int(child.ChildCount()); j++ {
				typeChild := child.Child(uint(j))
				if getNodeType(typeChild) == "type_identifier" {
					interfaces = append(interfaces, getNodeText(typeChild, sourceCode))
				}
			}
			break
		}
	}
	return interfaces
}

// analyzeJavaPackages 分析Java包声明
func analyzeJavaPackages(language *tree_sitter.Language, rootNode *tree_sitter.Node, sourceCode []byte) []string {
	var packages []string

	query, err := tree_sitter.NewQuery(language, `
		(package_declaration) @package
	`)
	if err != nil {
		logging.Errorf("创建Java包查询失败: %v", err)
		return packages
	}
	defer query.Close()

	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			node := capture.Node
			nameNode := getChildByFieldName(&node, "name")
			if nameNode != nil {
				packages = append(packages, getNodeText(nameNode, sourceCode))
			}
		}
	}

	return packages
}

// analyzeJavaImports 分析Java导入语句
func analyzeJavaImports(language *tree_sitter.Language, rootNode *tree_sitter.Node, sourceCode []byte) []string {
	var imports []string

	query, err := tree_sitter.NewQuery(language, `
		(import_declaration) @import
	`)
	if err != nil {
		logging.Errorf("创建Java导入查询失败: %v", err)
		return imports
	}
	defer query.Close()

	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			node := capture.Node
			nameNode := getChildByFieldName(&node, "name")
			if nameNode != nil {
				imports = append(imports, getNodeText(nameNode, sourceCode))
			}
		}
	}

	return imports
}

// analyzeJavaClassDefinitions 分析Java类定义
func analyzeJavaClassDefinitions(language *tree_sitter.Language, rootNode *tree_sitter.Node, sourceCode []byte) []string {
	var classes []string

	query, err := tree_sitter.NewQuery(language, `
		(class_declaration name: (identifier) @class_name)
		(interface_declaration name: (identifier) @interface_name)
		(enum_declaration name: (identifier) @enum_name)
	`)
	if err != nil {
		logging.Errorf("创建Java类定义查询失败: %v", err)
		return classes
	}
	defer query.Close()

	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			node := capture.Node
			classes = append(classes, getNodeText(&node, sourceCode))
		}
	}

	return classes
}

// generateClassID 生成类唯一ID
func generateClassID(classInfo map[string]interface{}) string {
	name, _ := classInfo[string(models.ClassName)].(string)
	start, _ := classInfo[string(models.ClassStart)].(int)
	return fmt.Sprintf("class_%s_%d", name, start)
}
