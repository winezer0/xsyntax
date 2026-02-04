package syntaxutils

import (
	"github.com/winezer0/xsyntax/internal/parse_java"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestGetCalledMethodCodesAndFindCallers(t *testing.T) {
	src := []byte(`class A{ void main(){ helper(); } } class B{ static void helper(){} }`)
	p := parse_java.NewJavaLanguageParser()
	r, err := p.ParseContent("b.java", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	parsed := r.ParsedInfo
	if len(parsed.MethodInfos) < 2 {
		t.Fatalf("need two methods")
	}
	// locate main uniq id
	var mainID string
	for _, m := range parsed.MethodInfos {
		if n, _ := m[string(symodels.MethodName)].(string); n == "main" {
			mainID, _ = m[string(symodels.MethodUniqID)].(string)
		}
	}
	if mainID == "" {
		t.Fatalf("main id empty")
	}
	// called method codes should include helper
	snippets := GetCalleeMethodCodes(mainID, parsed)
	// content may be empty due to missing file path, but structure should exist
	if len(snippets) == 0 {
		t.Fatalf("expected called code snippets")
	}
	// build universe and find callers of helper
	infos := map[string]*symodels.ParsedInfo{"b.java": parsed}
	// identify helper id
	var helperID string
	// helper() may be in class methods, search both
	for _, m := range parsed.MethodInfos {
		if n, _ := m[string(symodels.MethodName)].(string); n == "helper" {
			helperID, _ = m[string(symodels.MethodUniqID)].(string)
		}
	}
	if helperID == "" {
		for _, c := range parsed.ClassInfos {
			if methods, ok := c[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
				for _, m := range methods {
					if n, _ := m[string(symodels.MethodName)].(string); n == "helper" {
						helperID, _ = m[string(symodels.MethodUniqID)].(string)
					}
				}
			}
		}
	}
	if helperID == "" {
		t.Fatalf("helper id empty")
	}
	callers := FindCaller(helperID, infos)
	if len(callers) == 0 {
		t.Fatalf("expected callers for helper")
	}
}
