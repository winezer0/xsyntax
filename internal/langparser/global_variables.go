package langparser

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

func AnalyzeGlobalVariables(lang symodels.LangType, p LanguageParser, root *treesitter.Node, src []byte) []map[string]interface{} {
	switch lang {
	case symodels.JavaScript, symodels.TypeScript:
		return analyzeJSLikeGlobalVars(p, root, src)
	case symodels.Go:
		return analyzeGoGlobalVars(p, root, src)
	case symodels.Java:
		return analyzeJavaGlobalVars(p, root, src)
	case symodels.Python:
		return analyzePythonGlobalVars(p, root, src)
	default:
		return nil
	}
}

func AnalyzeGlobalVariablesFromSource(lang symodels.LangType, p LanguageParser, src []byte) []map[string]interface{} {
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.GetLanguage())
	tree := parser.Parse(src, nil)
	if tree == nil {
		return nil
	}
	defer tree.Close()
	root := tree.RootNode()
	return AnalyzeGlobalVariables(lang, p, root, src)
}

func analyzeJSLikeGlobalVars(p LanguageParser, root *treesitter.Node, src []byte) []map[string]interface{} {
	var res []map[string]interface{}
	q, err := treesitter.NewQuery(p.GetLanguage(), `(variable_declaration (variable_declarator name: (identifier) @name value: (_) @value) @decl)`)
	if err != nil {
		return nil
	}
	defer q.Close()
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(q, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		var nameNode *treesitter.Node
		var valueNode *treesitter.Node
		var declNode *treesitter.Node
		for _, c := range match.Captures {
			cname := q.CaptureNames()[c.Index]
			if cname == "name" {
				n := c.Node
				nameNode = &n
			} else if cname == "value" {
				n := c.Node
				valueNode = &n
			} else if cname == "decl" {
				n := c.Node
				declNode = &n
			}
		}
		if declNode != nil && nameNode != nil {
			if !isInsideFunctionOrClassGeneric(declNode) {
				item := map[string]interface{}{
					"name": getNodeText(nameNode, src),
				}
				if valueNode != nil {
					item["value"] = getNodeText(valueNode, src)
				}
				res = append(res, item)
			}
		}
	}
	return res
}

func analyzeGoGlobalVars(p LanguageParser, root *treesitter.Node, src []byte) []map[string]interface{} {
	var res []map[string]interface{}
	q, err := treesitter.NewQuery(p.GetLanguage(), `(var_declaration (var_spec name: (identifier) @name value: (_) @value) @decl)`)
	if err != nil {
		return nil
	}
	defer q.Close()
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(q, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		var nameNode *treesitter.Node
		var valueNode *treesitter.Node
		var declNode *treesitter.Node
		for _, c := range match.Captures {
			cname := q.CaptureNames()[c.Index]
			if cname == "name" {
				n := c.Node
				nameNode = &n
			} else if cname == "value" {
				n := c.Node
				valueNode = &n
			} else if cname == "decl" {
				n := c.Node
				declNode = &n
			}
		}
		if declNode != nil && nameNode != nil {
			if !isInsideFunctionGeneric(declNode) {
				item := map[string]interface{}{
					"name": getNodeText(nameNode, src),
				}
				if valueNode != nil {
					item["value"] = getNodeText(valueNode, src)
				}
				res = append(res, item)
			}
		}
	}
	return res
}

func analyzeJavaGlobalVars(p LanguageParser, root *treesitter.Node, src []byte) []map[string]interface{} {
	var res []map[string]interface{}
	q, err := treesitter.NewQuery(p.GetLanguage(), `(field_declaration declarator: (variable_declarator name: (identifier) @name value: (_) @value) @decl)`)
	if err != nil {
		return nil
	}
	defer q.Close()
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(q, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		var nameNode *treesitter.Node
		var valueNode *treesitter.Node
		for _, c := range match.Captures {
			cname := q.CaptureNames()[c.Index]
			if cname == "name" {
				n := c.Node
				nameNode = &n
			} else if cname == "value" {
				n := c.Node
				valueNode = &n
			}
		}
		if nameNode != nil {
			item := map[string]interface{}{
				"name": getNodeText(nameNode, src),
			}
			if valueNode != nil {
				item["value"] = getNodeText(valueNode, src)
			}
			res = append(res, item)
		}
	}
	return res
}

func analyzePythonGlobalVars(p LanguageParser, root *treesitter.Node, src []byte) []map[string]interface{} {
	var res []map[string]interface{}
	// Simple assignment: name = value at top-level
	q, err := treesitter.NewQuery(p.GetLanguage(), `(assignment left: (identifier) @name right: (_) @value) @decl`)
	if err != nil {
		return nil
	}
	defer q.Close()
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(q, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		var nameNode *treesitter.Node
		var valueNode *treesitter.Node
		var declNode *treesitter.Node
		for _, c := range match.Captures {
			cname := q.CaptureNames()[c.Index]
			if cname == "name" {
				n := c.Node
				nameNode = &n
			} else if cname == "value" {
				n := c.Node
				valueNode = &n
			} else if cname == "decl" {
				n := c.Node
				declNode = &n
			}
		}
		if declNode != nil && nameNode != nil {
			if !isInsidePythonFunctionOrClass(declNode) {
				item := map[string]interface{}{
					"name": getNodeText(nameNode, src),
				}
				if valueNode != nil {
					item["value"] = getNodeText(valueNode, src)
				}
				res = append(res, item)
			}
		}
	}
	return res
}

func isInsidePythonFunctionOrClass(node *treesitter.Node) bool {
	curr := node.Parent()
	for curr != nil {
		t := curr.Kind()
		if t == "function_definition" || t == "class_definition" || t == "lambda" {
			return true
		}
		curr = curr.Parent()
	}
	return false
}

func isInsideFunctionOrClassGeneric(node *treesitter.Node) bool {
	curr := node.Parent()
	for curr != nil {
		t := curr.Kind()
		if t == "function_declaration" || t == "method_definition" || t == "class_declaration" || t == "arrow_function" || t == "function_expression" {
			return true
		}
		curr = curr.Parent()
	}
	return false
}

func isInsideFunctionGeneric(node *treesitter.Node) bool {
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
