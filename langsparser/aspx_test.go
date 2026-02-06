package langsparser

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestParseASPXFiles(t *testing.T) {
	// Setup
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata", "aspx")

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

	// Test case 1: test1.aspx
	t.Run("test1.aspx", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test1.aspx")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}

		if res == nil {
			t.Fatal("Result is nil")
		}

		if res.Lang != symodels.ASPX {
			t.Errorf("Expected Lang ASPX, got %s", res.Lang)
		}

		// Check methods (blocks)
		// Expected: script_block_1, code_block_1
		expectedMethods := map[string]bool{
			"script_block_1": false,
			"code_block_1":   false,
		}

		t.Logf("Found methods in test1.aspx:")
		for _, m := range res.MethodInfos {
			name := m.Name
			t.Logf(" - %s (Line %v)", name, m.Start)
			if _, ok := expectedMethods[name]; ok {
				expectedMethods[name] = true
			}
		}

		for name, found := range expectedMethods {
			if !found {
				t.Errorf("Method '%s' not found in test1.aspx", name)
			}
		}

		// Check deps
		foundLanguage := false
		foundCodeBehind := false
		for _, dep := range res.DependInfos {
			if dep.Type == "language" && dep.Identifier == "C#" {
				foundLanguage = true
			}
			if dep.Type == "codeBehind" && dep.Identifier == "test1.aspx.cs" {
				foundCodeBehind = true
			}
		}
		if !foundLanguage {
			t.Errorf("Expected language C#")
		}
		if !foundCodeBehind {
			t.Errorf("Expected codeBehind test1.aspx.cs")
		}
	})

	// Test case 2: test2.aspx
	t.Run("test2.aspx", func(t *testing.T) {
		path := filepath.Join(testDataDir, "test2.aspx")
		res, err := parser.parseFile(path)
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}

		if res == nil {
			t.Fatal("Result is nil")
		}

		// Check methods (blocks)
		// Expected: expr_1, bind_1, code_block_1
		foundExpr := false
		foundBind := false
		foundCode := false

		t.Logf("Found methods in test2.aspx:")
		for _, m := range res.MethodInfos {
			name := m.Name
			t.Logf(" - %s (Line %v)", name, m.Start)
			if strings.HasPrefix(name, "expr_") {
				foundExpr = true
			}
			if strings.HasPrefix(name, "bind_") {
				foundBind = true
			}
			if strings.HasPrefix(name, "code_block_") {
				foundCode = true
			}
		}

		if !foundExpr {
			t.Error("Expression block (<%= ... %>) not found")
		}
		if !foundBind {
			t.Error("Data binding block (<%# ... %>) not found")
		}
		if !foundCode {
			t.Error("Code render block (<% ... %>) not found")
		}

		// Check deps
		foundInherit := false
		foundMaster := false
		foundLanguage := false
		for _, dep := range res.DependInfos {
			if dep.Type == "inherit" && dep.Identifier == "MyBasePage" {
				foundInherit = true
			}
			if dep.Type == "master" && dep.Identifier == "~/Master.master" {
				foundMaster = true
			}
			if dep.Type == "language" && dep.Identifier == "VB" {
				foundLanguage = true
			}
		}
		if !foundInherit {
			t.Errorf("Expected inherits MyBasePage")
		}
		if !foundMaster {
			t.Errorf("Expected master ~/Master.master")
		}
		if !foundLanguage {
			t.Errorf("Expected language VB")
		}
	})
}
