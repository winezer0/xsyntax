package langsparser

import (
	"path/filepath"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestParsePythonFiles(t *testing.T) {
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata", "python")

	config := &symodels.ParserConfig{
		ProjectPath: testDataDir,
		CacheFile:   "",
		Workers:     1,
	}

	parser, err := NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	// test1.py
	t.Run("test1.py", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test1.py")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}
		if res.Lang != symodels.Python {
			t.Errorf("Expected Lang Python, got %s", res.Lang)
		}

		expectedMethods := map[string]bool{
			"add": false,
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

	// test2.py
	t.Run("test2.py", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test2.py")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}

		expectedClasses := map[string]bool{
			"Person": false,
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
			"__init__":  false,
			"say_hello": false,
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
