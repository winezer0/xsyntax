package analysis

import (
	"fmt"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tsjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

type JavaScriptLanguageParser struct {
	language *tree_sitter.Language
	query    *tree_sitter.Query
	globalQ  *tree_sitter.Query
}

func NewJavaScriptLanguageParser() *JavaScriptLanguageParser {
	lang := tree_sitter.NewLanguage(tsjs.Language())
	q, err := tree_sitter.NewQuery(lang, queries.JSQueryStrict)
	if err != nil {
		q, err = tree_sitter.NewQuery(lang, queries.JSQueryLight)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile JS queries: %v", err))
		}
	}
	gq, err := tree_sitter.NewQuery(lang, queries.JSGlobalCalls)
	if err != nil {
		panic(fmt.Sprintf("Failed to compile JS global call queries: %v", err))
	}
	return &JavaScriptLanguageParser{language: lang, query: q, globalQ: gq}
}

func (p *JavaScriptLanguageParser) GetLanguage() *tree_sitter.Language { return p.language }
func (p *JavaScriptLanguageParser) GetFileExtensions() []string {
	return []string{".js", ".jsx", ".mjs", ".cjs"}
}

func (p *JavaScriptLanguageParser) ParseFile(filePath string, src []byte) (*symodels.FileParseResult, error) {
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
	if globalCalls := p.AnalyzeGlobalCodeCalls(root, src); globalCalls != nil {
		methods = append(methods, globalCalls)
	}
	RewriteMethodIDs(filePath, methods)
	classes := p.AnalyzeClassInfos(root, src, deps)
	vars := p.AnalyzeVariableInfos(root, src, deps)
	return &symodels.FileParseResult{RelativePath: filePath, ParsedInfo: &symodels.ParsedInfo{MethodInfos: methods, ClassInfos: classes, VariableInfos: vars, DependInfos: deps}}, nil
}

func (p *JavaScriptLanguageParser) AnalyzeMethodInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := tree_sitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *tree_sitter.Node
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "function.def" || name == "method.def" || name == "constructor.def" {
				def = &c.Node
				info[string(symodels.MethodStart)] = int(c.Node.StartPosition().Row) + 1
				info[string(symodels.MethodEnd)] = int(c.Node.EndPosition().Row) + 1
			} else if name == "function.name" || name == "method.name" || name == "constructor.name" {
				info[string(symodels.MethodName)] = getNodeText(&c.Node, src)
			} else if name == "call.name" {
				nm := getNodeText(&c.Node, src)
				recv, fname, kind := NormalizeCallName(nm, symodels.JavaScript)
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

func (p *JavaScriptLanguageParser) AnalyzeClassInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := tree_sitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *tree_sitter.Node
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "class.def" || name == "interface.def" || name == "enum.def" {
				def = &c.Node
				info[string(symodels.ClassStart)] = int(c.Node.StartPosition().Row) + 1
				info[string(symodels.ClassEnd)] = int(c.Node.EndPosition().Row) + 1
			} else if name == "class.name" {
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

func (p *JavaScriptLanguageParser) AnalyzeVariableInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := tree_sitter.NewQueryCursor()
	defer cur.Close()
	// var/let/const declarations
	q, err := tree_sitter.NewQuery(p.language, `
        (variable_declaration (variable_declarator name: (identifier) @name) @decl)
        (lexical_declaration (variable_declarator name: (identifier) @name) @decl)
    `)
	if err != nil {
		return nil
	}
	defer q.Close()
	m := cur.Matches(q, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		var nameNode *tree_sitter.Node
		var declNode *tree_sitter.Node
		for _, c := range match.Captures {
			cname := q.CaptureNames()[c.Index]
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
			info[string(symodels.VarNameType)] = declNode.Kind()
			info[string(symodels.VarStart)] = int(s.Row) + 1
			info[string(symodels.VarEnd)] = int(e.Row) + 1
			res = append(res, info)
		}
	}
	return res
}

func (p *JavaScriptLanguageParser) AnalyzeDependentInfos(root *tree_sitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	cur := tree_sitter.NewQueryCursor()
	defer cur.Close()
	var imports []string
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "import.def" || name == "import.path" {
				imports = append(imports, getNodeText(&c.Node, src))
			}
		}
	}
	deps["imports"] = CleanImports(imports)
	return deps
}

// AnalyzeGlobalCodeCalls 分析全局代码调用
func (p *JavaScriptLanguageParser) AnalyzeGlobalCodeCalls(rootNode *tree_sitter.Node, sourceCode []byte) map[string]interface{} {
	var calls []map[string]interface{}

	query := p.globalQ

	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		// Just iterate to consume matches if needed, but we re-iterate below properly
	}

	// Re-iterate properly
	matches = cursor.Matches(query, rootNode, sourceCode)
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
				recv, fname, kind := NormalizeCallName(nm, symodels.JavaScript)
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

	// Create a "fake" method info for the global code
	methodInfo := make(map[string]interface{})
	methodInfo[string(symodels.MethodName)] = "GLOBAL_CODE"
	methodInfo[string(symodels.MethodType)] = "global_code"
	methodInfo[string(symodels.MethodCalled)] = calls
	methodInfo[string(symodels.MethodStart)] = 1
	// End line is roughly the file end or last call
	methodInfo[string(symodels.MethodEnd)] = int(rootNode.EndPosition().Row) + 1
	methodInfo[string(symodels.MethodUniqID)] = fmt.Sprintf("global_code_%d", len(calls))
	methodInfo[string(symodels.MethodVisibility)] = "public"
	methodInfo["block_type"] = "top_level"

	return methodInfo
}

func (p *JavaScriptLanguageParser) isInsideFunctionOrClass(node *tree_sitter.Node) bool {
	curr := node.Parent()
	for curr != nil {
		t := curr.Kind()
		if t == "function_declaration" ||
			t == "method_definition" ||
			t == "class_declaration" ||
			t == "arrow_function" ||
			t == "function_expression" {
			return true
		}
		curr = curr.Parent()
	}
	return false
}
