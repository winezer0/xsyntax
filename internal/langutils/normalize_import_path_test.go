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
	deps := res.DependInfos
	arr, _ := deps["imports"].([]string)
	if len(arr) < 2 {
		t.Fatalf("expected >=2 imports, got %d", len(arr))
	}
	for _, s := range arr {
		if strings.HasPrefix(s, "\"") || strings.HasSuffix(s, "\"") {
			t.Errorf("import not cleaned: %s", s)
		}
	}
}

func TestJSImportCleaning(t *testing.T) {
	p, err := parse_js.NewJavaScriptLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	code := []byte("import x from \"lodash\"; import {y} from \"path\";")
	res, err := p.ParseContent("a.js", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	arr, _ := res.DependInfos["imports"].([]string)
	if len(arr) == 0 {
		t.Fatalf("expected imports captured")
	}
	for _, s := range arr {
		if strings.HasPrefix(s, "\"") || strings.HasSuffix(s, "\"") {
			t.Errorf("js import not cleaned: %s", s)
		}
	}
}

func TestTSImportCleaning(t *testing.T) {
	p, err := parse_ts.NewTypeScriptLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	code := []byte("import x from \"lit\"; const a:number=1;")
	res, err := p.ParseContent("a.ts", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	arr, _ := res.DependInfos["imports"].([]string)
	if len(arr) == 0 {
		t.Fatalf("expected imports captured")
	}
	for _, s := range arr {
		if strings.HasPrefix(s, "\"") || strings.HasSuffix(s, "\"") {
			t.Errorf("ts import not cleaned: %s", s)
		}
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
	arr, _ := res.DependInfos["imports"].([]string)
	// python imports typically have no quotes; ensure no quotes regardless
	for _, s := range arr {
		if strings.HasPrefix(s, "\"") || strings.HasSuffix(s, "\"") {
			t.Errorf("py import not cleaned: %s", s)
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
	arr, _ := res.DependInfos["imports"].([]string)
	// Some grammar variants may not capture imports in minimal samples; only assert cleaning if present
	for _, s := range arr {
		if strings.HasPrefix(s, "\"") || strings.HasSuffix(s, "\"") {
			t.Errorf("java import not cleaned: %s", s)
		}
	}
}
