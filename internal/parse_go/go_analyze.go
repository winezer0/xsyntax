package parse_go

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"strings"
)

type tempCallInfo struct {
	Data  map[string]interface{}
	Start int
	End   int
}

func (p *GoLanguageParser) analyzeAll(root *treesitter.Node, src []byte) ([]map[string]interface{}, []map[string]interface{}, []tempCallInfo, []map[string]interface{}) {
	var methods []map[string]interface{}
	var classes []map[string]interface{}
	var calls []tempCallInfo
	var vars []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, root, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		captures := make(map[string]*treesitter.Node)
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			n := c.Node
			captures[name] = &n
		}

		// Method / Function
		if node, ok := captures["function.def"]; ok {
			methods = append(methods, p.extractMethod(node, src, captures, false))
		} else if node, ok := captures["method.def"]; ok {
			methods = append(methods, p.extractMethod(node, src, captures, true))
		}

		// Struct (Type definition)
		if node, ok := captures["struct.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures))
		}

		// Calls
		if node, ok := captures["call.name"]; ok {
			// node is the identifier (function name)
			// we need call expression range
			callExpr := node.Parent()
			if callExpr == nil {
				callExpr = node
			}

			nm := langutils.GetNodeText(node, src)
			recv, fname, kind := langutils.NormalizeCallName(nm, symodels.Go)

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
		}

		// Vars
		if node, ok := captures["var.def"]; ok {
			vars = append(vars, p.extractVar(node, src, captures, "var"))
		} else if node, ok := captures["const.def"]; ok {
			vars = append(vars, p.extractVar(node, src, captures, "const"))
		}
	}

	return methods, classes, calls, vars
}

