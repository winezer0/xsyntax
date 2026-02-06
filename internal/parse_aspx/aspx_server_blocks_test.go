package parse_aspx

import (
	"testing"
)

func TestASPXServerBlocksTypes(t *testing.T) {
	src := []byte(`
<%@ Page Language="C#" Inherits="WebApp.Page" %>
<div>
<% var x = 1; %>
<%= DateTime.Now %>
<%# Eval("Name") %>
</div>
`)
	p, err := NewASPXLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("page.parse_aspx", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.MethodInfos) < 3 {
		t.Fatalf("expected server blocks parsed")
	}
	dep := p.analyzeDependentInfos(src)
	foundInherit := false
	for _, item := range dep {
		if item.Type == "inherit" && item.Identifier == "WebApp.Page" {
			foundInherit = true
			break
		}
	}
	if !foundInherit {
		t.Fatalf("inherits not captured")
	}
}

func TestASPXMalformedBlock(t *testing.T) {
	src := []byte(`<div><% if(true){ %>ok</div>`)
	p, err := NewASPXLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("bad.parse_aspx", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.MethodInfos) == 0 {
		t.Fatalf("should still capture blocks conservatively")
	}
}
