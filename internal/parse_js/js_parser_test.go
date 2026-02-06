package parse_js

import (
	"github.com/winezer0/xsyntax/symodels"
	"testing"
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
	var methodM *symodels.MethodInfo
	for i := range r.MethodInfos {
		if r.MethodInfos[i].Name == "m" {
			methodM = &r.MethodInfos[i]
			break
		}
	}

	if methodM == nil {
		t.Fatal("method 'm' not found")
	}

	// Check parameters of 'm'
	if len(methodM.Params) != 2 {
		t.Fatalf("expected 2 params for 'm', got %v", methodM.Params)
	}
	if methodM.Params[0].Name != "p1" {
		t.Errorf("expected param p1, got %v", methodM.Params[0])
	}

	// Check calls inside 'm'
	if len(methodM.CalledMethods) != 2 {
		t.Fatalf("expected 2 calls in 'm', got %d", len(methodM.CalledMethods))
	}

	foundHelper := false
	for _, c := range methodM.CalledMethods {
		if c.Name == "helper" {
			foundHelper = true
		}
	}
	if !foundHelper {
		t.Error("call 'helper' not found in method 'm'")
	}

	// Verify Class linking
	if methodM.Class != "A" {
		t.Errorf("method 'm' should belong to class 'A', got %v", methodM.Class)
	}
	var classA *symodels.ClassInfo
	for i := range r.ClassInfos {
		if r.ClassInfos[i].Name == "A" {
			classA = &r.ClassInfos[i]
			break
		}
	}
	if classA == nil {
		t.Fatal("class 'A' not found")
	}
	foundClassMethod := false
	for _, m := range classA.Methods {
		if m.Name == "m" {
			foundClassMethod = true
			if m.Class != "A" {
				t.Errorf("class method 'm' should have class 'A', got %v", m.Class)
			}
			if m.FullName != "A.m" {
				t.Errorf("class method 'm' fullName should be A.m, got %v", m.FullName)
			}
		}
	}
	if !foundClassMethod {
		t.Fatal("method 'm' not found in class 'A' methods")
	}

	// Verify Global Code
	var globalCode *symodels.MethodInfo
	for i := range r.MethodInfos {
		if r.MethodInfos[i].Name == symodels.GlobalCodeName {
			globalCode = &r.MethodInfos[i]
			break
		}
	}

	if globalCode == nil {
		t.Fatal("global code not found")
	}
	if globalCode.Class != "" {
		t.Fatalf("global code should not belong to a class, got %v", globalCode.Class)
	}
	if globalCode.FullName != symodels.GlobalCodeName {
		t.Fatalf("expected global fullName %s, got %v", symodels.GlobalCodeName, globalCode.FullName)
	}

	if len(globalCode.CalledMethods) < 1 {
		t.Fatal("expected global calls")
	}

	foundGlobalHelper := false
	for _, c := range globalCode.CalledMethods {
		if c.Name == "helper" {
			foundGlobalHelper = true
		}
	}
	if !foundGlobalHelper {
		t.Error("global call 'helper' not found")
	}

	// Verify Arrow Function
	foundArrow := false
	for _, m := range r.MethodInfos {
		if m.Name == "anonymous_arrow" {
			foundArrow = true
			// Check calls inside arrow
			if len(m.CalledMethods) != 1 {
				t.Errorf("expected 1 call in arrow function, got %d", len(m.CalledMethods))
			}
		}
	}
	if !foundArrow {
		t.Error("arrow function not found")
	}
}
