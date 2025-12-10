package analyser

import tree_sitter "github.com/tree-sitter/go-tree-sitter"

func HasGlobalEntry(p LanguageParser, root *tree_sitter.Node, src []byte) bool {
	return p.AnalyzeGlobalCodeCalls(root, src) != nil
}

func GetGlobalEntryMethod(p LanguageParser, root *tree_sitter.Node, src []byte) map[string]interface{} {
	return p.AnalyzeGlobalCodeCalls(root, src)
}
