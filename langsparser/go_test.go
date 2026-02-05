package langsparser

import (
	"path/filepath"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestParseGoFiles(t *testing.T) {
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata", "go")

	config := &symodels.ParserConfig{
		ProjectPath: testDataDir,
		CacheFile:   "",
		Workers:     1,
	}

	parser, err := NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	// test1.go
	t.Run("test1.go", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test1.go")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}
		if res.Lang != symodels.Go {
			t.Errorf("Expected Lang Go, got %s", res.Lang)
		}

		expectedMethods := map[string]bool{
			"main": false,
			"Add":  false,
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

		foundVar := false
		for _, v := range res.VariableInfos {
			name, _ := v[string(symodels.VarName)].(string)
			if name == "GlobalVar" {
				foundVar = true
				break
			}
		}
		if !foundVar {
			t.Error("Global variable 'GlobalVar' not found")
		}
	})

	// test2.go
	t.Run("test2.go", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test2.go")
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
			if name == "Person" {
				foundClass = true
				break
			}
		}
		if !foundClass {
			t.Error("Struct 'Person' not found")
		}

		expectedMethods := map[string]bool{
			"Greet":     false,
			"NewPerson": false,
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
