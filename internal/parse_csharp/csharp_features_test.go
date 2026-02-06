package parse_csharp

import (
	"testing"
)

func TestCSharpFeatures(t *testing.T) {
	src := []byte(`
using System;

// Top-level statement (C# 9.0+)
Console.WriteLine("Top level");

namespace MyNamespace {
    public class MyClass {
        private int myField;
        public string MyProperty { get; set; }

        public void MyMethod() {
            Console.WriteLine(myField);
            MyHelper();
        }

        private void MyHelper() {
        }
    }
}
`)

	p, err := NewCSharpLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	result, err := p.ParseContent("repro.cs", src)
	if err != nil {
		t.Fatalf("ParseContent failed: %v", err)
	}

	// 1. Verify Method-Class Association
	foundMethod := false
	for _, m := range result.MethodInfos {
		if m["name"] == "MyMethod" {
			foundMethod = true
			if m["struct_name"] != "MyClass" {
				t.Errorf("Expected MyMethod to belong to MyClass, got %v", m["struct_name"])
			}
			
			// 2. Verify Call Association
			calls, ok := m["calls"].([]string)
			if !ok {
				// Try checking if it's stored differently or not at all
				// The current implementation might not store calls inside method info directly
				// or use a different key like "called_methods" (which is []map[string]interface{})
				rawCalls, ok2 := m["called_methods"].([]map[string]interface{})
				if !ok2 {
					t.Errorf("MyMethod has no calls info")
				} else {
					foundCall := false
					for _, call := range rawCalls {
						if call["name"] == "MyHelper" {
							foundCall = true
							break
						}
					}
					if !foundCall {
						t.Errorf("MyMethod should call MyHelper")
					}
				}
			} else {
				// If it's a list of strings
				foundCall := false
				for _, call := range calls {
					if call == "MyHelper" {
						foundCall = true
						break
					}
				}
				if !foundCall {
					t.Errorf("MyMethod should call MyHelper")
				}
			}
		}
	}
	if !foundMethod {
		t.Error("MyMethod not found")
	}

	// 3. Verify Fields/Properties
	// Current implementation might put them in VariableInfos
	foundField := false
	foundProp := false
	for _, v := range result.VariableInfos {
		if v["name"] == "myField" {
			foundField = true
			// Ideally, we want to know it belongs to MyClass
		}
		if v["name"] == "MyProperty" {
			foundProp = true
		}
	}
	// Note: Current parser might not even capture class fields/properties in VariableInfos correctly
	// or might not associate them with the class.
	if !foundField {
		t.Error("myField not found")
	}
	if !foundProp {
		t.Error("MyProperty not found")
	}

	// 4. Verify Global/Top-level Calls
	// These should be captured as a method with special name "GLOBAL_CODE" or similar
	foundTopLevel := false
	for _, m := range result.MethodInfos {
		if m["name"] == "GLOBAL_CODE" || m["name"] == "TopLevel" { // adjust based on implementation
			calls, ok := m["called_methods"].([]map[string]interface{})
			if ok {
				for _, call := range calls {
					if call["name"] == "WriteLine" {
						foundTopLevel = true
						break
					}
				}
			}
		}
		if foundTopLevel {
			break
		}
	}
	// Also check if top-level code is captured as a "method" or similar container
	if !foundTopLevel {
		t.Error("Top-level Console.WriteLine call not found in GLOBAL_CODE")
	}
}
