package parse_ts

import (
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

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
		name := c[string(symodels.ClassName)].(string)
		if name == "MyClass" {
			foundClass = true
		} else if name == "MyInterface" {
			foundInterface = true
			if _, ok := c[string(symodels.ClassIsInterface)]; !ok {
				t.Errorf("MyInterface should be marked as interface")
			}
		} else if name == "MyEnum" {
			foundEnum = true
			if _, ok := c[string(symodels.ClassIsEnum)]; !ok {
				t.Errorf("MyEnum should be marked as enum")
			}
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

	// 2. Check Methods & Return Types
	methods := r.MethodInfos
	foundMethod := false
	foundGlobalFunc := false

	for _, m := range methods {
		name := m[string(symodels.MethodName)].(string)
		if name == "myMethod" {
			foundMethod = true
			ret := m[string(symodels.MethodReturns)]
			if ret != "number" {
				t.Errorf("myMethod return type expected 'number', got '%v'", ret)
			}
			if paramsRaw, ok := m[string(symodels.MethodParams)].([]map[string]interface{}); ok {
				if len(paramsRaw) == 0 || paramsRaw[0][string(symodels.ParamName)] != "p" {
					t.Errorf("myMethod first param expected 'p'")
				}
			} else {
				t.Errorf("myMethod parameters not parsed")
			}
		} else if name == "globalFunc" {
			foundGlobalFunc = true
			ret := m[string(symodels.MethodReturns)]
			if ret != "void" {
				t.Errorf("globalFunc return type expected 'void', got '%v'", ret)
			}
			if paramsRaw, ok := m[string(symodels.MethodParams)].([]map[string]interface{}); ok {
				foundX := false
				for _, p := range paramsRaw {
					if p[string(symodels.ParamName)] == "x" {
						foundX = true
						break
					}
				}
				if !foundX {
					t.Errorf("globalFunc param 'x' not found")
				}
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
		name := v[string(symodels.VarName)].(string)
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
		name := m[string(symodels.MethodName)].(string)
		if name == "myMethod" {
			callsRaw := m[string(symodels.MethodCalledMethods)]
			if callsRaw != nil {
				calls := callsRaw.([]map[string]interface{})
				foundConsole := false
				for _, call := range calls {
					if call[string(symodels.CallName)] == "console.log" {
						foundConsole = true
						break
					}
				}
				if !foundConsole {
					t.Errorf("console.log call not found in myMethod")
				}
			} else {
				t.Errorf("no calls found in myMethod")
			}
		}
	}
}
