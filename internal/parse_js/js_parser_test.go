package parse_js

import "testing"

func TestJavaScriptParser(t *testing.T) {
	src := []byte(`
import x from "m";
class A { m(){ helper(); } }
function helper(){ return 1 }
`)
	p := NewJavaScriptLanguageParser()
	r, err := p.ParseContent("a.js", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.ParsedInfo.MethodInfos) == 0 {
		t.Fatalf("no methods parsed")
	}
}
