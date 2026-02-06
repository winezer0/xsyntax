package langsparser

import (
	"path/filepath"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestParsePythonPkg(t *testing.T) {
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

	path := filepath.Join(testDataDir, "test2.py")
	res, err := parser.parseFile(path)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if res == nil {
		t.Fatal("Result is nil")
	}

	foundClass := false
	for _, c := range res.ClassInfos {
		if c.Name == "Person" {
			foundClass = true
			if c.Pkg != "test2" {
				t.Errorf("Expected class pkg test2, got %s", c.Pkg)
			}
			break
		}
	}
	if !foundClass {
		t.Error("Class 'Person' not found")
	}
}
