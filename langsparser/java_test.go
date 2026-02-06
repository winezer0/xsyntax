package langsparser

import (
	"path/filepath"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestParseJavaFiles(t *testing.T) {
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata", "java")

	config := &symodels.ParserConfig{
		ProjectPath: testDataDir,
		CacheFile:   "",
		Workers:     1,
	}

	parser, err := NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	// Test1.java
	t.Run("Test1.java", func(t *testing.T) {
		path := filepath.Join(testDataDir, "Test1.java")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}
		if res.Lang != symodels.Java {
			t.Errorf("Expected Lang Java, got %s", res.Lang)
		}

		foundClass := false
		for _, c := range res.ClassInfos {
			name := c.Name
			if name == "Test1" {
				foundClass = true
				if c.FullName != "Test1" {
					t.Errorf("Expected class full name Test1, got %s", c.FullName)
				}
				if c.Pkg != "" {
					t.Errorf("Expected class pkg empty, got %s", c.Pkg)
				}
				break
			}
		}
		if !foundClass {
			t.Error("Class 'Test1' not found")
		}

		expectedMethods := map[string]bool{
			"Test1":     false, // Constructor
			"increment": false,
			"getCount":  false,
		}
		for _, m := range res.MethodInfos {
		name := m.Name
			if _, ok := expectedMethods[name]; ok {
				expectedMethods[name] = true
			}
		}
		for name, found := range expectedMethods {
			if !found {
				t.Errorf("Method '%s' not found", name)
			}
		}
	})

	// Test2.java
	t.Run("Test2.java", func(t *testing.T) {
		path := filepath.Join(testDataDir, "Test2.java")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}

		expectedClasses := map[string]bool{
			"Animal": false,
			"Dog":    false,
		}
		for _, c := range res.ClassInfos {
			name := c.Name
			if _, ok := expectedClasses[name]; ok {
				expectedClasses[name] = true
				if c.FullName != name {
					t.Errorf("Expected class full name %s, got %s", name, c.FullName)
				}
				if c.Pkg != "" {
					t.Errorf("Expected class pkg empty, got %s", c.Pkg)
				}
			}
		}
		for name, found := range expectedClasses {
			if !found {
				t.Errorf("Class/Interface '%s' not found", name)
			}
		}

		expectedMethods := map[string]bool{
			"makeSound": false,
		}
		for _, m := range res.MethodInfos {
		name := m.Name
			if _, ok := expectedMethods[name]; ok {
				expectedMethods[name] = true
			}
		}
		for name, found := range expectedMethods {
			if !found {
				t.Errorf("Method '%s' not found", name)
			}
		}
	})
}
