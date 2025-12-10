package analyser

import (
	"testing"
)

func TestFindMethodByLineAndGlobals(t *testing.T) {
	src := []byte(`<?php
function helper(){ return 1; }
class A{ public function m(){ helper(); } }
echo 123;
`)
	p := NewPHPLanguageParser()
	r, err := p.ParseFile("testdata/a.php", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	parsed := r.ParsedInfo
	if len(parsed.MethodInfos) == 0 {
		t.Fatalf("no methods")
	}
	// pick a line inside helper()
	helper := FindMethodByLine(parsed, "", 2)
	if helper == nil {
		t.Fatalf("FindMethodByLine should find helper at line 2")
	}
	// global executable blocks should include echo line (4)
	blocks := GetGlobalExecutableBlocks(parsed)
	found := false
	for _, b := range blocks {
		if b.StartLine <= 4 && 4 <= b.EndLine {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected global block to cover echo line")
	}
}

func TestGetCalledMethodCodesAndFindCallers(t *testing.T) {
	src := []byte(`class A{ void main(){ helper(); } } class B{ static void helper(){} }`)
	p := NewJavaLanguageParser()
	r, err := p.ParseFile("b.java", src)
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
		if n, _ := m[string(MethodName)].(string); n == "main" {
			mainID, _ = m[string(MethodUniqID)].(string)
		}
	}
	if mainID == "" {
		t.Fatalf("main id empty")
	}
	// called method codes should include helper
	snippets := GetCalledMethodCodes(mainID, parsed)
	// content may be empty due to missing file path, but structure should exist
	if len(snippets) == 0 {
		t.Fatalf("expected called code snippets")
	}
	// build universe and find callers of helper
	infos := map[string]*ParsedInfo{"b.java": parsed}
	// identify helper id
	var helperID string
	// helper() may be in class methods, search both
	for _, m := range parsed.MethodInfos {
		if n, _ := m[string(MethodName)].(string); n == "helper" {
			helperID, _ = m[string(MethodUniqID)].(string)
		}
	}
	if helperID == "" {
		for _, c := range parsed.ClassInfos {
			if methods, ok := c[string(ClassMethods)].([]map[string]interface{}); ok {
				for _, m := range methods {
					if n, _ := m[string(MethodName)].(string); n == "helper" {
						helperID, _ = m[string(MethodUniqID)].(string)
					}
				}
			}
		}
	}
	if helperID == "" {
		t.Fatalf("helper id empty")
	}
	callers := FindCallers(helperID, infos)
	if len(callers) == 0 {
		t.Fatalf("expected callers for helper")
	}
}
