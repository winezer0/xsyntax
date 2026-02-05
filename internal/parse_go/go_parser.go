package parse_go

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langutils"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesittergo "github.com/tree-sitter/tree-sitter-go/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

// GoLanguageParser Go语言解析器
// 中文注释：用于解析Go文件的函数/方法、类(结构体)、变量与调用关系
type GoLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
}

// NewGoLanguageParser 创建Go语言解析器
func NewGoLanguageParser() *GoLanguageParser {
	lang := treesitter.NewLanguage(treesittergo.Language())
	q, err := treesitter.NewQuery(lang, queries.GoQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.GoQueryLight)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile Go queries: %v", err))
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.GoGlobalCalls)
	if err != nil {
		panic(fmt.Sprintf("Failed to compile Go global call queries: %v", err))
	}
	return &GoLanguageParser{language: lang, query: q, globalQ: gq}
}

// GetLanguage 获取语言对象
func (p *GoLanguageParser) GetLanguage() *treesitter.Language { return p.language }

// GetFileExtensions 获取文件扩展名列表
func (p *GoLanguageParser) GetFileExtensions() []string { return []string{".go"} }

// ParseContent 解析文件
func (p *GoLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	parser := treesitter.NewParser()
	parser.SetLanguage(p.language)
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse Go file: %s", path)
	}
	defer tree.Close()

	root := tree.RootNode()

	deps := p.AnalyzeDependentInfos(root, content)
	methods := p.AnalyzeMethodInfos(root, content, deps)
	if globalCalls := p.AnalyzeGlobalCodeCalls(root, content); globalCalls != nil {
		methods = append(methods, globalCalls)
	}
	langutils.RewriteMethodIDs(path, methods)
	classes := p.AnalyzeClassInfos(root, content, deps)
	vars := p.AnalyzeVariableInfos(root, content, deps)

	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.Go,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}

// AnalyzeMethodInfos 分析方法信息
func (p *GoLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			n := capture.Node
			names := p.query.CaptureNames()
			cname := names[capture.Index]
			if cname != "function.def" && cname != "method.def" {
				continue
			}
			info := map[string]interface{}{}

			if name := langutils.GetChildByFieldName(&n, "name"); name != nil {
				info[string(symodels.MethodName)] = langutils.GetNodeText(name, src)
			}

			s := n.StartPosition()
			e := n.EndPosition()
			info[string(symodels.MethodStart)] = int(s.Row) + 1
			info[string(symodels.MethodEnd)] = int(e.Row) + 1

			// 参数
			if params := langutils.GetChildByFieldName(&n, "parameters"); params != nil {
				info[string(symodels.MethodParams)] = parseGoParams(params, src)
			}

			// 接收者/所属类型
			if recv := langutils.GetChildByFieldName(&n, "receiver"); recv != nil {
				info[string(symodels.MethodReceiver)] = langutils.GetNodeText(recv, src)
			}

			// 调用关系
			info[string(symodels.MethodCalled)] = p.analyzeCalls(&n, src)
			info[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(info)
			res = append(res, info)
		}
	}
	return res
}

// AnalyzeClassInfos 结构体视为类
func (p *GoLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			n := capture.Node
			names := p.query.CaptureNames()
			cname := names[capture.Index]
			if cname != "struct.name" {
				continue
			}
			s := n.StartPosition()
			e := n.EndPosition()
			info := map[string]interface{}{}
			info[string(symodels.ClassName)] = langutils.GetNodeText(&n, src) // This might be wrong, n is type_spec, we want name
			// Fix: n is likely the captured node. The query captures `name` as @name and `struct` as @struct.
			// But here we are iterating captures.
			// Let's adjust to capture name specifically.

			// Re-evaluating query strategy:
			// The original code was:
			// for _, c := range m.Captures { n := c.Node; ... info[ClassName] = getNodeText(n, src) }
			// The query was `(type_spec name: (type_identifier) @name type: (struct_type) @struct)`
			// This captures both name and struct body. We probably only want the type_spec or just the name for the class info?
			// Usually ClassInfo represents the whole class definition.

			// Let's check capture name
			captureName := p.query.CaptureNames()[capture.Index]
			if captureName == "name" {
				// We found the name, but we need the parent type_spec for start/end?
				// Or we can just use the name node for name, and parent for range.
				parent := n.Parent()
				if parent != nil {
					info[string(symodels.ClassName)] = langutils.GetNodeText(&n, src)
					s = parent.StartPosition()
					e = parent.EndPosition()
					info[string(symodels.ClassStart)] = int(s.Row) + 1
					info[string(symodels.ClassEnd)] = int(e.Row) + 1
					info[string(symodels.ClassUniqID)] = langutils.GenerateClassID(info)
					res = append(res, info)
				}
			}
		}
	}
	return res
}

