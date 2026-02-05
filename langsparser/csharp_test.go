package langsparser

import (
	"path/filepath"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestParseCSharpFiles(t *testing.T) {
	// Setup
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata", "csharp")

	// Config
	config := &symodels.ParserConfig{
		ProjectPath: testDataDir,
		CacheFile:   "",
		Workers:     1,
	}

	parser, err := NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	// Test case 1: test1.cs
	t.Run("test1.cs", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test1.cs")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}

		if res == nil {
			t.Fatal("Result is nil")
		}

		if res.Lang != symodels.CSharp {
			t.Errorf("Expected Lang CSharp, got %s", res.Lang)
		}

		// Check classes
		if len(res.ClassInfos) != 1 {
			t.Errorf("Expected 1 class, got %d", len(res.ClassInfos))
		} else {
			cls := res.ClassInfos[0]
			if name, _ := cls[string(symodels.ClassName)].(string); name != "Calculator" {
				t.Errorf("Expected class Calculator, got %s", name)
			}
		}

		// Check methods: Add, Log
		expectedMethods := map[string]bool{
			"Add": false,
			"Log": false,
		}

		t.Logf("Found methods in test1.cs:")
		for _, m := range res.MethodInfos {
			name, _ := m[string(symodels.MethodName)].(string)
			t.Logf(" - %s (Line %v)", name, m[string(symodels.MethodStart)])
			if _, ok := expectedMethods[name]; ok {
				expectedMethods[name] = true
			}
		}

		for name, found := range expectedMethods {
			if !found {
				t.Errorf("Method '%s' not found in test1.cs", name)
			}
		}
	})

	// Test case 2: test2.cs
	t.Run("test2.cs", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test2.cs")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}

		if res == nil {
			t.Fatal("Result is nil")
		}

		// Check classes/interfaces
		// IGreeter, Greeter
		expectedClasses := map[string]bool{
			"IGreeter": false,
			"Greeter":  false,
		}
		for _, c := range res.ClassInfos {
			name, _ := c[string(symodels.ClassName)].(string)
			if _, ok := expectedClasses[name]; ok {
				expectedClasses[name] = true
			}
		}
		for name, found := range expectedClasses {
			if !found {
				t.Errorf("Class/Interface '%s' not found in test2.cs", name)
			}
		}

		// Check methods: Greet (in interface), Greet (in class), Greeter (constructor)
		// Note: Tree-sitter query might capture interface method defs too.
		expectedMethods := map[string]bool{
			"Greet":   false,
			"Greeter": false, // Constructor
		}

		t.Logf("Found methods in test2.cs:")
		for _, m := range res.MethodInfos {
			name, _ := m[string(symodels.MethodName)].(string)
			t.Logf(" - %s (Line %v)", name, m[string(symodels.MethodStart)])
			if _, ok := expectedMethods[name]; ok {
				expectedMethods[name] = true
			}
		}

		for name, found := range expectedMethods {
			if !found {
				t.Errorf("Method '%s' not found in test2.cs", name)
			}
		}

		// Check property: Greeting
		foundProp := false
		for _, v := range res.VariableInfos {
			name, _ := v[string(symodels.VarName)].(string)
			cat, _ := v[string(symodels.VarCategory)].(string)
			if name == "Greeting" && cat == string(symodels.VarCategoryProperty) {
				foundProp = true
				break
			}
		}
		if !foundProp {
			t.Error("Property 'Greeting' not found or category mismatch")
		}
	})
}
