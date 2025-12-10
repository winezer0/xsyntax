package analyser

import (
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// HasGlobalCode Checks if there is any code outside of classes and functions
func (p *PHPLanguageParser) HasGlobalCode(rootNode *tree_sitter.Node) bool {
	count := int(rootNode.ChildCount())
	for i := 0; i < count; i++ {
		child := rootNode.Child(uint(i))
		if child.Kind() == "namespace_definition" {
			// Check inside namespace
			nsCount := int(child.ChildCount())
			for j := 0; j < nsCount; j++ {
				nsChild := child.Child(uint(j))
				if nsChild.Kind() == "compound_statement" {
					// Inside { ... }
					blockCount := int(nsChild.ChildCount())
					for k := 0; k < blockCount; k++ {
						blockChild := nsChild.Child(uint(k))
						if p.isGlobalCodeNode(blockChild) {
							return true
						}
					}
				} else if p.isGlobalCodeNode(nsChild) {
					return true
				}
			}
		} else if p.isGlobalCodeNode(child) {
			return true
		}
	}
	return false
}

// GetGlobalCodeParts extracts the global code parts from the source
func (p *PHPLanguageParser) GetGlobalCodeParts(rootNode *tree_sitter.Node, sourceCode []byte) []byte {
	var parts []byte
	count := int(rootNode.ChildCount())
	for i := 0; i < count; i++ {
		child := rootNode.Child(uint(i))
		if p.isGlobalCodeNode(child) {
			parts = append(parts, []byte(child.Utf8Text(sourceCode))...)
			parts = append(parts, []byte("\n")...)
		} else if child.Kind() == "namespace_definition" {
			// Handle namespace blocks: namespace Name { ... }
			// We need to look inside the block (body)
			// (namespace_definition (namespace_name) (compound_statement ...))
			// Or (namespace_definition (namespace_name) ; ... ) for single file namespace
			// Tree-sitter PHP structure varies.
			// Let's iterate children of namespace_definition
			nsCount := int(child.ChildCount())
			for j := 0; j < nsCount; j++ {
				nsChild := child.Child(uint(j))
				if nsChild.Kind() == "compound_statement" {
					// Inside { ... }
					blockCount := int(nsChild.ChildCount())
					for k := 0; k < blockCount; k++ {
						blockChild := nsChild.Child(uint(k))
						if p.isGlobalCodeNode(blockChild) {
							parts = append(parts, []byte(blockChild.Utf8Text(sourceCode))...)
							parts = append(parts, []byte("\n")...)
						}
					}
				} else if p.isGlobalCodeNode(nsChild) {
					// Direct child of namespace (if not using braces, but usually semicolon style implies rest of file)
					// If semicolon style: namespace A; ... definitions ...
					// Tree-sitter might structure it as siblings of namespace_definition or children.
					// If children, we handle it here.
					parts = append(parts, []byte(nsChild.Utf8Text(sourceCode))...)
					parts = append(parts, []byte("\n")...)
				}
			}
		}
	}
	return parts
}

func (p *PHPLanguageParser) isGlobalCodeNode(node *tree_sitter.Node) bool {
	if !node.IsNamed() {
		return false
	}
	t := node.Kind()
	if t == "class_declaration" ||
		t == "function_definition" ||
		t == "interface_declaration" ||
		t == "trait_declaration" ||
		t == "namespace_definition" ||
		t == "namespace_name" ||
		t == "comment" ||
		t == "php_tag" ||
		t == "text" {
		return false
	}
	// Also ignore use declarations (imports)
	if t == "namespace_use_declaration" {
		return false
	}
	// Ignore const declarations? Maybe they contain calls?
	// const A = foo(); -> yes.
	return true
}
