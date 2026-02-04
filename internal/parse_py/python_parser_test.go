package parse_py

import "testing"

func TestPythonParser(t *testing.T) {
	src := []byte(`
import os
class A:
  def m(self):
    helper()
def helper():
  pass
`)
	p := NewPythonLanguageParser()
	r, err := p.ParseContent("a.py", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.ParsedInfo.MethodInfos) == 0 {
		t.Fatalf("no methods parsed")
	}
}
