package langparser

import treesitter "github.com/tree-sitter/go-tree-sitter"

func HasGlobalEntry(p LanguageParser, root *treesitter.Node, src []byte) bool {
	return p.AnalyzeGlobalCodeCalls(root, src) != nil
}

func GetGlobalEntryMethod(p LanguageParser, root *treesitter.Node, src []byte) map[string]interface{} {
	return p.AnalyzeGlobalCodeCalls(root, src)
}
