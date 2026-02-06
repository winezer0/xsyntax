package parse_py

import (
	"fmt"
	"strings"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterpy "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

type PythonLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
	assignQ  *treesitter.Query
	paramsQ  *treesitter.Query
}

func NewPythonLanguageParser() (*PythonLanguageParser, error) {
	lang := treesitter.NewLanguage(treesitterpy.Language())
	q, err := treesitter.NewQuery(lang, queries.PyQueryStrict)
	if err != nil {
		logging.Warnf("Failed to compile PyQueryStrict: %v", err)
		q, err = treesitter.NewQuery(lang, queries.PyQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile Py queries: %v", err)
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.PyGlobalCalls)
	if err != nil {
		return nil, fmt.Errorf("failed to compile Py global call queries: %v", err)
	}

	// Pre-compile assignment query
	// Try simplified query to debug
	// In Python grammar, it's 'annotated_assignment' but maybe tree-sitter-python version matters.
	// We will try separate queries or use simpler matching if compilation fails.
	assignQStr := `
        (assignment) @assignment
    `
	// Try adding annotated_assignment if valid
	// Some tree-sitter-python versions don't have annotated_assignment in this way?
	// Or it might be expression_statement around it?
	// Let's stick to simple assignment first if full fails.
	// Actually, let's try to query expression_statement which might contain assignment
	assignQStrFull := `
        (assignment) @assignment
        (annotated_assignment) @assignment
    `
	aq, err := treesitter.NewQuery(lang, assignQStrFull)
	if err != nil {
		// If full fails, try simpler one.
		// If annotated_assignment is invalid node type, we skip it.
		// It implies we might miss type annotated assignments unless we find another way.
		fmt.Printf("WARN: Failed to compile assignQ full: %v, trying simple assignment only\n", err)
		aq, err = treesitter.NewQuery(lang, assignQStr)
		if err != nil {
			fmt.Printf("WARN: Failed to compile assignQ simple: %v\n", err)
		}
	}

	// Pre-compile parameters query (for variable analysis)
	paramsQStr := `
        (function_definition parameters: (parameters) @plist)
    `
	pq, _ := treesitter.NewQuery(lang, paramsQStr)

	return &PythonLanguageParser{language: lang, query: q, globalQ: gq, assignQ: aq, paramsQ: pq}, nil
}

func (p *PythonLanguageParser) GetLanguage() *treesitter.Language { return p.language }
func (p *PythonLanguageParser) GetFileExtensions() []string       { return []string{".py"} }

func (p *PythonLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse: %s", path)
	}
	defer tree.Close()
	root := tree.RootNode()
	deps := p.AnalyzeDependentInfos(root, content)
	methods := p.AnalyzeMethodInfos(root, content, deps)
	langutils.RewriteMethodIDs(path, methods)
	if globalCalls := p.AnalyzeGlobalCodeCalls(root, content); globalCalls != nil {
		methods = append(methods, globalCalls)
	}
	langutils.RewriteMethodIDs(path, methods)
	classes := p.AnalyzeClassInfos(root, content, deps)
	vars := p.AnalyzeVariableInfos(root, content, deps)
	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.Python,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}

func (p *PythonLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var methods []map[string]interface{}
	var calls []map[string]interface{}

	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *treesitter.Node
		var params []string // Temporary storage for params in this match

		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			// fmt.Printf("DEBUG Method: Capture %s: %s\n", name, langutils.GetNodeText(&c.Node, src))
			fmt.Printf("DEBUG Method: Capture %s: %s\n", name, langutils.GetNodeText(&c.Node, src))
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
					var pName string
					if child.Kind() == "identifier" {
						pName = langutils.GetNodeText(child, src)
					} else {
						// Try to find 'name' field
						nameChild := child.ChildByFieldName("name")
						if nameChild != nil {
							pName = langutils.GetNodeText(nameChild, src)
						} else {
							// fallback for *args, **kwargs
							if child.Kind() == "list_splat_pattern" || child.Kind() == "dictionary_splat_pattern" {
								// child has unnamed child identifier?
								// usually structure is (list_splat_pattern (identifier))
								if child.ChildCount() > 0 {
									pName = langutils.GetNodeText(child.Child(0), src)
									// Prepend * or **
									if child.Kind() == "list_splat_pattern" {
										pName = "*" + pName
									} else {
										pName = "**" + pName
									}
								}
							}
						}
					}
					if pName != "" && pName != "self" { // filter self? maybe optional
						params = append(params, pName)
					}
				}
			} else if name == "param.name" {
				// Legacy support if query still uses it
				params = append(params, langutils.GetNodeText(&c.Node, src))
			} else if name == "call.name" {
				nm := langutils.GetNodeText(&c.Node, src)
				fmt.Printf("DEBUG Call: text='%s' kind='%s'\n", nm, c.Node.Kind())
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
				info[string(symodels.MethodParams)] = strings.Join(params, ", ")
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
			arr, _ := bestMethod[string(symodels.MethodCalled)].([]map[string]interface{})
			arr = append(arr, call)
			bestMethod[string(symodels.MethodCalled)] = arr
		}
	}

	return methods
}

func (p *PythonLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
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

func (p *PythonLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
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

func (p *PythonLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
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

// AnalyzeGlobalCodeCalls 分析全局代码调用
func (p *PythonLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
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
	methodInfo[string(symodels.MethodCalled)] = calls
	methodInfo[string(symodels.MethodStart)] = 1
	methodInfo[string(symodels.MethodEnd)] = int(rootNode.EndPosition().Row) + 1
	methodInfo[string(symodels.MethodUniqID)] = fmt.Sprintf("global_code_%d", len(calls))
	methodInfo[string(symodels.MethodVisibility)] = string(symodels.ModifierPublic)
	methodInfo[string(symodels.BlockTypeKey)] = string(symodels.BlockTypeTopLevel)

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
