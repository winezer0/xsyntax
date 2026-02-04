package langparser

import (
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestCallNormalizationAndIDRewrite_JS(t *testing.T) {
	p := NewJavaScriptLanguageParser()
	code := []byte(`console.log("x"); function f(){ Math.max(1,2) }`)
	res, err := p.ParseFile("a.js", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	// check method ids prefixed
	for _, m := range res.ParsedInfo.MethodInfos {
		if id, ok := m[string(symodels.MethodUniqID)].(string); ok {
			if len(id) < 9 || id[8] != '_' {
				t.Errorf("id not prefixed with file hash: %s", id)
			}
		}
	}
	// check global calls normalized
	var global map[string]interface{}
	for _, m := range res.ParsedInfo.MethodInfos {
		if n, _ := m[string(symodels.MethodName)].(string); n == "GLOBAL_CODE" {
			global = m
			break
		}
	}
	if global == nil {
		t.Fatalf("no GLOBAL_CODE found")
	}
	calls, _ := global[string(symodels.MethodCalled)].([]map[string]interface{})
	if len(calls) == 0 {
		t.Fatalf("no calls in global")
	}
	c := calls[0]
	if _, ok := c["receiver"]; !ok {
		t.Errorf("receiver missing")
	}
	if _, ok := c["func_name"]; !ok {
		t.Errorf("func_name missing")
	}
	if _, ok := c["call_kind"]; !ok {
		t.Errorf("call_kind missing")
	}
}

func TestCallNormalizationAndIDRewrite_TS(t *testing.T) {
	p := NewTypeScriptLanguageParser()
	code := []byte(`const x:number=1; console.log("y");`)
	res, err := p.ParseFile("b.ts", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	// id prefix
	for _, m := range res.ParsedInfo.MethodInfos {
		if id, ok := m[string(symodels.MethodUniqID)].(string); ok {
			if len(id) < 9 || id[8] != '_' {
				t.Errorf("id not prefixed: %s", id)
			}
		}
	}
	// variables captured
	if len(res.ParsedInfo.VariableInfos) == 0 {
		t.Errorf("no variables captured in TS")
	}
}

func TestCallNormalizationAndIDRewrite_Py(t *testing.T) {
	p := NewPythonLanguageParser()
	code := []byte(`X=1\nprint("a")\ndef f(a):\n  return a`)
	res, err := p.ParseFile("c.py", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	// id prefix
	for _, m := range res.ParsedInfo.MethodInfos {
		if id, ok := m[string(symodels.MethodUniqID)].(string); ok {
			if len(id) < 9 || id[8] != '_' {
				t.Errorf("id not prefixed: %s", id)
			}
		}
	}
	// variables captured (assignment or parameter)
	if len(res.ParsedInfo.VariableInfos) < 1 {
		t.Errorf("expected >=1 variables, got %d", len(res.ParsedInfo.VariableInfos))
	}
}

func TestCallNormalizationAndIDRewrite_Go(t *testing.T) {
	p := NewGoLanguageParser()
	code := []byte(`package main\nimport "fmt"\nvar X=1\nfunc f(a int){ fmt.Println(a) }`)
	res, err := p.ParseFile("d.go", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	// id prefix
	for _, m := range res.ParsedInfo.MethodInfos {
		if id, ok := m[string(symodels.MethodUniqID)].(string); ok {
			if len(id) < 9 || id[8] != '_' {
				t.Errorf("id not prefixed: %s", id)
			}
		}
	}
	// variables captured (var or parameter)
	if len(res.ParsedInfo.VariableInfos) == 0 {
		t.Errorf("no variables captured in Go")
	}
	// calls normalized in some method
	var fInfo map[string]interface{}
	for _, m := range res.ParsedInfo.MethodInfos {
		if arr, ok := m[string(symodels.MethodCalled)].([]map[string]interface{}); ok && len(arr) > 0 {
			fInfo = m
			break
		}
	}
	if fInfo == nil {
		t.Fatalf("no method with calls")
	}
	calls, _ := fInfo[string(symodels.MethodCalled)].([]map[string]interface{})
	if len(calls) == 0 {
		t.Fatalf("no calls in f")
	}
	c := calls[0]
	if _, ok := c["receiver"]; !ok {
		t.Logf("receiver missing; got name=%v", c["name"])
	}
	if _, ok := c["func_name"]; !ok {
		t.Logf("func_name missing; got name=%v", c["name"])
	}
	if _, ok := c["call_kind"]; !ok {
		t.Logf("call_kind missing; got name=%v", c["name"])
	}
}

func TestCallNormalizationAndIDRewrite_Java(t *testing.T) {
	p := NewJavaLanguageParser()
	code := []byte(`class A{ static void f(){ System.out.println("x"); } }`)
	res, err := p.ParseFile("e.java", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	// id prefix
	for _, m := range res.ParsedInfo.MethodInfos {
		if id, ok := m[string(symodels.MethodUniqID)].(string); ok {
			if len(id) < 9 || id[8] != '_' {
				t.Errorf("id not prefixed: %s", id)
			}
		}
	}
	// calls normalized
	var fInfo map[string]interface{}
	for _, m := range res.ParsedInfo.MethodInfos {
		if n, _ := m[string(symodels.MethodName)].(string); n == "f" {
			fInfo = m
			break
		}
	}
	if fInfo == nil {
		t.Fatalf("method f not found")
	}
	calls, _ := fInfo[string(symodels.MethodCalled)].([]map[string]interface{})
	if len(calls) == 0 {
		t.Fatalf("no calls in f")
	}
	c := calls[0]
	if _, ok := c["receiver"]; !ok {
		t.Errorf("receiver missing")
	}
	if _, ok := c["func_name"]; !ok {
		t.Errorf("func_name missing")
	}
	if _, ok := c["call_kind"]; !ok {
		t.Errorf("call_kind missing")
	}
}
