package parse_py

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *PythonLanguageParser) analyzeMethodInfos(root *treesitter.Node, src []byte) []map[string]interface{} {
	var methods []map[string]interface{}
	var calls []map[string]interface{}

	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *treesitter.Node
		var params []map[string]interface{}
		var paramIndex int

		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			// fmt.Printf("DEBUG Method: Capture %s: %s\n", name, langutils.GetNodeText(&c.Node, src))
			if name == "function.def" {
				def = &c.Node
				info[string(symodels.MethodStart)] = int(c.Node.StartPosition().Row) + 1
				info[string(symodels.MethodEnd)] = int(c.Node.EndPosition().Row) + 1

				// Try to extract return type manually
				for i := 0; i < int(c.Node.ChildCount()); i++ {
					child := c.Node.Child(uint(i))
					// Look for return type annotation. Usually follows "->"
					if child.Kind() == "->" {
						// The next sibling should be the return type
						next := child.NextSibling()
						if next != nil {
							info[string(symodels.MethodReturns)] = langutils.GetNodeText(next, src)
						}
					}
				}
			} else if name == "function.name" {
				info[string(symodels.MethodName)] = langutils.GetNodeText(&c.Node, src)
			} else if name == "method.return_type" {
				info[string(symodels.MethodReturns)] = langutils.GetNodeText(&c.Node, src)
			} else if name == "function.params" {
				// Parse parameters manually from the parameters node
				pNode := c.Node
				for i := 0; i < int(pNode.ChildCount()); i++ {
					child := pNode.Child(uint(i))
					// We want to extract parameter names.
					// Possible children: identifier, typed_parameter, default_parameter, typed_default_parameter, etc.
					// All of them have a 'name' field which is the identifier, except simple identifier which is itself.
					param := map[string]interface{}{}
					var pName string
					var pType string
					var pDefault string
					var isVariadic bool
					var isKwVariadic bool

					if child.Kind() == "identifier" {
						pName = langutils.GetNodeText(child, src)
					} else if child.Kind() == "list_splat_pattern" || child.Kind() == "dictionary_splat_pattern" {
						if child.ChildCount() > 0 {
							base := langutils.GetNodeText(child.Child(0), src)
							if child.Kind() == "list_splat_pattern" {
								isVariadic = true
								pName = base
							} else {
								isKwVariadic = true
								pName = base
							}
						}
					} else {
						nameChild := child.ChildByFieldName("name")
						if nameChild != nil {
							pName = langutils.GetNodeText(nameChild, src)
						}
						typeChild := child.ChildByFieldName("type")
						if typeChild != nil {
							pType = langutils.GetNodeText(typeChild, src)
						}
						valueChild := child.ChildByFieldName("value")
						if valueChild != nil {
							pDefault = langutils.GetNodeText(valueChild, src)
						}
					}

					if pName != "" && pName != "self" {
						param[string(symodels.ParamName)] = pName
						if pType != "" {
							param[string(symodels.ParamType)] = pType
						}
						if pDefault != "" {
							param[string(symodels.ParamDefault)] = pDefault
						}
						param[string(symodels.ParamIndex)] = paramIndex
						if isVariadic {
							param[string(symodels.ParamIsVariadic)] = true
						}
						if isKwVariadic {
							param[string(symodels.ParamIsKwVariadic)] = true
						}
						paramIndex++
						params = append(params, param)
					}
				}
			} else if name == "param.name" {
				// Legacy support if query still uses it
				pName := langutils.GetNodeText(&c.Node, src)
				if pName != "" && pName != "self" {
					params = append(params, map[string]interface{}{
						string(symodels.ParamName):  pName,
						string(symodels.ParamIndex): paramIndex,
					})
					paramIndex++
				}
			} else if name == "call.name" {
				nm := langutils.GetNodeText(&c.Node, src)
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.Python)
				callInfo := map[string]interface{}{
					string(symodels.CallName):     nm,
					string(symodels.CallFuncName): fname,
					string(symodels.CallReceiver): recv,
					string(symodels.CallKindKey):  kind,
					string(symodels.CallStart):    int(c.Node.StartPosition().Row) + 1,
				}
				calls = append(calls, callInfo)
			}
		}
		if def != nil {
			if len(params) > 0 {
				info[string(symodels.MethodParams)] = params
			}
			info[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(info)
			methods = append(methods, info)
		}
	}

	// Assign calls to methods
	for _, call := range calls {
		cStart := call[string(symodels.CallStart)].(int)
		var bestMethod map[string]interface{}
		var bestLen int = 1000000000

		for _, method := range methods {
			mStart := method[string(symodels.MethodStart)].(int)
			mEnd := method[string(symodels.MethodEnd)].(int)
			if cStart >= mStart && cStart <= mEnd {
				mLen := mEnd - mStart
				if mLen < bestLen {
					bestLen = mLen
					bestMethod = method
				}
			}
		}

		if bestMethod != nil {
			arr, _ := bestMethod[string(symodels.MethodCalledMethods)].([]map[string]interface{})
			arr = append(arr, call)
			bestMethod[string(symodels.MethodCalledMethods)] = arr
		}
	}

	return methods
}

