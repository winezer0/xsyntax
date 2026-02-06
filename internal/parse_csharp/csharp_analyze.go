package parse_csharp

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

type tempCallInfo struct {
	Info  symodels.CalleeInfo
	Start int
	End   int
}

func (p *CSharpLanguageParser) analyzeAll(root *treesitter.Node, src []byte, path string) ([]symodels.MethodInfo, []symodels.ClassInfo, []tempCallInfo, []symodels.VariableInfo) {
	var methods []symodels.MethodInfo
	var classes []symodels.ClassInfo
	var calls []tempCallInfo
	var vars []symodels.VariableInfo

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		var methodInfo symodels.MethodInfo
		var classInfo symodels.ClassInfo
		var varInfo symodels.VariableInfo
		var methodSeen bool
		var classSeen bool
		var varSeen bool

		var pNames []string
		var pTypes []string
		var methodDefNode *treesitter.Node
		var classDefNode *treesitter.Node
		var varDefNode *treesitter.Node
		classType := ""

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			node := capture.Node

			switch cname {
			case "method.def":
				methodSeen = true
				methodDefNode = &node
				methodInfo.MethodType = string(symodels.MethodTypeGeneral)
			case "constructor.def":
				methodSeen = true
				methodDefNode = &node
				methodInfo.MethodType = string(symodels.MethodTypeConstruct)
			case "method.name", "constructor.name":
				methodSeen = true
				methodInfo.Name = langutils.GetNodeText(&node, src)
			case "param.name":
				pNames = append(pNames, langutils.GetNodeText(&node, src))
			case "param.type":
				pTypes = append(pTypes, langutils.GetNodeText(&node, src))

			case "class.def", "interface.def", "struct.def", "enum.def":
				classSeen = true
				classDefNode = &node
				classType = cname
			case "class.name", "interface.name", "struct.name", "enum.name":
				classSeen = true
				classInfo.Name = langutils.GetNodeText(&node, src)

			case "field.def", "property.def":
				varSeen = true
				varDefNode = &node
				if cname == "field.def" {
					varInfo.FullText = string(symodels.VarCategoryField)
				} else {
					varInfo.FullText = string(symodels.VarCategoryProperty)
				}
			case "field.name", "property.name":
				varSeen = true
				varInfo.Name = langutils.GetNodeText(&node, src)
			case "field.type", "property.type":
				varSeen = true
				varInfo.ValueType = langutils.GetNodeText(&node, src)

			case "call.name":
				callName := langutils.GetNodeText(&node, src)
				full := callName
				if parent := node.Parent(); parent != nil && parent.Kind() == "member_access_expression" {
					if recvNode := langutils.GetChildByFieldName(parent, "expression"); recvNode != nil {
						recvText := langutils.GetNodeText(recvNode, src)
						if recvText != "" {
							full = recvText + "." + callName
						}
					}
				}
				recv, fname, kind := langutils.NormalizeCallName(full, symodels.CSharp)
				start := int(node.StartPosition().Row) + 1
				end := int(node.EndPosition().Row) + 1
				callInfo := symodels.CalleeInfo{
					Name:      full,
					FuncName:  fname,
					Receiver:  recv,
					CallKind:  kind,
					StartLine: start,
					EndLine:   end,
				}
				calls = append(calls, tempCallInfo{Info: callInfo, Start: start, End: end})
			}
		}

		if methodDefNode != nil && methodSeen {
			s := methodDefNode.StartPosition()
			e := methodDefNode.EndPosition()
			methodInfo.Start = int(s.Row) + 1
			methodInfo.End = int(e.Row) + 1

			if ret := langutils.GetChildByFieldName(methodDefNode, "type"); ret != nil {
				retText := langutils.GetNodeText(ret, src)
				if retText != "" {
					methodInfo.Returns = []symodels.ReturnInfo{{Type: retText}}
				}
			}

			if len(pNames) > 0 || len(pTypes) > 0 {
				maxLen := len(pNames)
				if len(pTypes) > maxLen {
					maxLen = len(pTypes)
				}
				var params []symodels.ParamInfo
				for i := 0; i < maxLen; i++ {
					var nval, tval string
					if i < len(pNames) {
						nval = pNames[i]
					}
					if i < len(pTypes) {
						tval = pTypes[i]
					}
					if nval == "" && tval == "" {
						continue
					}
					params = append(params, symodels.ParamInfo{
						Name:  nval,
						Type:  tval,
						Index: i,
					})
				}
				if len(params) > 0 {
					methodInfo.Params = params
				}
			}
			methodInfo.CalledMethods = []symodels.CalleeInfo{}
			methodInfo.UniqId = langutils.GenMethodID(path, methodInfo.Name, methodInfo.Start)
			methods = append(methods, methodInfo)
		}

		if classDefNode != nil && classSeen {
			s := classDefNode.StartPosition()
			e := classDefNode.EndPosition()
			classInfo.Start = int(s.Row) + 1
			classInfo.End = int(e.Row) + 1
			ns := normalizeCSharpNamespace(findCSharpNamespace(classDefNode, src))
			classInfo.Pkg = ns
			if ns != "" && classInfo.Name != "" {
				classInfo.FullName = ns + "." + classInfo.Name
			} else {
				classInfo.FullName = classInfo.Name
			}
			if classType == "interface.def" {
				classInfo.IsInterface = true
			}
			if classType == "enum.def" {
				classInfo.IsEnum = true
			}
			if classInfo.Name != "" {
				classInfo.UniqID = langutils.GenClassID(path, classInfo.Name, classInfo.Start)
			}
			classes = append(classes, classInfo)
		}

		if varDefNode != nil && varSeen {
			s := varDefNode.StartPosition()
			e := varDefNode.EndPosition()
			varInfo.Start = int(s.Row) + 1
			varInfo.End = int(e.Row) + 1
			vars = append(vars, varInfo)
		}
	}

	return methods, classes, calls, vars
}
