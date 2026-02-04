package parse_java

import (
	"github.com/winezer0/xsyntax/internal/langutils"

	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"

	treesitter "github.com/tree-sitter/go-tree-sitter"
)

// AnalyzeClassInfos 分析Java类信息
func (p *JavaLanguageParser) AnalyzeClassInfos(rootNode *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{} {
	var classInfos []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		info := make(map[string]interface{})
		var defNode *treesitter.Node
		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			n := capture.Node
			switch cname {
			case "class.def", "interface.def", "enum.def":
				defNode = &n
				// 位置
				info[string(symodels.ClassStart)] = int(n.StartPosition().Row) + 1
				info[string(symodels.ClassEnd)] = int(n.EndPosition().Row) + 1
				// 类型标记
				info[string(symodels.ClassIsInterface)] = n.Kind() == "interface_declaration"
				info[string(symodels.ClassIsEnum)] = n.Kind() == "enum_declaration"
			case "class.name", "interface.name", "enum.name":
				info[string(symodels.ClassName)] = langutils.GetNodeText(&n, sourceCode)
			case "class.extends", "interface.extends":
				info[string(symodels.ClassExtends)] = langutils.GetNodeText(&n, sourceCode)
			case "class.implements":
				// 多接口抓取时多次追加
				if arr, ok := info[string(symodels.ClassInterfaces)].([]string); ok {
					info[string(symodels.ClassInterfaces)] = append(arr, langutils.GetNodeText(&n, sourceCode))
				} else {
					info[string(symodels.ClassInterfaces)] = []string{langutils.GetNodeText(&n, sourceCode)}
				}
			}
		}
		if defNode != nil {
			// 包信息
			if packages, ok := dependentInfos["packages"].([]string); ok && len(packages) > 0 {
				info[string(symodels.ClassNamespace)] = packages[0]
			}
			info[string(symodels.ClassUniqID)] = langutils.GenerateClassID(info)
			classInfos = append(classInfos, info)
		}
	}
	return classInfos
}

// AnalyzeVariableInfos 分析Java变量信息
func (p *JavaLanguageParser) AnalyzeVariableInfos(rootNode *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) []map[string]interface{} {
	var variableInfos []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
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
func (p *JavaLanguageParser) AnalyzeDependentInfos(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	dependentInfos := make(map[string]interface{})
	var packages []string
	var imports []string
	var classes []string

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, rootNode, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			n := capture.Node
			if cname == "package.def" {
				if nameNode := langutils.GetChildByFieldName(&n, "name"); nameNode != nil {
					packages = append(packages, langutils.GetNodeText(nameNode, sourceCode))
				}
			} else if cname == "import.def" {
				if nameNode := langutils.GetChildByFieldName(&n, "name"); nameNode != nil {
					imports = append(imports, langutils.GetNodeText(nameNode, sourceCode))
				}
			} else if cname == "class.name" || cname == "interface.name" || cname == "enum.name" {
				classes = append(classes, langutils.GetNodeText(&n, sourceCode))
			}
		}
	}
	dependentInfos["packages"] = packages
	// fallback if imports not captured by current grammar variant
	if len(imports) == 0 {
		imports = analyzeJavaImports(p.language, rootNode, sourceCode)
	}
	dependentInfos["imports"] = langutils.CleanImports(imports)
	dependentInfos["classes"] = classes
	return dependentInfos
}

