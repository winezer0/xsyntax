package langparser

import (
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestAllParsersProvideLineNumbers(t *testing.T) {
	cases := []struct {
		name   string
		parser LanguageParser
		code   []byte
		file   string
	}{
		{"php", NewPHPLanguageParser(), []byte("<?php\nfunction a(){return 1;}\n"), "ln.php"},
		{"java", NewJavaLanguageParser(), []byte("class A{ void a(){ } }"), "ln.java"},
		{"go", NewGoLanguageParser(), []byte("package a\nfunc A(){ }"), "ln.go"},
		{"csharp", NewCSharpLanguageParser(), []byte("class A{ void A(){ } }"), "ln.cs"},
		{"javascript", NewJavaScriptLanguageParser(), []byte("function a(){ }"), "ln.js"},
		{"typescript", NewTypeScriptLanguageParser(), []byte("function a():void{ }"), "ln.ts"},
		{"python", NewPythonLanguageParser(), []byte("def a():\n  pass\n"), "ln.py"},
		{"aspx", NewASPXLanguageParser(), []byte("<%@ Page Language=\"C#\" %>\n<% var x=1; %>"), "ln.aspx"},
		{"asp", NewASPVBLanguageParser(), []byte("<%\nFunction A()\nEnd Function\n%>"), "ln.asp"},
	}
	for _, c := range cases {
		r, err := c.parser.ParseFile(c.file, c.code)
		if err != nil {
			t.Fatalf("%s parse err: %v", c.name, err)
		}
		// check global methods and class methods if present
		for _, m := range r.ParsedInfo.MethodInfos {
			s, sOk := m[string(symodels.MethodStart)].(int)
			e, eOk := m[string(symodels.MethodEnd)].(int)
			if !sOk || !eOk || s <= 0 || e < s {
				t.Fatalf("%s method has no valid line info", c.name)
			}
		}
		for _, cls := range r.ParsedInfo.ClassInfos {
			cs, csOk := cls[string(symodels.ClassStart)].(int)
			ce, ceOk := cls[string(symodels.ClassEnd)].(int)
			if !csOk || !ceOk || cs <= 0 || ce < cs {
				t.Fatalf("%s class has no valid line info", c.name)
			}
			if methods, ok := cls[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
				for _, m := range methods {
					s, sOk := m[string(symodels.MethodStart)].(int)
					e, eOk := m[string(symodels.MethodEnd)].(int)
					if !sOk || !eOk || s <= 0 || e < s {
						t.Fatalf("%s class method has no valid line info", c.name)
					}
				}
			}
		}
	}
}
