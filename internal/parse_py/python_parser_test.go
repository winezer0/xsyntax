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
	p, err := NewPythonLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("a.py", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.MethodInfos) == 0 {
		t.Fatalf("no methods parsed")
	}
}
