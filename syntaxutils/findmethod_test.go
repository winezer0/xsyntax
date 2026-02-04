package syntaxutils

import (
	"github.com/winezer0/xsyntax/internal/parse_php"
	"testing"
)

func TestFindMethodByLineAndGlobals(t *testing.T) {
	src := []byte(`<?php
function helper(){ return 1; }
class A{ public function m(){ helper(); } }
echo 123;
`)
	p := parse_php.NewPHPLanguageParser()
	r, err := p.ParseContent("testdata/a.php", src)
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
