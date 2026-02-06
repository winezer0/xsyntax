package parse_js

import (
	"testing"
    "github.com/winezer0/xsyntax/symodels"
)

func TestJavaScriptParser(t *testing.T) {
	src := []byte(`
import x from "m";
class A { 
    m(p1, p2){ 
        helper(); 
        this.other();
    } 
}
function helper(){ return 1 }
const arrow = (a) => {
    helper();
}
helper(); // global call
`)
	p, err := NewJavaScriptLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("a.js", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}

    // Verify Methods
	if len(r.MethodInfos) == 0 {
		t.Fatalf("no methods parsed")
	}
    
    // Find method 'm'
    var methodM map[string]interface{}
    for _, m := range r.MethodInfos {
        if m[string(symodels.MethodName)] == "m" {
            methodM = m
            break
        }
    }
    
    if methodM == nil {
        t.Fatal("method 'm' not found")
    }
    
    // Check parameters of 'm'
    params, ok := methodM[string(symodels.MethodParams)].([]map[string]interface{})
    if !ok || len(params) != 2 {
        t.Fatalf("expected 2 params for 'm', got %v", params)
    }
    if params[0][string(symodels.ParamName)] != "p1" {
        t.Errorf("expected param p1, got %v", params[0])
    }

    // Check calls inside 'm'
    calls, ok := methodM[string(symodels.MethodCalled)].([]map[string]interface{})
    if !ok || len(calls) != 2 {
        t.Fatalf("expected 2 calls in 'm', got %d", len(calls))
    }
    
    foundHelper := false
    for _, c := range calls {
        if c[string(symodels.CallName)] == "helper" {
            foundHelper = true
        }
    }
    if !foundHelper {
        t.Error("call 'helper' not found in method 'm'")
    }

    // Verify Class linking
    if methodM[string(symodels.MethodClass)] != "A" {
        t.Errorf("method 'm' should belong to class 'A', got %v", methodM[string(symodels.MethodClass)])
    }
    
    // Verify Global Code
    var globalCode map[string]interface{}
    for _, m := range r.MethodInfos {
        if m[string(symodels.MethodName)] == symodels.GlobalCodeName {
            globalCode = m
            break
        }
    }
    
    if globalCode == nil {
        t.Fatal("global code not found")
    }
    
    globalCalls, ok := globalCode[string(symodels.MethodCalled)].([]map[string]interface{})
    if !ok || len(globalCalls) < 1 {
        t.Fatal("expected global calls")
    }
    
    foundGlobalHelper := false
    for _, c := range globalCalls {
        if c[string(symodels.CallName)] == "helper" {
            foundGlobalHelper = true
        }
    }
    if !foundGlobalHelper {
        t.Error("global call 'helper' not found")
    }
    
    // Verify Arrow Function
    foundArrow := false
    for _, m := range r.MethodInfos {
        if m[string(symodels.MethodName)] == "anonymous_arrow" {
            foundArrow = true
            // Check calls inside arrow
            calls, _ := m[string(symodels.MethodCalled)].([]map[string]interface{})
            if len(calls) != 1 {
                t.Errorf("expected 1 call in arrow function, got %d", len(calls))
            }
        }
    }
    if !foundArrow {
        t.Error("arrow function not found")
    }
}
