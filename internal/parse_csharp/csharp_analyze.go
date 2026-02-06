package parse_csharp

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

type tempCallInfo struct {
	Data  map[string]interface{}
	Start int
	End   int
}

func (p *CSharpLanguageParser) analyzeAll(root *treesitter.Node, src []byte) ([]map[string]interface{}, []map[string]interface{}, []tempCallInfo, []map[string]interface{}) {
	var methods []map[string]interface{}
	var classes []map[string]interface{}
	var calls []tempCallInfo
	var vars []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		// Initialize temporary holders for potential captures
		var methodInfo map[string]interface{}
		var classInfo map[string]interface{}
		var varInfo map[string]interface{}

		// Method param tracking
		var pNames []string
		var pTypes []string
		var methodDefNode *treesitter.Node

		// Class tracking
		var classDefNode *treesitter.Node

		// Var tracking
		var varDefNode *treesitter.Node

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			node := capture.Node

			switch cname {
			// --- Methods ---
			case "method.def":
				if methodInfo == nil {
					methodInfo = make(map[string]interface{})
				}
				methodDefNode = &node
				methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeGeneral)
			case "constructor.def":
				if methodInfo == nil {
					methodInfo = make(map[string]interface{})
				}
				methodDefNode = &node
				methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeConstruct)
			case "method.name", "constructor.name":
				if methodInfo == nil {
					methodInfo = make(map[string]interface{})
				}
				methodInfo[string(symodels.MethodName)] = langutils.GetNodeText(&node, src)
			case "param.name":
				pNames = append(pNames, langutils.GetNodeText(&node, src))
			case "param.type":
				pTypes = append(pTypes, langutils.GetNodeText(&node, src))

			// --- Classes ---
			case "class.def", "interface.def", "struct.def", "enum.def":
				if classInfo == nil {
					classInfo = make(map[string]interface{})
				}
				classDefNode = &node
				classInfo[string(symodels.ClassType)] = cname
			case "class.name", "interface.name", "struct.name", "enum.name":
				if classInfo == nil {
					classInfo = make(map[string]interface{})
				}
				classInfo[string(symodels.ClassName)] = langutils.GetNodeText(&node, src)

			// --- Variables (Fields/Properties) ---
			case "field.def", "property.def":
				if varInfo == nil {
					varInfo = make(map[string]interface{})
				}
				varDefNode = &node
				if cname == "field.def" {
					varInfo[string(symodels.VarCategory)] = string(symodels.VarCategoryField)
				} else {
					varInfo[string(symodels.VarCategory)] = string(symodels.VarCategoryProperty)
				}
			case "field.name", "property.name":
				if varInfo == nil {
					varInfo = make(map[string]interface{})
				}
				varInfo[string(symodels.VarName)] = langutils.GetNodeText(&node, src)
			case "field.type", "property.type":
				if varInfo == nil {
					varInfo = make(map[string]interface{})
				}
				varInfo[string(symodels.VarType)] = langutils.GetNodeText(&node, src)

			// --- Calls ---
			case "call.name":
				callName := langutils.GetNodeText(&node, src)
				// Determine start/end from the invocation_expression if possible, or just the name node
				// The query usually captures the identifier as call.name.
				// We might want the parent invocation_expression for the full range, but the name range is often sufficient for line info.
				// However, for strict containment checks, the full expression range is better.
				// But our query captures 'name'. Let's use the name node for now.
				start := int(node.StartPosition().Row) + 1
				end := int(node.EndPosition().Row) + 1

				callData := map[string]interface{}{
					string(symodels.CallName):  callName,
					string(symodels.CallStart): start,
					string(symodels.CallEnd):   end,
				}
				calls = append(calls, tempCallInfo{Data: callData, Start: start, End: end})
			}
		}

		// Process collected Method Info
		if methodDefNode != nil && methodInfo != nil {
			s := methodDefNode.StartPosition()
			e := methodDefNode.EndPosition()
			methodInfo[string(symodels.MethodStart)] = int(s.Row) + 1
			methodInfo[string(symodels.MethodEnd)] = int(e.Row) + 1

			if ret := langutils.GetChildByFieldName(methodDefNode, "type"); ret != nil {
				methodInfo[string(symodels.MethodReturns)] = langutils.GetNodeText(ret, src)
			}

			if len(pNames) > 0 || len(pTypes) > 0 {
				maxLen := len(pNames)
				if len(pTypes) > maxLen {
					maxLen = len(pTypes)
				}
				var params []map[string]interface{}
				for i := 0; i < maxLen; i++ {
					var nval, tval string
					if i < len(pNames) {
						nval = pNames[i]
					}
					if i < len(pTypes) {
						tval = pTypes[i]
					}
					params = append(params, map[string]interface{}{
						string(symodels.ParamName): nval,
						string(symodels.ParamType): tval,
					})
				}
				methodInfo[string(symodels.MethodParams)] = params
			}
			// Calls will be linked later
			methodInfo[string(symodels.MethodCalledMethods)] = []map[string]interface{}{}
			methodInfo[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(methodInfo)
			methods = append(methods, methodInfo)
		}

		// Process collected Class Info
		if classDefNode != nil && classInfo != nil {
			s := classDefNode.StartPosition()
			e := classDefNode.EndPosition()
			classInfo[string(symodels.ClassStart)] = int(s.Row) + 1
			classInfo[string(symodels.ClassEnd)] = int(e.Row) + 1
			classes = append(classes, classInfo)
		}

		// Process collected Var Info
		if varDefNode != nil && varInfo != nil {
			s := varDefNode.StartPosition()
			e := varDefNode.EndPosition()
			varInfo[string(symodels.VarStart)] = int(s.Row) + 1
			varInfo[string(symodels.VarEnd)] = int(e.Row) + 1
			vars = append(vars, varInfo)
		}
	}

	return methods, classes, calls, vars
}

