package parse_java

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

// analyzeDependentInfos 从源代码中提取包和导入信息。
// 它遍历查询匹配项以查找包声明和导入语句。
func (p *JavaLanguageParser) analyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	dependentInfos := make(map[string]interface{})
	var packages []string
	var imports []string

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, root, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "package.name" {
				packages = append(packages, langutils.GetNodeText(&c.Node, src))
			} else if name == "import.name" {
				imports = append(imports, langutils.GetNodeText(&c.Node, src))
			}
		}
	}

	if len(packages) > 0 {
		dependentInfos[string(symodels.DepsPackages)] = packages
	}
	dependentInfos[string(symodels.DepsImports)] = langutils.CleanImports(imports)
	return dependentInfos
}

// analyzeAll traverses the syntax tree to extract methods, classes, calls, and variables.
// It uses the configured Tree-sitter query to identify relevant nodes and extract their details.
func (p *JavaLanguageParser) analyzeAll(root *treesitter.Node, src []byte, deps map[string]interface{}) ([]map[string]interface{}, []map[string]interface{}, []tempCallInfo, []map[string]interface{}) {
	var methods []map[string]interface{}
	var classes []map[string]interface{}
	var calls []tempCallInfo
	var vars []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, root, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		// Prepare capture map for this match
		captures := make(map[string]*treesitter.Node)
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			n := c.Node
			captures[name] = &n
		}

		// Check for Method
		if node, ok := captures["method.def"]; ok {
			methods = append(methods, p.extractMethod(node, src, captures, false))
		} else if node, ok := captures["constructor.def"]; ok {
			methods = append(methods, p.extractMethod(node, src, captures, true))
		}

		// Check for Class/Interface/Enum
		if node, ok := captures["class.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures, "class", deps))
		} else if node, ok := captures["interface.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures, "interface", deps))
		} else if node, ok := captures["enum.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures, "enum", deps))
		}

		// Check for Calls
		if node, ok := captures["call.name"]; ok {
			callExpr := node.Parent() // method_invocation
			if callExpr == nil {
				callExpr = node
			}

			nm := langutils.GetNodeText(node, src)
			recv, fname, kind := langutils.NormalizeCallName(nm, symodels.Java)

			c := map[string]interface{}{
				string(symodels.CallName):     nm,
				string(symodels.CallFuncName): fname,
				string(symodels.CallReceiver): recv,
				string(symodels.CallKindKey):  kind,
				string(symodels.CallStart):    int(callExpr.StartPosition().Row) + 1,
				string(symodels.CallEnd):      int(callExpr.EndPosition().Row) + 1,
			}
			calls = append(calls, tempCallInfo{
				Data:  c,
				Start: int(callExpr.StartPosition().Row) + 1,
				End:   int(callExpr.EndPosition().Row) + 1,
			})
		} else if node, ok := captures["call.explicit"]; ok {
			// Explicit constructor invocation (this/super)
			name := "this" // Default
			for i := 0; i < int(node.ChildCount()); i++ {
				child := node.Child(uint(i))
				txt := langutils.GetNodeText(child, src)
				if txt == "this" || txt == "super" {
					name = txt
					break
				}
			}

			c := map[string]interface{}{
				string(symodels.CallName):     name,
				string(symodels.CallFuncName): name,
				string(symodels.CallReceiver): "",
				string(symodels.CallKindKey):  string(symodels.CallKindConstructor),
				string(symodels.CallStart):    int(node.StartPosition().Row) + 1,
				string(symodels.CallEnd):      int(node.EndPosition().Row) + 1,
			}
			calls = append(calls, tempCallInfo{
				Data:  c,
				Start: int(node.StartPosition().Row) + 1,
				End:   int(node.EndPosition().Row) + 1,
			})
		}

		// Check for Variables
		if node, ok := captures["field.def"]; ok {
			vars = append(vars, p.extractVar(node, src, captures, string(symodels.VarCategoryField)))
		} else if node, ok := captures["local.def"]; ok {
			vars = append(vars, p.extractVar(node, src, captures, string(symodels.VarCategoryLocal)))
		}
	}

	return methods, classes, calls, vars
}

