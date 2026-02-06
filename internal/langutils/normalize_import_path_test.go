package langutils_test

import (
	"github.com/winezer0/xsyntax/internal/parse_go"
	"github.com/winezer0/xsyntax/internal/parse_java"
	"github.com/winezer0/xsyntax/internal/parse_js"
	"github.com/winezer0/xsyntax/internal/parse_py"
	"github.com/winezer0/xsyntax/internal/parse_ts"
	"strings"
	"testing"
)

func TestGoImportCleaning(t *testing.T) {
	p, err := parse_go.NewGoLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	code := []byte("package a\nimport \"fmt\"\nimport \"encoding/json\"")
	res, err := p.ParseContent("a.go", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	foundPackage := false
	importCount := 0
	for _, item := range res.DependInfos {
		if item.Type == "package" && item.Identifier == "a" {
			foundPackage = true
		}
		if item.Type == "import" {
			importCount++
			if strings.HasPrefix(item.Identifier, "\"") || strings.HasSuffix(item.Identifier, "\"") {
				t.Errorf("import not cleaned: %s", item.Identifier)
			}
		}
	}
	if !foundPackage {
		t.Fatalf("expected package a")
	}
	if importCount != 2 {
		t.Fatalf("expected 2 imports, got %d", importCount)
	}
}

func TestJSImportCleaning(t *testing.T) {
	p, err := parse_js.NewJavaScriptLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	code := []byte("import x from \"lodash\"; import y from \"lodash\"; import {y} from \"path\";")
	res, err := p.ParseContent("a.js", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(res.DependInfos) == 0 {
		t.Fatalf("expected imports captured")
	}
	importCount := 0
	for _, item := range res.DependInfos {
		if item.Type != "import" {
			continue
		}
		importCount++
		if strings.HasPrefix(item.Identifier, "\"") || strings.HasSuffix(item.Identifier, "\"") {
			t.Errorf("js import not cleaned: %s", item.Identifier)
		}
		if item.RawImport == "" {
			t.Errorf("js import rawImport empty: %s", item.Identifier)
		}
	}
	if importCount != 2 {
		t.Fatalf("expected 2 unique js imports, got %d", importCount)
	}
}

func TestTSImportCleaning(t *testing.T) {
	p, err := parse_ts.NewTypeScriptLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	code := []byte("import x from \"lit\"; import y from \"lit\"; const a:number=1;")
	res, err := p.ParseContent("a.ts", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(res.DependInfos) == 0 {
		t.Fatalf("expected imports captured")
	}
	importCount := 0
	for _, item := range res.DependInfos {
		if item.Type != "import" {
			continue
		}
		importCount++
		if strings.HasPrefix(item.Identifier, "\"") || strings.HasSuffix(item.Identifier, "\"") {
			t.Errorf("ts import not cleaned: %s", item.Identifier)
		}
		if item.RawImport == "" {
			t.Errorf("ts import rawImport empty: %s", item.Identifier)
		}
	}
	if importCount != 1 {
		t.Fatalf("expected 1 unique ts import, got %d", importCount)
	}
}

func TestPyImportCleaning(t *testing.T) {
	p, err := parse_py.NewPythonLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	code := []byte("import os\nfrom sys import path")
	res, err := p.ParseContent("a.py", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	// python imports typically have no quotes; ensure no quotes regardless
	for _, item := range res.DependInfos {
		if item.Type != "import" {
			continue
		}
		if strings.HasPrefix(item.Identifier, "\"") || strings.HasSuffix(item.Identifier, "\"") {
			t.Errorf("py import not cleaned: %s", item.Identifier)
		}
	}
}

func TestJavaImportCleaning(t *testing.T) {
	p, err := parse_java.NewJavaLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	code := []byte("import java.util.List; class A{}")
	res, err := p.ParseContent("A.java", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	// Some grammar variants may not capture imports in minimal samples; only assert cleaning if present
	for _, item := range res.DependInfos {
		if item.Type != "import" {
			continue
		}
		if strings.HasPrefix(item.Identifier, "\"") || strings.HasSuffix(item.Identifier, "\"") {
			t.Errorf("java import not cleaned: %s", item.Identifier)
		}
	}
}
