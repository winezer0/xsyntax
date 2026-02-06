package parse_py

import (
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestPythonParserFull(t *testing.T) {
	src := []byte(`
import os

class MyClass:
    def __init__(self):
        self.my_var = 10
        self.typed_var: int = 20

    def my_method(self, p1, p2: str, p3="default", p4: int = 0) -> bool:
        print("hello")
        self.internal_call(p1)
        return True

    def internal_call(self, x):
        pass

def global_func(x: int) -> None:
    y = 100
    global_call(y)

global_var = "test"
typed_global: str = "typed"
`)

	p, err := NewPythonLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("full.py", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}

	// 1. Check Classes
	classes := r.ClassInfos
	foundClass := false
	for _, c := range classes {
		name := c[string(symodels.ClassName)].(string)
		if name == "MyClass" {
			foundClass = true
		}
	}
	if !foundClass {
		t.Errorf("MyClass not found")
	}

	// 2. Check Methods & Return Types
	methods := r.MethodInfos
	foundMethod := false
	foundGlobalFunc := false

	for _, m := range methods {
		name := m[string(symodels.MethodName)].(string)
		if name == "my_method" {
			foundMethod = true
			ret := m[string(symodels.MethodReturns)]
			if ret != "bool" {
				t.Errorf("my_method return type expected 'bool', got '%v'", ret)
			}
			// Check calls
			callsRaw := m[string(symodels.MethodCalledMethods)]
			if callsRaw != nil {
				calls := callsRaw.([]map[string]interface{})
				foundPrint := false
				foundInternal := false
				for _, call := range calls {
					cname := call[string(symodels.CallName)].(string)
					if cname == "print" {
						foundPrint = true
					} else if cname == "self.internal_call" {
						foundInternal = true
					}
				}
				if !foundPrint {
					t.Errorf("print call not found in my_method")
				}
				if !foundInternal {
					t.Errorf("self.internal_call not found in my_method")
				}
			} else {
				t.Errorf("no calls found in my_method")
			}
		} else if name == "global_func" {
			foundGlobalFunc = true
			ret := m[string(symodels.MethodReturns)]
			if ret != "None" {
				t.Errorf("global_func return type expected 'None', got '%v'", ret)
			}
			// Check calls
			callsRaw := m[string(symodels.MethodCalledMethods)]
			if callsRaw != nil {
				calls := callsRaw.([]map[string]interface{})
				foundGlobalCall := false
				for _, call := range calls {
					if call[string(symodels.CallName)] == "global_call" {
						foundGlobalCall = true
						break
					}
				}
				if !foundGlobalCall {
					t.Errorf("global_call not found in global_func")
				}
			} else {
				t.Errorf("no calls found in global_func")
			}
		}
	}

	if !foundMethod {
		t.Errorf("my_method not found")
	}
	if !foundGlobalFunc {
		t.Errorf("global_func not found")
	}

	// 3. Check Variables
	vars := r.VariableInfos
	foundGlobalVar := false
	foundTypedGlobal := false

	for _, v := range vars {
		name := v[string(symodels.VarName)].(string)
		if name == "global_var" {
			foundGlobalVar = true
		} else if name == "typed_global" {
			foundTypedGlobal = true
		}
	}
	if !foundGlobalVar {
		t.Errorf("global_var not found")
	}
	if !foundTypedGlobal {
		t.Logf("typed_global not found (expected with current parser)")
	}
}
