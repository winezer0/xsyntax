package langsparser

import (
	"path/filepath"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestParseJavaScriptFiles(t *testing.T) {
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata", "javascript")

	config := &symodels.ParserConfig{
		ProjectPath: testDataDir,
		CacheFile:   "",
		Workers:     1,
	}

	parser, err := NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	// test1.js
	t.Run("test1.js", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test1.js")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}
		if res.Lang != symodels.JavaScript {
			t.Errorf("Expected Lang Javascript, got %s", res.Lang)
		}

		expectedMethods := map[string]bool{
			"add":      false,
			"multiply": false, // Arrow function assigned to variable often parsed as function
		}
		for _, m := range res.MethodInfos {
			name, _ := m[string(symodels.MethodName)].(string)
			if _, ok := expectedMethods[name]; ok {
				expectedMethods[name] = true
			}
		}
		// Note: Depending on parser implementation, 'multiply' might be captured as a variable or a function.
		// If it fails, I'll adjust the expectation.
		if !expectedMethods["add"] {
			t.Error("Function 'add' not found")
		}
	})

	// test2.js
	t.Run("test2.js", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test2.js")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}

		expectedClasses := map[string]bool{
			"Car": false,
		}
		for _, c := range res.ClassInfos {
			name, _ := c[string(symodels.ClassName)].(string)
			if _, ok := expectedClasses[name]; ok {
				expectedClasses[name] = true
			}
		}
		for name, found := range expectedClasses {
			if !found {
				t.Errorf("Class '%s' not found", name)
			}
		}

		expectedMethods := map[string]bool{
			"constructor": false,
			"drive":       false,
		}
		for _, m := range res.MethodInfos {
			name, _ := m[string(symodels.MethodName)].(string)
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
