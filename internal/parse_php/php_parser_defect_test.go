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
	props := classInfo.Properties

	// Expect 3 properties
	if len(props) != 3 {
		t.Errorf("Expected 3 properties, got %d", len(props))
		return
	}

	// Check 1st property: public $name
	p1 := props[0]
	if p1.Name != "$name" {
		t.Errorf("Prop 1 name mismatch: got %v", p1.Name)
	}
	// Check visibility (modifiers)
	mods1 := p1.Modifiers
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
	if p2.Name != "$age" {
		t.Errorf("Prop 2 name mismatch: got %v", p2.Name)
	}
	// Check default value
	if p2.Default != "18" {
		t.Errorf("Prop 2 default value mismatch: got %v", p2.Default)
	}

	// Check 3rd property: protected string $email
	p3 := props[2]
	if p3.Name != "$email" {
		t.Errorf("Prop 3 name mismatch: got %v", p3.Name)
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
	var globalMethod *symodels.MethodInfo
	for i := range result.MethodInfos {
		if result.MethodInfos[i].Name == symodels.GlobalCodeName {
			globalMethod = &result.MethodInfos[i]
			break
		}
	}

	if globalMethod == nil {
		t.Fatal("Global code method not found")
	}

	calls := globalMethod.CalledMethods

	foundFoo := false
	for _, call := range calls {
		if call.Name == "foo" {
			foundFoo = true
			startLine := call.StartLine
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
		if m.Name == symodels.GlobalCodeName {
			for _, call := range m.CalledMethods {
				if call.Name == "foo" {
					found = true
				}
			}
		}
	}
	if !found {
		t.Error("Failed to detect global call in semicolon namespace")
	}
}
