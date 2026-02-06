package parse_php

import (
	"github.com/winezer0/xsyntax/symodels"
	"strings"
	"testing"
)

func TestAnalyzeGlobalCodeCalls(t *testing.T) {
	// Initialize parser (this relies on xqueries package being correct)
	parser, err := NewPHPLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}

	code := `<?php
    function foo() {}
    
    foo();
    $obj = new Bar();
    $obj->method();
    `

	res, err := parser.ParseContent("test.php", []byte(code))
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	// Check global method
	found := false
	for _, m := range res.MethodInfos {
		if name, ok := m[string(symodels.MethodName)].(string); ok && name == symodels.GlobalCodeName {
			found = true
			called, ok := m[string(symodels.MethodCalledMethods)].([]map[string]interface{})
			if !ok {
				t.Error("called_methods not found or invalid type")
				return
			}

			// We expect foo(), Bar, method
			// Check count roughly or names
			// Note: "new Bar()" might capture "Bar" as call.name
			// "foo()" -> "foo"
			// "$obj->method()" -> "method"
			expected := []string{"foo", "Bar", "method"}

			// Verify names exist
			for _, exp := range expected {
				foundCall := false
				for _, call := range called {
					if cname, ok := call[string(symodels.CallName)].(string); ok && strings.Contains(cname, exp) {
						foundCall = true
						break
					}
				}
				if !foundCall {
					t.Errorf("Expected call containing '%s' not found. Got: %v", exp, called)
				}
			}
		}
	}

	if !found {
		var names []string
		for _, m := range res.MethodInfos {
			if n, ok := m[string(symodels.MethodName)].(string); ok {
				names = append(names, n)
			}
		}
		t.Errorf("GLOBAL_CODE method info not found. Found methods: %v", names)
	}
}