func (p *PythonLanguageParser) analyzeClassInfos(root *treesitter.Node, src []byte) []map[string]interface{} {
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *treesitter.Node
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "class.def" {
				def = &c.Node
				info[string(symodels.ClassStart)] = int(c.Node.StartPosition().Row) + 1
				info[string(symodels.ClassEnd)] = int(c.Node.EndPosition().Row) + 1
			} else if name == "class.name" {
				info[string(symodels.ClassName)] = langutils.GetNodeText(&c.Node, src)
			}
		}
		if def != nil {
			info[string(symodels.ClassUniqID)] = langutils.GenerateClassID(info)
			res = append(res, info)
		}
	}
	return res
}

func (p *PythonLanguageParser) analyzeVariableInfos(root *treesitter.Node, src []byte) []map[string]interface{} {
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()

	// 1. Assignments
	if p.assignQ != nil {
		m := cur.Matches(p.assignQ, root, src)
		for match := m.Next(); match != nil; match = m.Next() {
			var declNode *treesitter.Node
			for _, c := range match.Captures {
				cname := p.assignQ.CaptureNames()[c.Index]
				// fmt.Printf("DEBUG Assign: Capture %s: %s\n", cname, langutils.GetNodeText(&c.Node, src))
				if cname == "assignment" {
					n := c.Node
					declNode = &n
				}
			}
			if declNode != nil {
				// We have the assignment node. Need to extract left side.
				// For annotated_assignment: (annotated_assignment left: (identifier) type: (type) right: (expression))
				// For assignment: (assignment left: (pattern_list ...) right: (expression_list ...)) or (assignment left: (identifier) ...)

				// Try "left" field first
				// Note: if annotated_assignment failed to compile, we might only match (assignment).
				// If tree-sitter-python parses "x: int = 1" as something else (e.g. expression_statement -> assignment is NOT matching),
				// then we miss it.
				// However, if "x = 1" is matched, we get it.

				leftNode := declNode.ChildByFieldName("left")
				if leftNode == nil {
					// Sometimes structure is different?
					// Try first child if it's not "left"
					if declNode.ChildCount() > 0 {
						leftNode = declNode.Child(0)
					}
				}

				if leftNode != nil {
					nameText := langutils.GetNodeText(leftNode, src)

					s := declNode.StartPosition()
					e := declNode.EndPosition()
					info := map[string]interface{}{}
					info[string(symodels.VarName)] = nameText
					info[string(symodels.VarNameType)] = "assignment"
					info[string(symodels.VarStart)] = int(s.Row) + 1
					info[string(symodels.VarEnd)] = int(e.Row) + 1
					res = append(res, info)
				}
			}
		}
	}

	// 2. Parameters
	if p.paramsQ != nil {
		m := cur.Matches(p.paramsQ, root, src)
		for match := m.Next(); match != nil; match = m.Next() {
			var plist *treesitter.Node
			for _, c := range match.Captures {
				cname := p.paramsQ.CaptureNames()[c.Index]
				if cname == "plist" {
					n := c.Node
					plist = &n
				}
			}
			if plist != nil {
				// Iterate children of parameters node
				for i := 0; i < int(plist.ChildCount()); i++ {
					child := plist.Child(uint(i))
					var pName string
					// Same logic as in AnalyzeMethodInfos
					if child.Kind() == "identifier" {
						pName = langutils.GetNodeText(child, src)
					} else {
						nameChild := child.ChildByFieldName("name")
						if nameChild != nil {
							pName = langutils.GetNodeText(nameChild, src)
						}
					}

					if pName != "" {
						s := child.StartPosition()
						e := child.EndPosition()
						info := map[string]interface{}{}
						info[string(symodels.VarName)] = pName
						info[string(symodels.VarNameType)] = string(symodels.VarCategoryParam)
						info[string(symodels.VarStart)] = int(s.Row) + 1
						info[string(symodels.VarEnd)] = int(e.Row) + 1
						res = append(res, info)
					}
				}
			}
		}
	}
	return res
}

