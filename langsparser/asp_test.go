package langsparser

import (
	"path/filepath"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestParseASPFiles(t *testing.T) {
	// Setup
	// Assuming test is run from langsparser directory, so ".." is project root
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata", "asp")

	// Config
	config := &symodels.ParserConfig{
		ProjectPath: testDataDir,
		CacheFile:   "", // No cache or temp
		Workers:     1,
	}

	parser, err := NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	// Test case 1: test1.asp (Pure VBScript block)
	t.Run("test1.asp", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test1.asp")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}

		if res == nil {
			t.Fatal("Result is nil")
		}

		// Verify Lang
		if res.Lang != symodels.ASP {
			t.Errorf("Expected Lang ASP, got %s", res.Lang)
		}

		// Check methods: Add, PrintHello
		expectedMethods := map[string]bool{
			"Add":        false,
			"PrintHello": false,
		}

		t.Logf("Found methods in test1.asp:")
		for _, m := range res.MethodInfos {
			name, _ := m[string(symodels.MethodName)].(string)
			t.Logf(" - %s (Line %v)", name, m[string(symodels.MethodStart)])
			if _, ok := expectedMethods[name]; ok {
				expectedMethods[name] = true
			}
		}

		for name, found := range expectedMethods {
			if !found {
				t.Errorf("Method '%s' not found in test1.asp", name)
			}
		}
	})

	// Test case 2: test2.asp (HTML Mixed)
	t.Run("test2.asp", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test2.asp")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}

		if res == nil {
			t.Fatal("Result is nil")
		}

		// Verify Lang
		if res.Lang != symodels.ASP {
			t.Errorf("Expected Lang ASP, got %s", res.Lang)
		}

		// Check methods: GetDate
		// Also check if script blocks are identified?
		// ASP parser usually extracts Functions/Subs.
		expectedMethods := map[string]bool{
			"GetDate": false,
		}

		t.Logf("Found methods in test2.asp:")
		for _, m := range res.MethodInfos {
			name, _ := m[string(symodels.MethodName)].(string)
			t.Logf(" - %s (Line %v)", name, m[string(symodels.MethodStart)])
			if _, ok := expectedMethods[name]; ok {
				expectedMethods[name] = true
			}
		}

		for name, found := range expectedMethods {
			if !found {
				t.Errorf("Method '%s' not found in test2.asp", name)
			}
		}
	})
}
