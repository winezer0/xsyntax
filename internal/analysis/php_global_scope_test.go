package analysis

import (
	"strings"
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_php "github.com/tree-sitter/tree-sitter-php/bindings/go"
)

func TestHasGlobalCode(t *testing.T) {
	lang := tree_sitter.NewLanguage(tree_sitter_php.LanguagePHP())
	parser := tree_sitter.NewParser()
	parser.SetLanguage(lang)

	phpParser := &PHPLanguageParser{language: lang}

	tests := []struct {
		name     string
		code     string
		expected bool
	}{
		{
			name: "No global code",
			code: `<?php
			function foo() {}
			class Bar {}
			`,
			expected: false,
		},
		{
			name: "Global code at top",
			code: `<?php
			echo "Hello";
			function foo() {}
			`,
			expected: true,
		},
		{
			name: "Global code inside namespace",
			code: `<?php
			namespace A {
				echo "Hello";
			}
			`,
			expected: true,
		},
		{
			name: "Only Namespace with class",
			code: `<?php
			namespace A {
				class B {}
			}
			`,
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree := parser.Parse([]byte(test.code), nil)
			root := tree.RootNode()
			if res := phpParser.HasGlobalCode(root); res != test.expected {
				t.Errorf("Expected %v, got %v for code: %s", test.expected, res, test.code)
			}
		})
	}
}

func TestGetGlobalCodeParts(t *testing.T) {
	lang := tree_sitter.NewLanguage(tree_sitter_php.LanguagePHP())
	parser := tree_sitter.NewParser()
	parser.SetLanguage(lang)
	phpParser := &PHPLanguageParser{language: lang}

	code := `<?php
    echo "Part 1";
    function foo() {}
    echo "Part 2";
    `
	tree := parser.Parse([]byte(code), nil)
	parts := phpParser.GetGlobalCodeParts(tree.RootNode(), []byte(code))

	s := string(parts)
	if len(s) == 0 {
		t.Error("Expected global code parts, got empty")
	}
	if !strings.Contains(s, "Part 1") || !strings.Contains(s, "Part 2") {
		t.Errorf("Missing parts in: %s", s)
	}
}