func (p *GoLanguageParser) extractMethod(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, isMethod bool) map[string]interface{} {
	info := map[string]interface{}{}

	if n, ok := captures["function.name"]; ok {
		info[string(symodels.MethodName)] = langutils.GetNodeText(n, src)
	} else if n, ok := captures["method.name"]; ok {
		info[string(symodels.MethodName)] = langutils.GetNodeText(n, src)
	}

	info[string(symodels.MethodStart)] = int(node.StartPosition().Row) + 1
	info[string(symodels.MethodEnd)] = int(node.EndPosition().Row) + 1

	if params := langutils.GetChildByFieldName(node, "parameters"); params != nil {
		info[string(symodels.MethodParams)] = parseGoParams(params, src)
	}

	if isMethod {
		info[string(symodels.MethodType)] = string(symodels.MethodTypeClass) // Or general? Usually method.
		// Receiver
		// The query doesn't explicitly capture receiver node in captures map (unless we add it)
		// But we can traverse.
		// In Go tree-sitter: method_declaration has field `receiver`
		if recv := langutils.GetChildByFieldName(node, "receiver"); recv != nil {
			recvText := langutils.GetNodeText(recv, src)
			info[string(symodels.MethodReceiver)] = recvText

			// Extract struct name from receiver
			// Receiver is usually (r *Type) or (Type) or (*Type)
			// We want "Type"
			// Simple heuristic: remove parens, remove variable name if present, remove *
			// Better: parse children of receiver (parameter_list -> parameter_declaration -> type)
			// parameter_declaration has name and type.
			// Let's traverse down.
			// receiver -> parameter_list -> parameter_declaration
			paramList := recv // receiver node IS a parameter_list in grammar? No, receiver field IS a parameter_list
			if paramList.ChildCount() > 0 {
				// Usually ( param_decl ) - so child 1? Or just find parameter_declaration
				// ( parameter_list ( parameter_declaration ... ) )
				// wait, GetChildByFieldName(node, "receiver") returns the parameter_list node.
				// We iterate children to find parameter_declaration
				var paramDecl *treesitter.Node
				for i := 0; i < int(paramList.ChildCount()); i++ {
					child := paramList.Child(uint(i))
					if child.Kind() == "parameter_declaration" {
						paramDecl = child
						break
					}
				}

				if paramDecl != nil {
					// type field
					typeNode := langutils.GetChildByFieldName(paramDecl, "type")
					if typeNode != nil {
						typeName := langutils.GetNodeText(typeNode, src)
						// Handle pointer: *TypeName -> TypeName
						typeName = strings.TrimPrefix(typeName, "*")
						// Handle formatting/spaces
						typeName = strings.TrimSpace(typeName)
						info[string(symodels.MethodClass)] = typeName
					}
				}
			}
		}
	} else {
		info[string(symodels.MethodType)] = string(symodels.MethodTypeGeneral)
	}

	info[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(info)
	return info
}

func (p *GoLanguageParser) extractClass(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node) map[string]interface{} {
	info := map[string]interface{}{}

	// node is type_declaration? Or type_spec?
	// Query: ((type_declaration (type_spec name: (type_identifier) @struct.name type: (struct_type) @struct.type)) @struct.def)
	// node is type_declaration (@struct.def)
	// We want the name.

	if n, ok := captures["struct.name"]; ok {
		info[string(symodels.ClassName)] = langutils.GetNodeText(n, src)
	}

	info[string(symodels.ClassStart)] = int(node.StartPosition().Row) + 1
	info[string(symodels.ClassEnd)] = int(node.EndPosition().Row) + 1
	info[string(symodels.ClassUniqID)] = langutils.GenerateClassID(info)

	return info
}

func (p *GoLanguageParser) extractVar(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, kind string) map[string]interface{} {
	info := map[string]interface{}{}

	if n, ok := captures[kind+".name"]; ok {
		info[string(symodels.VarName)] = langutils.GetNodeText(n, src)
	}

	if n, ok := captures[kind+".type"]; ok {
		info[string(symodels.VarType)] = langutils.GetNodeText(n, src)
	}

	info[string(symodels.VarStart)] = int(node.StartPosition().Row) + 1
	info[string(symodels.VarEnd)] = int(node.EndPosition().Row) + 1
	info[string(symodels.VarNameType)] = kind

	if kind == "const" {
		info[string(symodels.VarCategory)] = string(symodels.VarCategoryConstant)
	}

	// Check first char of name for Public/Private
	if name, ok := info[string(symodels.VarName)].(string); ok && len(name) > 0 {
		first := name[0]
		if first >= 'A' && first <= 'Z' {
			info[string(symodels.VarIsPublic)] = true
		}
	}

	return info
}

func (p *GoLanguageParser) linkCallsToMethods(methods []map[string]interface{}, calls []tempCallInfo) {
	for _, call := range calls {
		var bestMethod map[string]interface{}
		var maxStart int = -1

		for _, method := range methods {
			mStart := method[string(symodels.MethodStart)].(int)
			mEnd := method[string(symodels.MethodEnd)].(int)

			if mStart <= call.Start && mEnd >= call.End {
				if mStart > maxStart {
					maxStart = mStart
					bestMethod = method
				}
			}
		}

		if bestMethod != nil {
			arr, _ := bestMethod[string(symodels.MethodCalledMethods)].([]map[string]interface{})
			arr = append(arr, call.Data)
			bestMethod[string(symodels.MethodCalledMethods)] = arr
		}
	}
}

func (p *GoLanguageParser) linkMethodsToClasses(classes []map[string]interface{}, methods []map[string]interface{}) {
	// Go linking is by name, not nesting
	// We extracted MethodClass from receiver

	classMap := make(map[string]map[string]interface{})
	for _, cls := range classes {
		name, _ := cls[string(symodels.ClassName)].(string)
		if name != "" {
			classMap[name] = cls
		}
	}

	for _, method := range methods {
		clsName, _ := method[string(symodels.MethodClass)].(string)
		if clsName != "" {
			if cls, ok := classMap[clsName]; ok {
				if mname, ok := method[string(symodels.MethodName)].(string); ok && mname != "" {
					method[string(symodels.MethodFullName)] = clsName + "." + mname
				}
				arr, _ := cls[string(symodels.ClassMethods)].([]map[string]interface{})
				arr = append(arr, method)
				cls[string(symodels.ClassMethods)] = arr
			}
		}
	}
}

func (p *GoLanguageParser) identifyGlobalCalls(root *treesitter.Node, methods []map[string]interface{}, calls []tempCallInfo) map[string]interface{} {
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

// analyzeDependentInfos 依赖信息（imports）
func (p *GoLanguageParser) analyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	var imports []string
	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			names := p.query.CaptureNames()
			if names[capture.Index] == "import.path" {
				imports = append(imports, langutils.GetNodeText(&capture.Node, src))
			}
		}
	}
	deps[string(symodels.DepsImports)] = langutils.CleanImports(imports)
	return deps
}

// parseGoParams 解析Go参数列表
func parseGoParams(node *treesitter.Node, src []byte) []map[string]interface{} {
	var ps []map[string]interface{}
	for i := 0; i < int(node.ChildCount()); i++ {
		ch := node.Child(uint(i))
		if ch.Kind() == "parameter_declaration" {
			nm := langutils.GetChildByFieldName(ch, "name")
			tp := langutils.GetChildByFieldName(ch, "type")
			p := map[string]interface{}{}
			if nm != nil {
				p[string(symodels.ParamName)] = langutils.GetNodeText(nm, src)
			}
			if tp != nil {
				p[string(symodels.ParamType)] = langutils.GetNodeText(tp, src)
			}
			ps = append(ps, p)
		}
	}
	return ps
}
