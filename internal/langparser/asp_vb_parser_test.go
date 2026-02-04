package langparser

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
	p := NewASPVBLanguageParser()
	r, err := p.ParseFile("page.asp", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.ParsedInfo.MethodInfos) < 2 {
		t.Fatalf("expected at least two methods, got %d", len(r.ParsedInfo.MethodInfos))
	}
}