// extractMethod parses a method definition node and extracts its details including name, parameters, return type, and modifiers.
func (p *JavaLanguageParser) extractMethod(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, isConstructor bool) map[string]interface{} {
	methodInfo := make(map[string]interface{})

	// Name
	if nameNode, ok := captures["method.name"]; ok {
		methodInfo[string(symodels.MethodName)] = langutils.GetNodeText(nameNode, src)
	} else if nameNode, ok := captures["constructor.name"]; ok {
		methodInfo[string(symodels.MethodName)] = langutils.GetNodeText(nameNode, src)
	}

	// Range
	methodInfo[string(symodels.MethodStart)] = int(node.StartPosition().Row) + 1
	methodInfo[string(symodels.MethodEnd)] = int(node.EndPosition().Row) + 1

	// Params
	paramsNode := langutils.GetChildByFieldName(node, "parameters")
	if paramsNode != nil {
		methodInfo[string(symodels.MethodParams)] = parseJavaParameters(paramsNode, src)
	}

	// Return Type (for methods)
	if !isConstructor {
		typeNode := langutils.GetChildByFieldName(node, "type")
		if typeNode != nil {
			methodInfo[string(symodels.MethodReturns)] = langutils.GetNodeText(typeNode, src)
		}
	}

	methodInfo[string(symodels.MethodIsConstructor)] = isConstructor
	if isConstructor {
		methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeConstruct)
	} else {
		methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeGeneral)
	}

	// Modifiers
	modifiers := parseJavaModifiers(node, src)
	methodInfo[string(symodels.MethodModifiers)] = modifiers
	methodInfo = langutils.UpdateMethodModifiers(modifiers, methodInfo)

	// ID
	methodInfo[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(methodInfo)

	return methodInfo
}

// extractClass parses a class/interface/enum definition node and extracts its details.
func (p *JavaLanguageParser) extractClass(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, kind string, deps map[string]interface{}) map[string]interface{} {
	info := make(map[string]interface{})

	// Name
	if n, ok := captures[kind+".name"]; ok {
		info[string(symodels.ClassName)] = langutils.GetNodeText(n, src)
	}

	info[string(symodels.ClassStart)] = int(node.StartPosition().Row) + 1
	info[string(symodels.ClassEnd)] = int(node.EndPosition().Row) + 1

	if kind == string(symodels.CallKindInterface) {
		info[string(symodels.ClassIsInterface)] = true
	} else if kind == string(symodels.CallKindEnum) {
		info[string(symodels.ClassIsEnum)] = true
	}

	// Extends
	if n, ok := captures[kind+".extends"]; ok {
		info[string(symodels.ClassExtends)] = langutils.GetNodeText(n, src)
	}

	// Modifiers
	modifiers := parseJavaModifiers(node, src)
	for _, m := range modifiers {
		if m == string(symodels.ModifierAbstract) {
			info[string(symodels.ClassIsAbstract)] = true
		}
	}

	// Package
	if packages, ok := deps[string(symodels.DepsPackages)].([]string); ok && len(packages) > 0 {
		info[string(symodels.ClassNamespace)] = packages[0]
	}

	info[string(symodels.ClassUniqID)] = langutils.GenerateClassID(info)
	return info
}

// extractVar 解析变量定义节点（字段或局部变量）并提取其详细信息。
func (p *JavaLanguageParser) extractVar(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, kind string) map[string]interface{} {
	info := make(map[string]interface{})

	if n, ok := captures[kind+".name"]; ok {
		info[string(symodels.VarName)] = langutils.GetNodeText(n, src)
	}

	// Type
	typeNode := langutils.GetChildByFieldName(node, "type")
	if typeNode != nil {
		info[string(symodels.VarType)] = langutils.GetNodeText(typeNode, src)
	}

	info[string(symodels.VarStart)] = int(node.StartPosition().Row) + 1
	info[string(symodels.VarEnd)] = int(node.EndPosition().Row) + 1
	info[string(symodels.VarNameType)] = node.Kind()

	modifiers := parseJavaModifiers(node, src)
	for _, m := range modifiers {
		if m == string(symodels.ModifierAbstract) {
			info[string(symodels.VarIsStatic)] = true
		} else if m == string(symodels.ModifierPublic) {
			info[string(symodels.VarIsPublic)] = true
		}
	}

	return info
}

// identifyGlobalCalls 识别不在任何提取方法内的调用（例如，在字段初始化器或静态块中）。
func (p *JavaLanguageParser) identifyGlobalCalls(root *treesitter.Node, methods []map[string]interface{}, calls []tempCallInfo) map[string]interface{} {
	var globalCallList []map[string]interface{}

	for _, call := range calls {
		assigned := false
		for _, method := range methods {
			mStart := method[string(symodels.MethodStart)].(int)
			mEnd := method[string(symodels.MethodEnd)].(int)
			if mStart <= call.Start && mEnd >= call.End {
				assigned = true
				break
			}
		}
		if !assigned {
			globalCallList = append(globalCallList, call.Data)
		}
	}

	if len(globalCallList) == 0 {
		return nil
	}

	methodInfo := make(map[string]interface{})
	methodInfo[string(symodels.MethodName)] = symodels.GlobalCodeName
	methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeGlobal)
	methodInfo[string(symodels.MethodCalledMethods)] = globalCallList
	methodInfo[string(symodels.MethodStart)] = 1
	methodInfo[string(symodels.MethodEnd)] = int(root.EndPosition().Row) + 1
	methodInfo[string(symodels.MethodUniqID)] = fmt.Sprintf("global_code_%d", len(globalCallList))
	methodInfo[string(symodels.MethodModifiers)] = []string{string(symodels.ModifierPublic)}
	methodInfo[string(symodels.MethodFullName)] = symodels.GlobalCodeName

	return methodInfo
}
