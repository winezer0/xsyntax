package langsparser

import (
	"path/filepath"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestParsePHPFiles(t *testing.T) {
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata", "php")

	config := &symodels.ParserConfig{
		ProjectPath: testDataDir,
		CacheFile:   "",
		Workers:     1,
	}

	parser, err := NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	// test1.php
	t.Run("test1.php", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test1.php")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}
		if res.Lang != symodels.PHP {
			t.Errorf("Expected Lang PHP, got %s", res.Lang)
		}

		foundFunc := false
		for _, m := range res.MethodInfos {
			name, _ := m[string(symodels.MethodName)].(string)
			if name == "add" {
				foundFunc = true
				break
			}
		}
		if !foundFunc {
			t.Error("Function 'add' not found")
		}
	})

	// test2.php
	t.Run("test2.php", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test2.php")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}

		foundClass := false
		for _, c := range res.ClassInfos {
			name, _ := c[string(symodels.ClassName)].(string)
			if name == "User" {
				foundClass = true
				break
			}
		}
		if !foundClass {
			t.Error("Class 'User' not found")
		}

		expectedMethods := map[string]bool{
			"__construct": false,
			"getName":     false,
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
