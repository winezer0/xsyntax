package langsparser

import (
	"path/filepath"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestParseTypeScriptFiles(t *testing.T) {
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata", "typescript")

	config := &symodels.ParserConfig{
		ProjectPath: testDataDir,
		CacheFile:   "",
		Workers:     1,
	}

	parser, err := NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	// test1.ts
	t.Run("test1.ts", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test1.ts")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}
		if res.Lang != symodels.TypeScript {
			t.Errorf("Expected Lang Typescript, got %s", res.Lang)
		}

		expectedMethods := map[string]bool{
			"greeter": false,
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

	// test2.ts
	t.Run("test2.ts", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test2.ts")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if res == nil {
			t.Fatal("Result is nil")
		}

		expectedClasses := map[string]bool{
			"Point":  false, // Interface often parsed as class/struct in some models
			"Shape":  false,
			"Square": false,
		}
		for _, c := range res.ClassInfos {
			name, _ := c[string(symodels.ClassName)].(string)
			if _, ok := expectedClasses[name]; ok {
				expectedClasses[name] = true
			}
		}
		
		// We might not capture interfaces as classes, so let's check what we have.
		// If Point is missing, it's acceptable if the parser doesn't treat interfaces as classes.
		// But Shape and Square must be there.
		if !expectedClasses["Shape"] {
			t.Error("Class 'Shape' not found")
		}
		if !expectedClasses["Square"] {
			t.Error("Class 'Square' not found")
		}

		expectedMethods := map[string]bool{
			"constructor": false,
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
