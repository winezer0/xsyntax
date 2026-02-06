package parse_aspx

import (
	"github.com/winezer0/xsyntax/symodels"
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
	if dep[string(symodels.DepsLanguage)] != "C#" {
		t.Fatalf("expected language C#")
	}
	if dep[string(symodels.DepsInherits)] != "WebApp.Page" {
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
