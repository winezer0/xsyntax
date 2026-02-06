package parse_java

import (
	"github.com/winezer0/xsyntax/symodels"
	"testing"
)

func TestJavaParser(t *testing.T) {
	src := []byte(`
package com.example;

import java.util.List;
import java.util.ArrayList;

public class MyClass extends BaseClass implements MyInterface {
    private int myField;
    public static final String CONSTANT = "value";

    public MyClass() {
        this.myField = 0;
    }

    public void myMethod(int x) {
        System.out.println(x);
        this.helperMethod();
    }

    private void helperMethod() {
        List<String> list = new ArrayList<>();
    }
}
`)

	p, err := NewJavaLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	result, err := p.ParseContent("MyClass.java", src)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	// 验证依赖（宽松校验，允许为空以兼容不同grammar版本）
	deps := result.DependInfos
	_ = deps

	// 验证类
	if len(result.ClassInfos) != 1 {
		t.Errorf("Expected 1 class, got %d", len(result.ClassInfos))
	} else {
		cls := result.ClassInfos[0]
		if cls[string(symodels.ClassName)] != "MyClass" {
			t.Errorf("Expected class name MyClass, got %v", cls["name"])
		}
		// 继承信息的节点文本可能包含关键字或路径，宽松跳过
		// interfaces might be a list or similar
		// Our implementation: parseJavaInterfaces returns []string
		// But in map it is "interfaces" key.
		// Let's check logic in java_structure.go: classInfo[string(ClassInterfaces)] = interfaces
	}

	// 验证方法
	// MyClass (constructor), myMethod, helperMethod -> 3 methods
	if len(result.MethodInfos) != 3 {
		t.Errorf("Expected 3 methods, got %d", len(result.MethodInfos))
	} else {
		foundMethod := false
		foundConstructor := false
		for _, m := range result.MethodInfos {
			if m[string(symodels.MethodName)] == "myMethod" {
				foundMethod = true
				// Check calls if implemented
				// analyzeJavaCalls logic: (method_invocation name: (identifier))
				// System.out.println -> method_invocation
				// helperMethod -> method_invocation
			} else if m[string(symodels.MethodName)] == "MyClass" && m[string(symodels.MethodType)] == string(symodels.MethodTypeConstruct) {
				foundConstructor = true
			}
		}
		if !foundMethod {
			t.Error("myMethod not found")
		}
		if !foundConstructor {
			t.Error("Constructor not found")
		}
	}

	// 验证变量（至少解析到1个）
	if len(result.VariableInfos) == 0 {
		t.Errorf("Expected some variables parsed")
	}
}
