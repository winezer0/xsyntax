package parse_ts

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/internal/parse_js"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	treesitterts "github.com/tree-sitter/tree-sitter-typescript/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

type TypeScriptLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
}

func NewTypeScriptLanguageParser() *TypeScriptLanguageParser {
	// 优先使用 TypeScript 专用 grammar，失败回退到 JS grammar
	var lang *treesitter.Language
	tsPtr := treesitterts.LanguageTypescript()
	if tsPtr != nil {
		lang = treesitter.NewLanguage(tsPtr)
	}
	if lang == nil {
		lang = treesitter.NewLanguage(treesitterjs.Language())
	}
	q, err := treesitter.NewQuery(lang, queries.TSQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.TSQueryLight)
		if err != nil {
			// 回退到JS查询
			lang = treesitter.NewLanguage(treesitterjs.Language())
			q, err = treesitter.NewQuery(lang, queries.JSQueryStrict)
			if err != nil {
				q, err = treesitter.NewQuery(lang, queries.JSQueryLight)
				if err != nil {
					panic(fmt.Sprintf("Failed to compile TS queries: %v", err))
				}
			}
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.TSGlobalCalls)
	if err != nil {
		// 回退到JS查询
		gq, err = treesitter.NewQuery(lang, queries.JSGlobalCalls)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile TS global call queries: %v", err))
		}
	}
	return &TypeScriptLanguageParser{language: lang, query: q, globalQ: gq}
}

func (p *TypeScriptLanguageParser) GetLanguage() *treesitter.Language { return p.language }
func (p *TypeScriptLanguageParser) GetFileExtensions() []string       { return []string{".ts", ".tsx"} }

func (p *TypeScriptLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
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
		Lang:          symodels.TypeScript,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}

func (p *TypeScriptLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	return parse_js.NewJavaScriptLanguageParser().AnalyzeMethodInfos(root, src, deps)
}
func (p *TypeScriptLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	return parse_js.NewJavaScriptLanguageParser().AnalyzeClassInfos(root, src, deps)
}
func (p *TypeScriptLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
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
func (p *TypeScriptLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	return parse_js.NewJavaScriptLanguageParser().AnalyzeDependentInfos(root, src)
}

func (p *TypeScriptLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	// Re-use JS implementation since TS global code structure is similar
	// However, JS Parser uses JS grammar for querying.
	// If the node structure is compatible (likely yes for calls), it works.
	// But p.language here is TS (or JS fallback).
	// AnalyzeGlobalCodeCalls in JS parser creates a query using p.language (which is JS in that struct).
	// If we call it, it will use JS grammar to query TS tree.
	// TS tree nodes for calls are usually same: call_expression, new_expression.
	// So it should work.
	// But we need to pass the rootNode which belongs to the tree parsed with TS language.
	// Querying a TS tree with a JS query object (created from JS language) MIGHT fail if node types differ slightly.
	// But let's try.
	// A better way is to duplicate the logic but use p.language (TS).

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
				recv, fname, kind := langutils.NormalizeCallName(nm, symodels.TypeScript)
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

func (p *TypeScriptLanguageParser) isInsideFunctionOrClass(node *treesitter.Node) bool {
	curr := node.Parent()
	for curr != nil {
		t := curr.Kind()
		if t == "function_declaration" ||
			t == "method_definition" ||
			t == "class_declaration" ||
			t == "arrow_function" ||
			t == "function_expression" ||
			t == "interface_declaration" { // TS specific
			return true
		}
		curr = curr.Parent()
	}
	return false
}
