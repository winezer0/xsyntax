package parse_js

import (
	"fmt"
	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

type JavaScriptLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
}

func NewJavaScriptLanguageParser() *JavaScriptLanguageParser {
	lang := treesitter.NewLanguage(treesitterjs.Language())
	q, err := treesitter.NewQuery(lang, queries.JSQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.JSQueryLight)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile JS queries: %v", err))
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.JSGlobalCalls)
	if err != nil {
		panic(fmt.Sprintf("Failed to compile JS global call queries: %v", err))
	}
	return &JavaScriptLanguageParser{language: lang, query: q, globalQ: gq}
}

func (p *JavaScriptLanguageParser) GetLanguage() *treesitter.Language { return p.language }
func (p *JavaScriptLanguageParser) GetFileExtensions() []string {
	return []string{".js", ".jsx", ".mjs", ".cjs"}
}

func (p *JavaScriptLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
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
	if globalCalls := p.AnalyzeGlobalCodeCalls(root, content); globalCalls != nil {
		methods = append(methods, globalCalls)
	}
	langutils.RewriteMethodIDs(path, methods)
	classes := p.AnalyzeClassInfos(root, content, deps)
	vars := p.AnalyzeVariableInfos(root, content, deps)

	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.JavaScript,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}

func (p *JavaScriptLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *treesitter.Node
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "function.def" || name == "method.def" || name == "constructor.def" {
				def = &c.Node
				info[string(symodels.MethodStart)] = int(c.Node.StartPosition().Row) + 1
				info[string(symodels.MethodEnd)] = int(c.Node.EndPosition().Row) + 1
			} else if name == "function.name" || name == "method.name" || name == "constructor.name" {
				info[string(symodels.MethodName)] = langutils.GetNodeText(&c.Node, src)
			} else if name == "call.name" {
				nm := langutils.GetNodeText(&c.Node, src)
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.JavaScript)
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

func (p *JavaScriptLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *treesitter.Node
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "class.def" || name == "interface.def" || name == "enum.def" {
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

func (p *JavaScriptLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	// var/let/const declarations
	q, err := treesitter.NewQuery(p.language, `
        (variable_declaration (variable_declarator name: (identifier) @name) @decl)
        (lexical_declaration (variable_declarator name: (identifier) @name) @decl)
    `)
	if err != nil {
		return nil
	}
	defer q.Close()
	m := cur.Matches(q, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		var nameNode *treesitter.Node
		var declNode *treesitter.Node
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
				info[string(symodels.VarName)] = langutils.GetNodeText(nameNode, src)
			}
			info[string(symodels.VarNameType)] = declNode.Kind()
			info[string(symodels.VarStart)] = int(s.Row) + 1
			info[string(symodels.VarEnd)] = int(e.Row) + 1
			res = append(res, info)
		}
	}
	return res
}

func (p *JavaScriptLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	var imports []string
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "import.def" || name == "import.path" {
				imports = append(imports, langutils.GetNodeText(&c.Node, src))
			}
		}
	}
	deps["imports"] = langutils.CleanImports(imports)
	return deps
}

// AnalyzeGlobalCodeCalls 分析全局代码调用
func (p *JavaScriptLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	var calls []map[string]interface{}

	query := p.globalQ

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		// Just iterate to consume matches if needed, but we re-iterate below properly
	}

	// Re-iterate properly
	matches = cursor.Matches(query, rootNode, sourceCode)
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
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.JavaScript)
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

	// Create a "fake" method info for the global code
	methodInfo := make(map[string]interface{})
	methodInfo[string(symodels.MethodName)] = symodels.GlobalCodeName
	methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeGlobal)
	methodInfo[string(symodels.MethodCalled)] = calls
	methodInfo[string(symodels.MethodStart)] = 1
	// End line is roughly the file end or last call
	methodInfo[string(symodels.MethodEnd)] = int(rootNode.EndPosition().Row) + 1
	methodInfo[string(symodels.MethodUniqID)] = fmt.Sprintf("global_code_%d", len(calls))
	methodInfo[string(symodels.MethodVisibility)] = string(symodels.ModifierPublic)
	methodInfo[string(symodels.BlockTypeKey)] = string(symodels.BlockTypeTopLevel)

	return methodInfo
}

func (p *JavaScriptLanguageParser) isInsideFunctionOrClass(node *treesitter.Node) bool {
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
