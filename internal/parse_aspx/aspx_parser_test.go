package parse_aspx

import (
	"github.com/winezer0/xsyntax/symodels"
	"testing"
)

func TestASPXSyntaxParserBlocks(t *testing.T) {
	src := []byte(`
<%@ Page Language="C#" %>
<html>
<body>
<% int x = 1; %>
</body>
</html>
`)
	p, err := NewASPXLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("page.parse_aspx", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.MethodInfos) == 0 {
		t.Fatalf("expected code blocks parsed")
	}
	// 严格模式下包含 snippet
	foundSnippet := false
	for _, m := range r.MethodInfos {
		if _, ok := m[string(symodels.MethodSnippet)]; ok {
			foundSnippet = true
			break
		}
	}
	if !foundSnippet {
		t.Fatalf("expected snippet in strict mode")
	}
}
