package parse_py

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterpy "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

type PythonLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
}

func NewPythonLanguageParser() *PythonLanguageParser {
	lang := treesitter.NewLanguage(treesitterpy.Language())
	q, err := treesitter.NewQuery(lang, queries.PyQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.PyQueryLight)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile Py queries: %v", err))
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.PyGlobalCalls)
	if err != nil {
		panic(fmt.Sprintf("Failed to compile Py global call queries: %v", err))
	}
	return &PythonLanguageParser{language: lang, query: q, globalQ: gq}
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
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *treesitter.Node
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "function.def" {
				def = &c.Node
				info[string(symodels.MethodStart)] = int(c.Node.StartPosition().Row) + 1
				info[string(symodels.MethodEnd)] = int(c.Node.EndPosition().Row) + 1
			}
			if name == "function.name" {
				info[string(symodels.MethodName)] = langutils.GetNodeText(&c.Node, src)
			}
			if name == "call.name" {
				nm := langutils.GetNodeText(&c.Node, src)
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.Python)
				arr, _ := info[string(symodels.MethodCalled)].([]map[string]interface{})
				arr = append(arr, map[string]interface{}{string(symodels.CallName): nm, string(symodels.CallFuncName): fname, string(symodels.CallReceiver): recv, string(symodels.CallKindKey): kind})
				info[string(symodels.MethodCalled)] = arr
			}
		}
		if def != nil {
			info[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(info)
			res = append(res, info)
		}
	}
	return res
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
			}
			if name == "class.name" {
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
	// assignment: name = value
	qAssign, err := treesitter.NewQuery(p.language, `(assignment left: (identifier) @name right: (_) @value) @decl`)
	if err == nil {
		m := cur.Matches(qAssign, root, src)
		for match := m.Next(); match != nil; match = m.Next() {
			var nameNode *treesitter.Node
			var declNode *treesitter.Node
			for _, c := range match.Captures {
				cname := qAssign.CaptureNames()[c.Index]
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
				info[string(symodels.VarNameType)] = "assignment"
				info[string(symodels.VarStart)] = int(s.Row) + 1
				info[string(symodels.VarEnd)] = int(e.Row) + 1
				res = append(res, info)
			}
		}
		qAssign.Close()
	}
	// parameters inside function definitions
	qParams, err2 := treesitter.NewQuery(p.language, `
        (function_definition parameters: (parameters (identifier) @pname) @plist)
        (function_definition parameters: (parameters (typed_parameter name: (identifier) @pname)) @plist)
        (function_definition parameters: (parameters (default_parameter name: (identifier) @pname)) @plist)
    `)
	if err2 == nil {
		m := cur.Matches(qParams, root, src)
		for match := m.Next(); match != nil; match = m.Next() {
			var pname *treesitter.Node
			var plist *treesitter.Node
			for _, c := range match.Captures {
				cname := qParams.CaptureNames()[c.Index]
				if cname == "pname" {
					n := c.Node
					pname = &n
				}
				if cname == "plist" {
					n := c.Node
					plist = &n
				}
			}
			if plist != nil {
				s := plist.StartPosition()
				e := plist.EndPosition()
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
