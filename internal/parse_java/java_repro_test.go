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
	var myMethod *symodels.MethodInfo
	for i := range r.MethodInfos {
		if r.MethodInfos[i].Name == "myMethod" {
			myMethod = &r.MethodInfos[i]
			break
		}
	}
	if myMethod == nil {
		t.Fatal("myMethod not found")
	}

	// Check if MethodClass is set
	if myMethod.Class != "MyClass" {
		t.Errorf("Method-Class linkage failed. Expected 'MyClass', got '%v'", myMethod.Class)
	}

	// 2. Check Explicit Constructor Invocations
	var constructor *symodels.MethodInfo
	for i := range r.MethodInfos {
		if r.MethodInfos[i].Name == "MyClass" && !isConstructorWithParam(r.MethodInfos[i]) {
			constructor = &r.MethodInfos[i]
			break
		}
	}
	// Need helper to distinguish constructors.
	// The first one has 0 params.

	if constructor != nil {
		foundThis := false
		for _, c := range constructor.CalledMethods {
			if c.Name == "this" {
				foundThis = true
				break
			}
		}
		if !foundThis {
			t.Errorf("Explicit constructor invocation 'this(10)' not captured. Found calls: %v", constructor.CalledMethods)
		}
	}

	// 3. Check Field Initializer Calls
	// These might be in GlobalCode or attached to class?
	// Current logic might miss them or put them nowhere.
	foundCalcX := false
	// Check all methods including global
	for _, m := range r.MethodInfos {
		for _, c := range m.CalledMethods {
			if c.Name == "calculateX" {
				foundCalcX = true
				break
			}
		}
	}
	if !foundCalcX {
		t.Error("Field initializer call 'calculateX()' not captured anywhere")
	}
}

func isConstructorWithParam(m symodels.MethodInfo) bool {
	return len(m.Params) > 0
}
