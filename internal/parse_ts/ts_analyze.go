package parse_ts

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"strings"
)

func normalizeTSTypeString(s string) string {
	if s == "" {
		return ""
	}
	ns := strings.TrimSpace(s)
	ns = strings.ReplaceAll(ns, " | ", "|")
	ns = strings.ReplaceAll(ns, " |", "|")
	ns = strings.ReplaceAll(ns, "| ", "|")
	ns = strings.ReplaceAll(ns, " <", "<")
	ns = strings.ReplaceAll(ns, "< ", "<")
	ns = strings.ReplaceAll(ns, " >", ">")
	ns = strings.ReplaceAll(ns, "> ", ">")
	return ns
}

func (p *TypeScriptLanguageParser) analyzeMethodInfos(root *treesitter.Node, src []byte) []map[string]interface{} {
	var methods []map[string]interface{}
	var calls []map[string]interface{}

	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *treesitter.Node
		var params []map[string]interface{}
		var pIndex int
		var hasParamsNode bool
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "function.def" || name == "method.def" || name == "constructor.def" {
				def = &c.Node
				info[string(symodels.MethodStart)] = int(c.Node.StartPosition().Row) + 1
				info[string(symodels.MethodEnd)] = int(c.Node.EndPosition().Row) + 1
			} else if name == "function.name" || name == "method.name" || name == "constructor.name" {
				info[string(symodels.MethodName)] = langutils.GetNodeText(&c.Node, src)
			} else if name == "method.return_type" {
				rt := langutils.GetNodeText(&c.Node, src)
				rt = strings.TrimPrefix(rt, ":")
				info[string(symodels.MethodReturns)] = strings.TrimSpace(rt)
			} else if name == "function.params" {
				hasParamsNode = true
				pNode := c.Node
				for i := 0; i < int(pNode.ChildCount()); i++ {
					child := pNode.Child(uint(i))
					text := langutils.GetNodeText(child, src)
					if text == "(" || text == ")" || text == "," {
						continue
					}

					param := map[string]interface{}{}
					var pName string
					var pType string
					var pDefault string

					kind := child.Kind()
					switch kind {
					case "identifier":
						pName = text
					case "required_parameter", "optional_parameter":
						pattern := child.ChildByFieldName("pattern")
						if pattern != nil {
							pName = langutils.GetNodeText(pattern, src)
						}
						typeNode := child.ChildByFieldName("type")
						if typeNode != nil {
							pType = langutils.GetNodeText(typeNode, src)
						}
						if kind == "optional_parameter" {
							param[string(symodels.ParamIsOptional)] = true
						}
					case "rest_parameter":
						pattern := child.ChildByFieldName("pattern")
						if pattern != nil {
							pName = langutils.GetNodeText(pattern, src)
						}
						typeNode := child.ChildByFieldName("type")
						if typeNode != nil {
							pType = langutils.GetNodeText(typeNode, src)
						}
						param[string(symodels.ParamIsRest)] = true
					case "assignment_pattern":
						left := child.ChildByFieldName("left")
						if left != nil {
							pName = langutils.GetNodeText(left, src)
						}
						right := child.ChildByFieldName("right")
						if right != nil {
							pDefault = langutils.GetNodeText(right, src)
						}
						param[string(symodels.ParamIsOptional)] = true
					case "object_pattern", "array_pattern":
						pName = text
						param[string(symodels.ParamIsDestructured)] = true
					default:
						pName = text
					}

					if pName == "" {
						continue
					}
					param[string(symodels.ParamName)] = pName
					if pType != "" {
						param[string(symodels.ParamType)] = pType
						param[string(symodels.ParamTypeNormalized)] = normalizeTSTypeString(pType)
					}
					if pDefault != "" {
						param[string(symodels.ParamDefault)] = pDefault
					}
					param[string(symodels.ParamIndex)] = pIndex
					pIndex++
					params = append(params, param)
				}
			} else if name == "param.name" && !hasParamsNode {
				params = append(params, map[string]interface{}{
					string(symodels.ParamName):  langutils.GetNodeText(&c.Node, src),
					string(symodels.ParamIndex): pIndex,
				})
				pIndex++
			} else if name == "call.name" {
				nm := langutils.GetNodeText(&c.Node, src)
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.TypeScript)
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

func (p *TypeScriptLanguageParser) analyzeClassInfos(root *treesitter.Node, src []byte) []map[string]interface{} {
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *treesitter.Node
		isInterface := false
		isEnum := false
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "class.def" {
				def = &c.Node
			} else if name == "interface.def" {
				def = &c.Node
				isInterface = true
			} else if name == "enum.def" {
				def = &c.Node
				isEnum = true
			} else if name == "class.name" {
				info[string(symodels.ClassName)] = langutils.GetNodeText(&c.Node, src)
			}
		}
		if def != nil {
			info[string(symodels.ClassStart)] = int(def.StartPosition().Row) + 1
			info[string(symodels.ClassEnd)] = int(def.EndPosition().Row) + 1
			if isInterface {
				info[string(symodels.ClassIsInterface)] = true
			}
			if isEnum {
				info[string(symodels.ClassIsEnum)] = true
			}
			info[string(symodels.ClassUniqID)] = langutils.GenerateClassID(info)
			res = append(res, info)
		}
	}
	return res
}

func (p *TypeScriptLanguageParser) analyzeVariableInfos(root *treesitter.Node, src []byte) []map[string]interface{} {
	if p.varQ == nil {
		return nil
	}
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.varQ, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		var nameNode *treesitter.Node
		var declNode *treesitter.Node
		for _, c := range match.Captures {
			cname := p.varQ.CaptureNames()[c.Index]
			if cname == "name" {
				n := c.Node
				nameNode = &n
			}
			if cname == "decl" {
				n := c.Node
				declNode = &n
			}
		}
		if declNode != nil {
			s := declNode.StartPosition()
			e := declNode.EndPosition()
			info := map[string]interface{}{}
			if nameNode != nil {
				info[string(symodels.VarName)] = langutils.GetNodeText(nameNode, src)
			}
			info[string(symodels.VarNameType)] = declNode.Kind()
			info[string(symodels.VarStart)] = int(s.Row) + 1
			info[string(symodels.VarEnd)] = int(e.Row) + 1
			res = append(res, info)
		}
	}
	return res
}

func (p *TypeScriptLanguageParser) analyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	var imports []string
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "import.def" || name == "import.path" {
				// 有些 query 可能直接 capture path string
				// 这里简单收集所有相关文本，交给 CleanImports 处理
				txt := langutils.GetNodeText(&c.Node, src)
				// 去除引号
				txt = strings.Trim(txt, "\"'`")
				imports = append(imports, txt)
			}
		}
	}
	deps[string(symodels.DepsImports)] = langutils.CleanImports(imports)
	return deps
}

// analyzeGlobalCodeCalls analyzes calls in global scope
func (p *TypeScriptLanguageParser) analyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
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
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.TypeScript)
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

func (p *TypeScriptLanguageParser) isInsideFunctionOrClass(node *treesitter.Node) bool {
	curr := node.Parent()
	for curr != nil {
		t := curr.Kind()
		if t == "function_declaration" ||
			t == "method_definition" ||
			t == "class_declaration" ||
			t == "arrow_function" ||
			t == "function_expression" ||
			t == "interface_declaration" {
			return true
		}
		curr = curr.Parent()
	}
	return false
}
