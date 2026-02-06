package parse_py

import "testing"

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
		name := c.Name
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
		name := m.Name
		if name == "my_method" {
			foundMethod = true
			if len(m.Returns) == 0 || m.Returns[0].Type != "bool" {
				t.Errorf("my_method return type expected 'bool', got '%v'", m.Returns)
			}
			// Check calls
			foundPrint := false
			foundInternal := false
			for _, call := range m.CalledMethods {
				cname := call.Name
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
		} else if name == "global_func" {
			foundGlobalFunc = true
			if len(m.Returns) == 0 || m.Returns[0].Type != "None" {
				t.Errorf("global_func return type expected 'None', got '%v'", m.Returns)
			}
			// Check calls
			foundGlobalCall := false
			for _, call := range m.CalledMethods {
				if call.Name == "global_call" {
					foundGlobalCall = true
					break
				}
			}
			if !foundGlobalCall {
				t.Errorf("global_call not found in global_func")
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
	foundTypedVar := false

	for _, v := range vars {
		name := v.Name
		if name == "global_var" {
			foundGlobalVar = true
		} else if name == "typed_global" {
			foundTypedGlobal = true
		} else if name == "self.typed_var" {
			foundTypedVar = true
		}
	}
	if !foundGlobalVar {
		t.Errorf("global_var not found")
	}
	if !foundTypedGlobal {
		t.Errorf("typed_global not found")
	}
	if !foundTypedVar {
		t.Errorf("self.typed_var not found")
	}
}

func TestPythonClassMethodsLinked(t *testing.T) {
	src := []byte(`
class User:
    def __init__(self):
        self.name = "x"

    def say_hello(self):
        print("hi")
`)
	p, err := NewPythonLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	r, err := p.ParseContent("test2.py", src)
	if err != nil {
		t.Fatalf("parse err: %v", err)
	}
	if len(r.ClassInfos) == 0 {
		t.Fatalf("no classes parsed")
	}
	classFound := false
	methodInClass := false
	for _, c := range r.ClassInfos {
		if c.Name == "User" {
			classFound = true
			if len(c.Methods) == 0 {
				t.Fatalf("User methods empty")
			}
			for _, m := range c.Methods {
				if m.Name == "say_hello" {
					methodInClass = true
					if m.Class != "User" {
						t.Fatalf("method class mismatch: %v", m.Class)
					}
					if m.FullName != "User.say_hello" {
						t.Fatalf("method fullname mismatch: %v", m.FullName)
					}
				}
			}
		}
	}
	if !classFound {
		t.Fatalf("User class not found")
	}
	if !methodInClass {
		t.Fatalf("say_hello not linked to class")
	}
	methodClassSet := false
	for _, m := range r.MethodInfos {
		if m.Name == "say_hello" {
			methodClassSet = true
			if m.Class != "User" {
				t.Fatalf("methodInfos class mismatch: %v", m.Class)
			}
		}
	}
	if !methodClassSet {
		t.Fatalf("say_hello not found in methodInfos")
	}
}
