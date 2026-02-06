package parse_java

import (
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestJavaParserRepro(t *testing.T) {
	src := []byte(`
package com.example;

public class MyClass {
    private int x = calculateX(); // Field initializer call

    public MyClass() {
        this(10); // Explicit constructor invocation
    }

    public MyClass(int v) {
        super(); // Super invocation
        this.x = v;
    }

    public void myMethod() {
        helper();
        System.out.println("Hello");
    }

    private int calculateX() {
        return 42;
    }
    
    static {
        staticHelper(); // Static block call
    }
}
`)

	p, err := NewJavaLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("MyClass.java", src)
	if err != nil {
		t.Fatalf("ParseContent failed: %v", err)
	}

	// 1. Check Method-Class Linkage
	// Find myMethod
	var myMethod map[string]interface{}
	for _, m := range r.MethodInfos {
		if m[string(symodels.MethodName)] == "myMethod" {
			myMethod = m
			break
		}
	}
	if myMethod == nil {
		t.Fatal("myMethod not found")
	}

	// Check if MethodClass is set
	if cls, ok := myMethod[string(symodels.MethodClass)]; !ok || cls != "MyClass" {
		t.Errorf("Method-Class linkage failed. Expected 'MyClass', got '%v'", cls)
	}

	// 2. Check Explicit Constructor Invocations
	var constructor map[string]interface{}
	for _, m := range r.MethodInfos {
		if m[string(symodels.MethodName)] == "MyClass" && !isConstructorWithParam(m) {
			constructor = m
			break
		}
	}
    // Need helper to distinguish constructors. 
    // The first one has 0 params.
    
    if constructor != nil {
        calls, _ := constructor[string(symodels.MethodCalled)].([]map[string]interface{})
        foundThis := false
        for _, c := range calls {
            if c["name"] == "this" {
                foundThis = true
                break
            }
        }
        if !foundThis {
            t.Errorf("Explicit constructor invocation 'this(10)' not captured. Found calls: %v", calls)
        }
    }

	// 3. Check Field Initializer Calls
    // These might be in GlobalCode or attached to class?
    // Current logic might miss them or put them nowhere.
    foundCalcX := false
    // Check all methods including global
    for _, m := range r.MethodInfos {
        calls, _ := m[string(symodels.MethodCalled)].([]map[string]interface{})
        for _, c := range calls {
            if c["name"] == "calculateX" {
                foundCalcX = true
                break
            }
        }
    }
    if !foundCalcX {
        t.Error("Field initializer call 'calculateX()' not captured anywhere")
    }
}

func isConstructorWithParam(m map[string]interface{}) bool {
    params, ok := m[string(symodels.MethodParams)].([]map[string]interface{})
    return ok && len(params) > 0
}
