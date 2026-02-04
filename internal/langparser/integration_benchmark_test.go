package langparser

import (
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

// TestMultiLanguageIntegration 多语言集成测试
func TestMultiLanguageIntegration(t *testing.T) {
	php := []byte(`<?php class C{ public function m(){ helper(); } } function helper(){}`)
	java := []byte(`class J{ void m(){ new J(); } }`)
	goSrc := []byte(`package a
func G(){ H() }
func H(){}`)
	cs := []byte(`class C{ void M(){ N(); } void N(){} }`)

	pphp := NewPHPLanguageParser()
	rphp, _ := pphp.ParseFile("a.php", php)
	pjava := NewJavaLanguageParser()
	rjava, _ := pjava.ParseFile("a.java", java)
	pgo := NewGoLanguageParser()
	rgo, _ := pgo.ParseFile("a.go", goSrc)
	pcs := NewCSharpLanguageParser()
	rcs, _ := pcs.ParseFile("a.cs", cs)

	infos := map[string]*symodels.ParsedInfo{
		"a.php":  rphp.ParsedInfo,
		"a.java": rjava.ParsedInfo,
		"a.go":   rgo.ParsedInfo,
		"a.cs":   rcs.ParsedInfo,
	}

	mb := NewMapBuilder()
	res := mb.BuildAllMaps(infos)
	if len(res.MethodIDToInfo) == 0 {
		t.Fatalf("expected methods across languages")
	}
}

// Benchmarks 性能基准
func BenchmarkParsePHP(b *testing.B) {
	src := []byte(`<?php function A(){ for($i=0;$i<100;$i++){ echo $i; } }`)
	p := NewPHPLanguageParser()
	for i := 0; i < b.N; i++ {
		p.ParseFile("bench.php", src)
	}
}
func BenchmarkParseJava(b *testing.B) {
	src := []byte(`class A{ void X(){ for(int i=0;i<100;i++){ System.out.println(i); } } }`)
	p := NewJavaLanguageParser()
	for i := 0; i < b.N; i++ {
		p.ParseFile("bench.java", src)
	}
}
func BenchmarkParseGo(b *testing.B) {
	src := []byte(`package a
func X(){ for i:=0; i<100; i++{} }`)
	p := NewGoLanguageParser()
	for i := 0; i < b.N; i++ {
		p.ParseFile("bench.go", src)
	}
}
func BenchmarkParseCSharp(b *testing.B) {
	src := []byte(`class A{ void X(){ for(int i=0;i<100;i++){ System.Console.WriteLine(i); } } }`)
	p := NewCSharpLanguageParser()
	for i := 0; i < b.N; i++ {
		p.ParseFile("bench.cs", src)
	}
}
func BenchmarkParseJavaScript(b *testing.B) {
	src := []byte(`import x from "m"; class A{ m(){ helper(); } } function helper(){}`)
	p := NewJavaScriptLanguageParser()
	for i := 0; i < b.N; i++ {
		p.ParseFile("bench.js", src)
	}
}
func BenchmarkParseTypeScript(b *testing.B) {
	src := []byte(`import x from "m"; class A{ m():void{ helper(); } } function helper():number{ return 1 }`)
	p := NewTypeScriptLanguageParser()
	for i := 0; i < b.N; i++ {
		p.ParseFile("bench.ts", src)
	}
}
func BenchmarkParsePython(b *testing.B) {
	src := []byte(`import os\nclass A:\n  def m(self):\n    helper()\ndef helper():\n  pass`)
	p := NewPythonLanguageParser()
	for i := 0; i < b.N; i++ {
		p.ParseFile("bench.py", src)
	}
}
func BenchmarkParseASPX(b *testing.B) {
	src := []byte(`<%@ Page Language="C#" %>\n<div><% var x=1; %><%= Now %><%# Eval("N") %></div>`)
	p := NewASPXLanguageParser()
	for i := 0; i < b.N; i++ {
		p.ParseFile("bench.aspx", src)
	}
}
func BenchmarkParseASP(b *testing.B) {
	src := []byte(`<%\nFunction A()\nB()\nEnd Function\nSub B()\nEnd Sub\n%>`)
	p := NewASPVBLanguageParser()
	for i := 0; i < b.N; i++ {
		p.ParseFile("bench.asp", src)
	}
}
