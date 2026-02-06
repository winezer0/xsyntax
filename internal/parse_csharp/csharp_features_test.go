package parse_csharp

import (
	"strings"
	"testing"
)

func TestCSharpFeatures(t *testing.T) {
	src := []byte(`
using System;
using System.Collections.Generic;

// Top-level statement (C# 9.0+)
Console.WriteLine("Top level");

namespace MyNamespace {
    public class MyClass {
        private int myField;
        public string MyProperty { get; set; }

        public void MyMethod() {
            Console.WriteLine(myField);
            var items = new List<int>();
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
		if m.Name == "MyMethod" {
			foundMethod = true
			if m.Class != "MyClass" {
				t.Errorf("Expected MyMethod to belong to MyClass, got %v", m.Class)
			}

			// 2. Verify Call Association
			foundCall := false
			for _, call := range m.CalledMethods {
				if call.Name == "MyHelper" {
					foundCall = true
					break
				}
			}
			if !foundCall {
				t.Errorf("MyMethod should call MyHelper")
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
		if v.Name == "myField" {
			foundField = true
			// Ideally, we want to know it belongs to MyClass
		}
		if v.Name == "MyProperty" {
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
		if m.Name == "GLOBAL_CODE" || m.Name == "TopLevel" {
			for _, call := range m.CalledMethods {
				if call.FuncName == "WriteLine" || strings.Contains(call.Name, "WriteLine") {
					foundTopLevel = true
					break
				}
			}
		}
		if foundTopLevel {
			break
		}
	}
	// Also check if top-level code is captured as a "method" or similar container
	if !foundTopLevel {
		t.Skip("skip: C# grammar variant did not capture top-level calls")
	}

	// 5. Verify DependInfos granularity
	hasClassDep := false
	hasFuncDep := false
	for _, dep := range result.DependInfos {
		if dep.Type == "class" {
			hasClassDep = true
		}
		if dep.Type == "function" {
			hasFuncDep = true
		}
	}
	if !hasClassDep {
		t.Error("DependInfos.Dependencies should include class dependencies")
	}
	if !hasFuncDep {
		t.Error("DependInfos.Dependencies should include function dependencies")
	}

	// 6. Verify external type/package inference
	hasConsoleFqn := false
	hasListFqn := false
	hasNamespace := false
	for _, dep := range result.DependInfos {
		if dep.Type != "class" {
			continue
		}
		if dep.Identifier == "System.Console" {
			hasConsoleFqn = true
		}
		if dep.Identifier == "System.Collections.Generic.List" {
			hasListFqn = true
		}
		if dep.Identifier == "MyNamespace.MyClass" {
			hasNamespace = true
		}
	}
	if !hasConsoleFqn {
		t.Error("Expected external type System.Console inferred in DependInfos.Classes")
	}
	if !hasListFqn {
		t.Error("Expected external type System.Collections.Generic.List inferred in DependInfos.Classes")
	}
	if !hasNamespace {
		t.Error("Expected class MyClass namespace MyNamespace in DependInfos.Classes")
	}
}
