package parse_py

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *PythonLanguageParser) analyzeMethodInfos(root *treesitter.Node, src []byte, path string) []symodels.MethodInfo {
	var methods []symodels.MethodInfo
	var calls []symodels.CalleeInfo

	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := symodels.MethodInfo{}
		var def *treesitter.Node
		var params []symodels.ParamInfo
		var paramIndex int

		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			// fmt.Printf("DEBUG Method: Capture %s: %s\n", name, langutils.GetNodeText(&c.Node, src))
			if name == "function.def" {
				def = &c.Node
				info.Start = int(c.Node.StartPosition().Row) + 1
				info.End = int(c.Node.EndPosition().Row) + 1

				// Try to extract return type manually
				for i := 0; i < int(c.Node.ChildCount()); i++ {
					child := c.Node.Child(uint(i))
					// Look for return type annotation. Usually follows "->"
					if child.Kind() == "->" {
						// The next sibling should be the return type
						next := child.NextSibling()
						if next != nil {
							returnType := langutils.GetNodeText(next, src)
							if returnType != "" {
								info.Returns = []symodels.ReturnInfo{{Type: returnType}}
							}
						}
					}
				}
			} else if name == "function.name" {
				info.Name = langutils.GetNodeText(&c.Node, src)
			} else if name == "method.return_type" {
				returnType := langutils.GetNodeText(&c.Node, src)
				if returnType != "" {
					info.Returns = []symodels.ReturnInfo{{Type: returnType}}
				}
			} else if name == "function.params" {
				// Parse parameters manually from the parameters node
				pNode := c.Node
				for i := 0; i < int(pNode.ChildCount()); i++ {
					child := pNode.Child(uint(i))
					// We want to extract parameter names.
					// Possible children: identifier, typed_parameter, default_parameter, typed_default_parameter, etc.
					// All of them have a 'name' field which is the identifier, except simple identifier which is itself.
					param := symodels.ParamInfo{}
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
						param.Name = pName
						param.Type = pType
						param.Default = pDefault
						param.Index = paramIndex
						param.IsVariadic = isVariadic
						param.IsKwVariadic = isKwVariadic
						paramIndex++
						params = append(params, param)
					}
				}
			} else if name == "param.name" {
				// Legacy support if query still uses it
				pName := langutils.GetNodeText(&c.Node, src)
				if pName != "" && pName != "self" {
					params = append(params, symodels.ParamInfo{
						Name:  pName,
						Index: paramIndex,
					})
					paramIndex++
				}
			} else if name == "call.name" {
				nm := langutils.GetNodeText(&c.Node, src)
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.Python)
				callInfo := symodels.CalleeInfo{
					Name:      nm,
					FuncName:  fname,
					Receiver:  recv,
					CallKind:  kind,
					StartLine: int(c.Node.StartPosition().Row) + 1,
					EndLine:   int(c.Node.EndPosition().Row) + 1,
				}
				calls = append(calls, callInfo)
			}
		}
		if def != nil {
			if len(params) > 0 {
				info.Params = params
			}
			info.UniqId = langutils.GenMethodID(path, info.Name, info.Start)
			methods = append(methods, info)
		}
	}

	// Assign calls to methods
	for _, call := range calls {
		cStart := call.StartLine
		bestIndex := -1
		bestLen := 1000000000

		for i := range methods {
			mStart := methods[i].Start
			mEnd := methods[i].End
			if cStart >= mStart && cStart <= mEnd {
				mLen := mEnd - mStart
				if mLen < bestLen {
					bestLen = mLen
					bestIndex = i
				}
			}
		}

		if bestIndex >= 0 {
			methods[bestIndex].CalledMethods = append(methods[bestIndex].CalledMethods, call)
		}
	}

	return methods
}