// parseJavaClassInfo 解析Java类信息
func parseJavaClassInfo(node *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) map[string]interface{} {
	classInfo := make(map[string]interface{})
	// 名称与类型
	if nameNode := langutils.GetChildByFieldName(node, "name"); nameNode != nil {
		classInfo[string(symodels.ClassName)] = langutils.GetNodeText(nameNode, sourceCode)
	}
	nodeType := node.Kind()
	classInfo[string(symodels.ClassIsInterface)] = nodeType == "interface_declaration"
	classInfo[string(symodels.ClassIsEnum)] = nodeType == "enum_declaration"
	// 位置
	startPos := node.StartPosition()
	endPos := node.EndPosition()
	classInfo[string(symodels.ClassStart)] = int(startPos.Row) + 1
	classInfo[string(symodels.ClassEnd)] = int(endPos.Row) + 1
	// 从严格查询捕获中尝试继承/接口（在 AnalyzeClassInfos 中通过 captures 注入）
	// 包信息
	if packages, ok := dependentInfos["packages"].([]string); ok && len(packages) > 0 {
		classInfo[string(symodels.ClassNamespace)] = packages[0]
	}
	// 修饰符
	modifiers := parseJavaModifiers(node, sourceCode)
	for _, modifier := range modifiers {
		if modifier == "abstract" {
			classInfo[string(symodels.ClassIsAbstract)] = true
		}
	}
	// 唯一ID
	classInfo[string(symodels.ClassUniqID)] = langutils.GenerateClassID(classInfo)
	return classInfo
}

// parseJavaVariableInfo 解析Java变量信息
func parseJavaVariableInfo(node *treesitter.Node, sourceCode []byte, dependentInfos map[string]interface{}) map[string]interface{} {
	variableInfo := make(map[string]interface{})

	// 获取变量名
	declaratorNode := langutils.GetChildByType(node, "variable_declarator")
	if declaratorNode != nil {
		nameNode := langutils.GetChildByFieldName(declaratorNode, "name")
		if nameNode != nil {
			variableInfo[string(symodels.VarName)] = langutils.GetNodeText(nameNode, sourceCode)
		}
	}

	// 获取位置信息
	startPos := node.StartPosition()
	endPos := node.EndPosition()
	variableInfo[string(symodels.VarStart)] = int(startPos.Row) + 1
	variableInfo[string(symodels.VarEnd)] = int(endPos.Row) + 1

	// 获取变量类型
	typeNode := langutils.GetChildByFieldName(node, "type")
	if typeNode != nil {
		variableInfo[string(symodels.VarType)] = langutils.GetNodeText(typeNode, sourceCode)
	}

	// 获取变量类型
	variableInfo[string(symodels.VarNameType)] = node.Kind()

	// 获取修饰符
	modifiers := parseJavaModifiers(node, sourceCode)
	for _, modifier := range modifiers {
		if modifier == "static" {
			variableInfo[string(symodels.VarIsStatic)] = true
		} else if modifier == "public" {
			variableInfo[string(symodels.VarIsPublic)] = true
		}
	}

	return variableInfo
}

// parseJavaInterfaces 解析Java接口列表
func parseJavaInterfaces(node *treesitter.Node, sourceCode []byte) []string {
	var interfaces []string
	// 保留，若严格查询不可用时作为兜底
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if langutils.GetNodeType(child) == "interface_type_list" {
			for j := 0; j < int(child.ChildCount()); j++ {
				typeChild := child.Child(uint(j))
				if langutils.GetNodeType(typeChild) == "type_identifier" {
					interfaces = append(interfaces, langutils.GetNodeText(typeChild, sourceCode))
				}
			}
			break
		}
	}
	return interfaces
}

// analyzeJavaPackages 分析Java包声明
func analyzeJavaPackages(language *treesitter.Language, rootNode *treesitter.Node, sourceCode []byte) []string {
	var packages []string

	query, err := treesitter.NewQuery(language, `
		(package_declaration) @package
	`)
	if err != nil {
		logging.Errorf("创建Java包查询失败: %v", err)
		return packages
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
				packages = append(packages, langutils.GetNodeText(nameNode, sourceCode))
			}
		}
	}

	return packages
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

// analyzeJavaClassDefinitions 分析Java类定义
func analyzeJavaClassDefinitions(language *treesitter.Language, rootNode *treesitter.Node, sourceCode []byte) []string {
	var classes []string

	query, err := treesitter.NewQuery(language, `
		(class_declaration name: (identifier) @class_name)
		(interface_declaration name: (identifier) @interface_name)
		(enum_declaration name: (identifier) @enum_name)
	`)
	if err != nil {
		logging.Errorf("创建Java类定义查询失败: %v", err)
		return classes
	}
	defer query.Close()

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			node := capture.Node
			classes = append(classes, langutils.GetNodeText(&node, sourceCode))
		}
	}

	return classes
}
