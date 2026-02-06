package parse_ts

import (
	"testing"
)

func TestTypeScriptParserLight(t *testing.T) {
	src := []byte(`
import x from "m";
class A { m(){ helper(); } }
function helper(){ return 1 }
`)
	p, err := NewTypeScriptLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("a.ts", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.MethodInfos) == 0 {
		t.Fatalf("no methods parsed")
	}
}