func (p *CSharpLanguageParser) linkCallsToMethods(methods []map[string]interface{}, calls []tempCallInfo) {
	for _, call := range calls {
		assigned := false
		// Find the smallest method range containing this call
		var bestMethod map[string]interface{}
		var minLen int = -1

		for _, method := range methods {
			mStart := method[string(symodels.MethodStart)].(int)
			mEnd := method[string(symodels.MethodEnd)].(int)

			if call.Start >= mStart && call.End <= mEnd {
				l := mEnd - mStart
				if minLen == -1 || l < minLen {
					minLen = l
					bestMethod = method
				}
			}
		}

		if bestMethod != nil {
			existingCalls := bestMethod[string(symodels.MethodCalledMethods)].([]map[string]interface{})
			bestMethod[string(symodels.MethodCalledMethods)] = append(existingCalls, call.Data)
			assigned = true
		}

		// If not assigned to any method, it might be a global/top-level call
		if !assigned {
			// We can mark it as global in the call data, or just leave it for identifyGlobalCalls to pick up
			call.Data[string(symodels.CallIsGlobal)] = true
		}
	}
}

func (p *CSharpLanguageParser) linkMethodsToClasses(classes []map[string]interface{}, methods []map[string]interface{}) {
	for _, method := range methods {
		mStart := method[string(symodels.MethodStart)].(int)
		mEnd := method[string(symodels.MethodEnd)].(int)

		var bestClass map[string]interface{}
		var minLen int = -1

		for _, class := range classes {
			cStart := class[string(symodels.ClassStart)].(int)
			cEnd := class[string(symodels.ClassEnd)].(int)
			if mStart >= cStart && mEnd <= cEnd {
				l := cEnd - cStart
				if minLen == -1 || l < minLen {
					minLen = l
					bestClass = class
				}
			}
		}

		if bestClass != nil {
			if className, ok := bestClass[string(symodels.ClassName)].(string); ok {
				method[string(symodels.MethodClass)] = className // Use struct_name for class name compatibility
				if mname, ok := method[string(symodels.MethodName)].(string); ok && mname != "" {
					method[string(symodels.MethodFullName)] = className + "." + mname
				}
			}
		}
	}
}

func (p *CSharpLanguageParser) identifyGlobalCalls(root *treesitter.Node, methods []map[string]interface{}, calls []tempCallInfo) map[string]interface{} {
	var globalCalls []map[string]interface{}

	for _, call := range calls {
		isContained := false
		for _, method := range methods {
			mStart := method[string(symodels.MethodStart)].(int)
			mEnd := method[string(symodels.MethodEnd)].(int)
			if call.Start >= mStart && call.End <= mEnd {
				isContained = true
				break
			}
		}
		if !isContained {
			globalCalls = append(globalCalls, call.Data)
		}
	}

	if len(globalCalls) > 0 {
		return map[string]interface{}{
			string(symodels.MethodName):          symodels.GlobalCodeName,
			string(symodels.MethodType):          symodels.MethodTypeGlobal,
			string(symodels.MethodStart):         1,
			string(symodels.MethodEnd):           int(root.EndPosition().Row) + 1,
			string(symodels.MethodCalledMethods): globalCalls,
			string(symodels.MethodModifiers):     []string{string(symodels.ModifierPublic)},
			string(symodels.MethodFullName):      symodels.GlobalCodeName,
		}
	}
	return nil
}