// AnalyzeVariableInfos 变量信息
func (p *GoLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	// 1) 捕获 var/const 声明中的标识符
	qVars, err := treesitter.NewQuery(p.language, `(var_declaration (var_spec name: (identifier) @name) @decl)
        (const_declaration (const_spec name: (identifier) @name) @decl)`)
	if err == nil {
		matches := cursor.Matches(qVars, root, src)
		for match := matches.Next(); match != nil; match = matches.Next() {
			var nameNode *treesitter.Node
			var declNode *treesitter.Node
			for _, c := range match.Captures {
				cname := qVars.CaptureNames()[c.Index]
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
		qVars.Close()
	}

	// 2) 捕获函数参数作为变量
	qParams, err2 := treesitter.NewQuery(p.language, `(function_declaration parameters: (parameter_list (parameter_declaration name: (identifier) @pname) @p) @plist)
        (method_declaration parameters: (parameter_list (parameter_declaration name: (identifier) @pname) @p) @plist)`)
	if err2 == nil {
		matches := cursor.Matches(qParams, root, src)
		for match := matches.Next(); match != nil; match = matches.Next() {
			var pname *treesitter.Node
			var pnode *treesitter.Node
			for _, c := range match.Captures {
				cname := qParams.CaptureNames()[c.Index]
				if cname == "pname" {
					n := c.Node
					pname = &n
				}
				if cname == "p" {
					n := c.Node
					pnode = &n
				}
			}
			if pnode != nil {
				s := pnode.StartPosition()
				e := pnode.EndPosition()
				info := map[string]interface{}{}
				if pname != nil {
					info[string(symodels.VarName)] = langutils.GetNodeText(pname, src)
				}
				info[string(symodels.VarNameType)] = "parameter"
				info[string(symodels.VarStart)] = int(s.Row) + 1
				info[string(symodels.VarEnd)] = int(e.Row) + 1
				res = append(res, info)
			}
		}
		qParams.Close()
	}
	return res
}

// AnalyzeDependentInfos 依赖信息（imports）
func (p *GoLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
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

// analyzeGoCalls 解析调用表达式
func (p *GoLanguageParser) analyzeCalls(scope *treesitter.Node, src []byte) []map[string]interface{} {
	var calls []map[string]interface{}
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	// Local query for call expressions
	q, err := treesitter.NewQuery(p.language, `(call_expression function: (_) @name) @call`)
	if err != nil {
		return nil
	}
	defer q.Close()
	matches := cursor.Matches(q, scope, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		var nameNode *treesitter.Node
		var callNode *treesitter.Node
		for _, capture := range match.Captures {
			cname := q.CaptureNames()[capture.Index]
			if cname == "name" {
				n := capture.Node
				nameNode = &n
			}
			if cname == "call" {
				n := capture.Node
				callNode = &n
			}
		}
		if callNode != nil && nameNode != nil {
			s := callNode.StartPosition()
			e := callNode.EndPosition()
			nm := langutils.GetNodeText(nameNode, src)
			recv, fname, kind := langutils.NormalizeCallName(nm, symodels.Go)
			calls = append(calls, map[string]interface{}{
				string(symodels.CallName):     nm,
				string(symodels.CallFuncName): fname,
				string(symodels.CallReceiver): recv,
				string(symodels.CallKindKey):  kind,
				string(symodels.CallStart):    int(s.Row) + 1,
				string(symodels.CallEnd):      int(e.Row) + 1,
			})
		}
	}
	return calls
}

// AnalyzeGlobalCodeCalls 分析全局代码调用 (Top-level variable initialization)
func (p *GoLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	var calls []map[string]interface{}

	// Query for calls in var/const declarations at source_file level
	// We want to capture calls that are children of var_spec/const_spec which are children of var_declaration/const_declaration which are children of source_file
	// Or simply search for all calls and filter by parent type.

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
			if !p.isInsideFunction(callNode) {
				calls = append(calls, map[string]interface{}{
					string(symodels.CallName):  langutils.GetNodeText(nameNode, sourceCode),
					string(symodels.CallStart): int(callNode.StartPosition().Row) + 1,
					string(symodels.CallEnd):   int(callNode.EndPosition().Row) + 1,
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

func (p *GoLanguageParser) isInsideFunction(node *treesitter.Node) bool {
	curr := node.Parent()
	for curr != nil {
		t := curr.Kind()
		if t == "function_declaration" || t == "method_declaration" || t == "func_literal" {
			return true
		}
		curr = curr.Parent()
	}
	return false
}
