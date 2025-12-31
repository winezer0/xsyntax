package analysis

import (
	"fmt"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tsjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	tree_sitter_typescript "github.com/tree-sitter/tree-sitter-typescript/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

type TypeScriptLanguageParser struct {
	language *tree_sitter.Language
	query    *tree_sitter.Query
	globalQ  *tree_sitter.Query
}

func NewTypeScriptLanguageParser() *TypeScriptLanguageParser {
	// 优先使用 TypeScript 专用 grammar，失败回退到 JS grammar
	var lang *tree_sitter.Language
	tsPtr := tree_sitter_typescript.LanguageTypescript()
	if tsPtr != nil {
		lang = tree_sitter.NewLanguage(tsPtr)
	}
	if lang == nil {
		lang = tree_sitter.NewLanguage(tsjs.Language())
	}
	q, err := tree_sitter.NewQuery(lang, queries.TSQueryStrict)
	if err != nil {
		q, err = tree_sitter.NewQuery(lang, queries.TSQueryLight)
		if err != nil {
			// 回退到JS查询
			lang = tree_sitter.NewLanguage(tsjs.Language())
			q, err = tree_sitter.NewQuery(lang, queries.JSQueryStrict)
			if err != nil {
				q, err = tree_sitter.NewQuery(lang, queries.JSQueryLight)
				if err != nil {
					panic(fmt.Sprintf("Failed to compile TS queries: %v", err))
				}
			}
		}
	}
	gq, err := tree_sitter.NewQuery(lang, queries.TSGlobalCalls)
	if err != nil {
		// 回退到JS查询
		gq, err = tree_sitter.NewQuery(lang, queries.JSGlobalCalls)
		if err != nil {
			panic(fmt.Sprintf("Failed to compile TS global call queries: %v", err))
		}
	}
	return &TypeScriptLanguageParser{language: lang, query: q, globalQ: gq}
}

func (p *TypeScriptLanguageParser) GetLanguage() *tree_sitter.Language { return p.language }
func (p *TypeScriptLanguageParser) GetFileExtensions() []string        { return []string{".ts", ".tsx"} }

func (p *TypeScriptLanguageParser) ParseFile(filePath string, src []byte) (*symodels.FileParseResult, error) {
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

func (p *TypeScriptLanguageParser) AnalyzeMethodInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	return NewJavaScriptLanguageParser().AnalyzeMethodInfos(root, src, deps)
}
func (p *TypeScriptLanguageParser) AnalyzeClassInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	return NewJavaScriptLanguageParser().AnalyzeClassInfos(root, src, deps)
}
func (p *TypeScriptLanguageParser) AnalyzeVariableInfos(root *tree_sitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := tree_sitter.NewQueryCursor()
	defer cur.Close()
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
func (p *TypeScriptLanguageParser) AnalyzeDependentInfos(root *tree_sitter.Node, src []byte) map[string]interface{} {
	return NewJavaScriptLanguageParser().AnalyzeDependentInfos(root, src)
}

func (p *TypeScriptLanguageParser) AnalyzeGlobalCodeCalls(rootNode *tree_sitter.Node, sourceCode []byte) map[string]interface{} {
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
				recv, fname, kind := NormalizeCallName(nm, symodels.TypeScript)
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

func (p *TypeScriptLanguageParser) isInsideFunctionOrClass(node *tree_sitter.Node) bool {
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
