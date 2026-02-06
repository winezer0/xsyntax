package parse_ts

import "testing"

func TestTypeScriptParserFull(t *testing.T) {
	src := []byte(`
import { foo } from "module";

interface MyInterface {
    prop: string;
}

enum MyEnum {
    A,
    B
}

class MyClass implements MyInterface {
    private myVar: number = 10;

    constructor() {
        this.myVar = 20;
    }

    public myMethod(p: string): number {
        console.log("hello");
        return this.myVar;
    }
}

function globalFunc(): void {
    const x: number = 100;
    globalCall(x);
}

const globalVar = "test";
`)

	p, err := NewTypeScriptLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("full.ts", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}

	// 1. Check Classes/Interfaces/Enums
	classes := r.ClassInfos
	foundClass := false
	foundInterface := false
	foundEnum := false

	for _, c := range classes {
		name := c.Name
		if name == "MyClass" {
			foundClass = true
		} else if name == "MyInterface" {
			foundInterface = true
			if !c.IsInterface {
				t.Errorf("MyInterface should be marked as interface")
			}
		} else if name == "MyEnum" {
			foundEnum = true
		}
	}

	if !foundClass {
		t.Errorf("MyClass not found")
	}
	if !foundInterface {
		t.Errorf("MyInterface not found")
	}
	if !foundEnum {
		t.Errorf("MyEnum not found")
	}
	foundClassMethods := false
	for _, c := range classes {
		if c.Name == "MyClass" {
			foundClassMethods = true
			hasConstructor := false
			hasMyMethod := false
			for _, m := range c.Methods {
				if m.Name == "constructor" && m.Class == "MyClass" {
					hasConstructor = true
				}
				if m.Name == "myMethod" && m.FullName == "MyClass.myMethod" {
					hasMyMethod = true
				}
			}
			if !hasConstructor {
				t.Errorf("MyClass constructor not linked")
			}
			if !hasMyMethod {
				t.Errorf("MyClass myMethod not linked")
			}
		}
	}
	if !foundClassMethods {
		t.Errorf("MyClass class methods not found")
	}

	// 2. Check Methods & Return Types
	methods := r.MethodInfos
	foundMethod := false
	foundGlobalFunc := false

	for _, m := range methods {
		name := m.Name
		if name == "myMethod" {
			foundMethod = true
			if m.Class != "MyClass" || m.FullName != "MyClass.myMethod" {
				t.Errorf("myMethod class/fullName mismatch: %v %v", m.Class, m.FullName)
			}
			if len(m.Returns) == 0 || m.Returns[0].Type != "number" {
				t.Errorf("myMethod return type expected 'number', got '%v'", m.Returns)
			}
			if len(m.Params) == 0 || m.Params[0].Name != "p" {
				t.Errorf("myMethod first param expected 'p'")
			}
		} else if name == "globalFunc" {
			foundGlobalFunc = true
			if len(m.Returns) == 0 || m.Returns[0].Type != "void" {
				t.Errorf("globalFunc return type expected 'void', got '%v'", m.Returns)
			}
			if len(m.Params) != 0 {
				t.Errorf("globalFunc should have no params, got %d", len(m.Params))
			}
		}
	}

	if !foundMethod {
		t.Errorf("myMethod not found")
	}
	if !foundGlobalFunc {
		t.Errorf("globalFunc not found")
	}

	// 3. Check Variables
	vars := r.VariableInfos
	foundVar := false
	for _, v := range vars {
		name := v.Name
		if name == "globalVar" {
			foundVar = true
		} else if name == "x" {
			// Local var in function
		}
	}
	if !foundVar {
		t.Errorf("globalVar not found")
	}

	// 4. Check Global Calls (globalCall(x))
	// globalCall is inside globalFunc, so it's NOT a top-level global call?
	// The parser logic says `isInsideFunctionOrClass` checks if parent is function/class.
	// So `globalCall(x)` inside `globalFunc` will be captured by `AnalyzeMethodInfos` as a called method of `globalFunc`.
	// `console.log` inside `myMethod` is also a called method.

	// Let's check calls inside myMethod
	for _, m := range methods {
		name := m.Name
		if name == "myMethod" {
			foundConsole := false
			for _, call := range m.CalledMethods {
				if call.Name == "console.log" {
					foundConsole = true
					break
				}
			}
			if !foundConsole {
				t.Errorf("console.log call not found in myMethod")
			}
		}
	}
}
