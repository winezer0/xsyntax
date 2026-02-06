package parse_php

import (
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestDefectPropertyParsing(t *testing.T) {
	code := `<?php
class User {
    public $name;
    private static $age = 18;
    protected string $email;
}
`
	parser, err := NewPHPLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	result, err := parser.ParseContent("test_prop.php", []byte(code))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(result.ClassInfos) != 1 {
		t.Fatalf("Expected 1 class, got %d", len(result.ClassInfos))
	}
	classInfo := result.ClassInfos[0]
	props, ok := classInfo[string(symodels.ClassProperties)].([]map[string]interface{})
	if !ok {
		t.Fatalf("Properties not found or invalid type")
	}

	// Expect 3 properties
	if len(props) != 3 {
		t.Errorf("Expected 3 properties, got %d", len(props))
		return
	}

	// Check 1st property: public $name
	p1 := props[0]
	if p1["name"] != "$name" {
		t.Errorf("Prop 1 name mismatch: got %v", p1["name"])
	}
	// Check visibility (modifiers)
	mods1 := p1["modifiers"].([]string)
	hasPublic := false
	for _, m := range mods1 {
		if m == "public" {
			hasPublic = true
		}
	}
	if !hasPublic {
		t.Errorf("Prop 1 missing public modifier")
	}

	// Check 2nd property: private static $age = 18
	p2 := props[1]
	if p2["name"] != "$age" {
		t.Errorf("Prop 2 name mismatch: got %v", p2["name"])
	}
	// Check default value
	if p2["default"] != "18" {
		t.Errorf("Prop 2 default value mismatch: got %v", p2["default"])
	}

	// Check 3rd property: protected string $email
	p3 := props[2]
	if p3["name"] != "$email" {
		t.Errorf("Prop 3 name mismatch: got %v", p3["name"])
	}
	// Check type (if implemented)
	// if p3["type"] != "string" { ... }
}

func TestDefectGlobalCallLineNumbers(t *testing.T) {
	code := `<?php
class A {}
foo();
`
	parser, err := NewPHPLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	result, err := parser.ParseContent("test_global_call.php", []byte(code))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Find global code method
	var globalMethod map[string]interface{}
	for _, m := range result.MethodInfos {
		if m[string(symodels.MethodName)] == symodels.GlobalCodeName {
			globalMethod = m
			break
		}
	}

	if globalMethod == nil {
		t.Fatal("Global code method not found")
	}

	calls, ok := globalMethod[string(symodels.MethodCalledMethods)].([]map[string]interface{})
	if !ok {
		t.Fatal("No calls found in global code")
	}

	foundFoo := false
	for _, call := range calls {
		if call[string(symodels.CallName)] == "foo" {
			foundFoo = true
			startLine := call[string(symodels.CallStart)].(int)
			// File:
			// 1: <?php
			// 2: class A {}
			// 3: foo();
			// Expected line 3.
			if startLine != 3 {
				t.Errorf("Expected foo() call at line 3, got %d", startLine)
			}
		}
	}
	if !foundFoo {
		t.Error("foo() call not found")
	}
}

func TestDefectSemicolonNamespace(t *testing.T) {
	code := `<?php
namespace MySpace;

foo();
`
	parser, err := NewPHPLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	result, err := parser.ParseContent("test_ns.php", []byte(code))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Check if global code call detected
	found := false
	for _, m := range result.MethodInfos {
		if m[string(symodels.MethodName)] == symodels.GlobalCodeName {
			calls, _ := m[string(symodels.MethodCalledMethods)].([]map[string]interface{})
			for _, call := range calls {
				if call[string(symodels.CallName)] == "foo" {
					found = true
				}
			}
		}
	}
	if !found {
		t.Error("Failed to detect global call in semicolon namespace")
	}
}
