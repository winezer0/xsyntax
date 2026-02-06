package parse_ts

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"strings"
)

func (p *TypeScriptLanguageParser) analyzeMethodInfos(root *treesitter.Node, src []byte, path string) []symodels.MethodInfo {
	var methods []symodels.MethodInfo
	var calls []symodels.CalleeInfo

	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := symodels.MethodInfo{}
		var def *treesitter.Node
		var params []symodels.ParamInfo
		var pIndex int
		var hasParamsNode bool
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "function.def" || name == "method.def" || name == "constructor.def" {
				def = &c.Node
				info.Start = int(c.Node.StartPosition().Row) + 1
				info.End = int(c.Node.EndPosition().Row) + 1
			} else if name == "function.name" || name == "method.name" || name == "constructor.name" {
				info.Name = langutils.GetNodeText(&c.Node, src)
			} else if name == "method.return_type" {
				rt := langutils.GetNodeText(&c.Node, src)
				rt = strings.TrimPrefix(rt, ":")
				rt = strings.TrimSpace(rt)
				if rt != "" {
					info.Returns = []symodels.ReturnInfo{{Type: rt}}
				}
			} else if name == "function.params" {
				hasParamsNode = true
				pNode := c.Node
				for i := 0; i < int(pNode.ChildCount()); i++ {
					child := pNode.Child(uint(i))
					text := langutils.GetNodeText(child, src)
					if text == "(" || text == ")" || text == "," {
						continue
					}

					param := symodels.ParamInfo{}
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
						param.IsOptional = kind == "optional_parameter"
					case "rest_parameter":
						pattern := child.ChildByFieldName("pattern")
						if pattern != nil {
							pName = langutils.GetNodeText(pattern, src)
						}
						typeNode := child.ChildByFieldName("type")
						if typeNode != nil {
							pType = langutils.GetNodeText(typeNode, src)
						}
						param.IsRest = true
					case "assignment_pattern":
						left := child.ChildByFieldName("left")
						if left != nil {
							pName = langutils.GetNodeText(left, src)
						}
						right := child.ChildByFieldName("right")
						if right != nil {
							pDefault = langutils.GetNodeText(right, src)
						}
						param.IsOptional = true
					case "object_pattern", "array_pattern":
						pName = text
						param.IsDestructured = true
					default:
						pName = text
					}

					if pName == "" {
						continue
					}
					param.Name = pName
					if pType != "" {
						param.Type = pType
						param.TypeNormalized = normalizeTSTypeString(pType)
					}
					if pDefault != "" {
						param.Default = pDefault
					}
					param.Index = pIndex
					pIndex++
					params = append(params, param)
				}
			} else if name == "param.name" && !hasParamsNode {
				params = append(params, symodels.ParamInfo{
					Name:  langutils.GetNodeText(&c.Node, src),
					Index: pIndex,
				})
				pIndex++
			} else if name == "call.name" {
				nm := langutils.GetNodeText(&c.Node, src)
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.TypeScript)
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
