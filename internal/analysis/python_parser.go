package analysis

import (
	"fmt"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tspy "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

type PythonLanguageParser struct {
	language *tree_sitter.Language
	query    *tree_sitter.Query
	globalQ  *tree_sitter.Query
}

func NewPythonLanguageParser() *PythonLanguageParser {
	lang := tree_sitter.NewLanguage(tspy.Language())
	q, err := tree_sitter.NewQuery(lang, queries.PyQueryStrict)
	if err != nil {
		q, err = tree_sitter.NewQuery(lang, queries.PyQueryLight)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile Py queries: %v", err))
		}
	}
	gq, err := tree_sitter.NewQuery(lang, queries.PyGlobalCalls)
	if err != nil {
		panic(fmt.Sprintf("Failed to compile Py global call queries: %v", err))
	}
	return &PythonLanguageParser{language: lang, query: q, globalQ: gq}
}

func (p *PythonLanguageParser) GetLanguage() *tree_sitter.Language { return p.language }
func (p *PythonLanguageParser) GetFileExtensions() []string        { return []string{".py"} }

func (p *PythonLanguageParser) ParseFile(filePath string, src []byte) (*symodels.FileParseResult, error) {
	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)
	tree := parser.Parse(src, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse: %s", filePath)
	}
	defer tree.Close()
	root := tree.RootNode()
	deps := p.AnalyzeDependentInfos(root, src)
	methods := p.AnalyzeMethodInfos(root, src, deps)
	RewriteMethodIDs(filePath, methods)
	if globalCalls := p.AnalyzeGlobalCodeCalls(root, src); globalCalls != nil {
		methods = append(methods, globalCalls)
	}
	RewriteMethodIDs(filePath, methods)
	classes := p.AnalyzeClassInfos(root, src, deps)
	vars := p.AnalyzeVariableInfos(root, src, deps)
	return &symodels.FileParseResult{RelativePath: filePath, ParsedInfo: &symodels.ParsedInfo{MethodInfos: methods, ClassInfos: classes, VariableInfos: vars, DependInfos: deps}}, nil
}

func (p *PythonLanguageParser) AnalyzeMethodInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := tree_sitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *tree_sitter.Node
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "function.def" {
				def = &c.Node
				info[string(symodels.MethodStart)] = int(c.Node.StartPosition().Row) + 1
				info[string(symodels.MethodEnd)] = int(c.Node.EndPosition().Row) + 1
			}
			if name == "function.name" {
				info[string(symodels.MethodName)] = getNodeText(&c.Node, src)
			}
			if name == "call.name" {
				nm := getNodeText(&c.Node, src)
				recv, fname, kind := NormalizeCallName(nm, symodels.Python)
				arr, _ := info[string(symodels.MethodCalled)].([]map[string]interface{})
				arr = append(arr, map[string]interface{}{"name": nm, "func_name": fname, "receiver": recv, "call_kind": kind})
				info[string(symodels.MethodCalled)] = arr
			}
		}
		if def != nil {
			info[string(symodels.MethodUniqID)] = generateMethodID(info)
			res = append(res, info)
		}
	}
	return res
}

func (p *PythonLanguageParser) AnalyzeClassInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := tree_sitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *tree_sitter.Node
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "class.def" {
				def = &c.Node
				info[string(symodels.ClassStart)] = int(c.Node.StartPosition().Row) + 1
				info[string(symodels.ClassEnd)] = int(c.Node.EndPosition().Row) + 1
			}
			if name == "class.name" {
				info[string(symodels.ClassName)] = getNodeText(&c.Node, src)
			}
		}
		if def != nil {
			info[string(symodels.ClassUniqID)] = generateClassID(info)
			res = append(res, info)
		}
	}
	return res
}

func (p *PythonLanguageParser) AnalyzeVariableInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := tree_sitter.NewQueryCursor()
	defer cur.Close()
	// assignment: name = value
	qAssign, err := tree_sitter.NewQuery(p.language, `(assignment left: (identifier) @name right: (_) @value) @decl`)
	if err == nil {
		m := cur.Matches(qAssign, root, src)
		for match := m.Next(); match != nil; match = m.Next() {
			var nameNode *tree_sitter.Node
			var declNode *tree_sitter.Node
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
					info[string(symodels.VarName)] = getNodeText(nameNode, src)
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
	qParams, err2 := tree_sitter.NewQuery(p.language, `
        (function_definition parameters: (parameters (identifier) @pname) @plist)
        (function_definition parameters: (parameters (typed_parameter name: (identifier) @pname)) @plist)
        (function_definition parameters: (parameters (default_parameter name: (identifier) @pname)) @plist)
    `)
	if err2 == nil {
		m := cur.Matches(qParams, root, src)
		for match := m.Next(); match != nil; match = m.Next() {
			var pname *tree_sitter.Node
			var plist *tree_sitter.Node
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
					info[string(symodels.VarName)] = getNodeText(pname, src)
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
func (p *PythonLanguageParser) AnalyzeDependentInfos(root *tree_sitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	cur := tree_sitter.NewQueryCursor()
	defer cur.Close()
	var imports []string
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "import.def" || name == "import.name" {
				imports = append(imports, getNodeText(&c.Node, src))
			}
		}
	}
	deps["imports"] = CleanImports(imports)
	return deps
}

// AnalyzeGlobalCodeCalls 分析全局代码调用
func (p *PythonLanguageParser) AnalyzeGlobalCodeCalls(rootNode *tree_sitter.Node, sourceCode []byte) map[string]interface{} {
	var calls []map[string]interface{}

	query := p.globalQ

	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		var callNode *tree_sitter.Node
		var nameNode *tree_sitter.Node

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
				nm := getNodeText(nameNode, sourceCode)
				recv, fname, kind := NormalizeCallName(nm, symodels.Python)
				calls = append(calls, map[string]interface{}{
					"name":       nm,
					"func_name":  fname,
					"receiver":   recv,
					"call_kind":  kind,
					"start_line": int(callNode.StartPosition().Row) + 1,
					"end_line":   int(callNode.EndPosition().Row) + 1,
				})
			}
		}
	}

	if len(calls) == 0 {
		return nil
	}

	methodInfo := make(map[string]interface{})
	methodInfo[string(symodels.MethodName)] = "GLOBAL_CODE"
	methodInfo[string(symodels.MethodType)] = "global_code"
	methodInfo[string(symodels.MethodCalled)] = calls
	methodInfo[string(symodels.MethodStart)] = 1
	methodInfo[string(symodels.MethodEnd)] = int(rootNode.EndPosition().Row) + 1
	methodInfo[string(symodels.MethodUniqID)] = fmt.Sprintf("global_code_%d", len(calls))
	methodInfo[string(symodels.MethodVisibility)] = "public"
	methodInfo["block_type"] = "top_level"

	return methodInfo
}

func (p *PythonLanguageParser) isInsideFunctionOrClass(node *tree_sitter.Node) bool {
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
