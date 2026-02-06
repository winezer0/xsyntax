package parse_asp

import "testing"

func TestASPVBParser(t *testing.T) {
	src := []byte(`
<%
Function A()
  B()
End Function

Sub B()
End Sub
%>
`)
	p, err := NewASPVBLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("page.parse_asp", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.MethodInfos) < 2 {
		t.Fatalf("expected at least two methods, got %d", len(r.MethodInfos))
	}
}