func (p *PythonLanguageParser) analyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	var imports []string
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "import.def" || name == "import.name" {
				imports = append(imports, langutils.GetNodeText(&c.Node, src))
			}
		}
	}
	deps[string(symodels.DepsImports)] = langutils.CleanImports(imports)
	return deps
}

// analyzeGlobalCodeCalls 分析全局代码调用
func (p *PythonLanguageParser) analyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	var calls []map[string]interface{}

	query := p.globalQ

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		var callNode *treesitter.Node
		var nameNode *treesitter.Node

		for _, capture := range match.Captures {
			cname := query.CaptureNames()[capture.Index]
			if cname == "call" {
				n := capture.Node
				callNode = &n
			} else if cname == "name" {
				n := capture.Node
				nameNode = &n
			}
		}

		if callNode != nil && nameNode != nil {
			if !p.isInsideFunctionOrClass(callNode) {
				nm := langutils.GetNodeText(nameNode, sourceCode)
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.Python)
				calls = append(calls, map[string]interface{}{
					string(symodels.CallName):     nm,
					string(symodels.CallFuncName): fname,
					string(symodels.CallReceiver): recv,
					string(symodels.CallKindKey):  kind,
					string(symodels.CallStart):    int(callNode.StartPosition().Row) + 1,
					string(symodels.CallEnd):      int(callNode.EndPosition().Row) + 1,
				})
			}
		}
	}

	if len(calls) == 0 {
		return nil
	}

	methodInfo := make(map[string]interface{})
	methodInfo[string(symodels.MethodName)] = symodels.GlobalCodeName
	methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeGlobal)
	methodInfo[string(symodels.MethodCalledMethods)] = calls
	methodInfo[string(symodels.MethodStart)] = 1
	methodInfo[string(symodels.MethodEnd)] = int(rootNode.EndPosition().Row) + 1
	methodInfo[string(symodels.MethodUniqID)] = fmt.Sprintf("global_code_%d", len(calls))
	methodInfo[string(symodels.MethodModifiers)] = []string{string(symodels.ModifierPublic)}
	methodInfo[string(symodels.MethodFullName)] = symodels.GlobalCodeName

	return methodInfo
}

func (p *PythonLanguageParser) isInsideFunctionOrClass(node *treesitter.Node) bool {
	curr := node.Parent()
	for curr != nil {
		t := curr.Kind()
		if t == "function_definition" ||
			t == "class_definition" ||
			t == "lambda" {
			return true
		}
		curr = curr.Parent()
	}
	return false
}
