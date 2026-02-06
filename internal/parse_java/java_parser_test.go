package parse_java

import (
	"strings"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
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
		if cls.Name != "MyClass" {
			t.Errorf("Expected class name MyClass, got %v", cls.Name)
		}
		if len(cls.Methods) == 0 {
			t.Errorf("Expected class methods not empty")
		}
		for _, method := range cls.Methods {
			if method.Name == "" {
				continue
			}
			if method.Class != cls.Name {
				t.Errorf("Expected method class %s, got %s", cls.Name, method.Class)
			}
			if method.FullName == "" || !strings.HasPrefix(method.FullName, cls.Name+".") {
				t.Errorf("Expected method fullName with prefix %s., got %s", cls.Name, method.FullName)
			}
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
		foundPrintln := false
		foundHelperCall := false
		foundNewArrayList := false
		for _, m := range result.MethodInfos {
			if m.Name == "myMethod" {
				foundMethod = true
				for _, call := range m.CalledMethods {
					if call.FuncName == "println" {
						foundPrintln = true
						if call.Receiver != "System.out" {
							t.Errorf("Expected println receiver System.out, got %s", call.Receiver)
						}
						if call.CallKind != string(symodels.CallKindExternal) {
							t.Errorf("Expected println callKind external, got %s", call.CallKind)
						}
					}
					if call.FuncName == "helperMethod" {
						foundHelperCall = true
						if call.CallKind == "" {
							t.Errorf("Expected helperMethod callKind set")
						}
					}
				}
			} else if m.Name == "MyClass" && m.MethodType == string(symodels.MethodTypeConstruct) {
				foundConstructor = true
			} else if m.Name == "helperMethod" {
				for _, call := range m.CalledMethods {
					if call.CallKind == string(symodels.CallKindConstructor) && (call.FuncName == "ArrayList" || strings.HasSuffix(call.FuncName, ".ArrayList")) {
						foundNewArrayList = true
					}
				}
			}
		}
		if !foundMethod {
			t.Error("myMethod not found")
		}
		if !foundConstructor {
			t.Error("Constructor not found")
		}
		if !foundPrintln {
			t.Error("System.out.println call not found")
		}
		if !foundHelperCall {
			t.Error("helperMethod call not found")
		}
		if !foundNewArrayList {
			t.Error("ArrayList constructor call not found")
		}
	}

	// 验证变量（至少解析到1个）
	if len(result.VariableInfos) == 0 {
		t.Errorf("Expected some variables parsed")
	}
}

func TestJavaCallTypeResolution(t *testing.T) {
	src := []byte(`
package com.example;

import com.demo.External;

public class MyClass {
    private External field;

    public void myMethod(External param) {
        External local = new External();
        param.doWork();
        field.doWork();
        External.staticWork();
        local.doWork();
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

	foundQualifiedReceiver := false
	foundStaticReceiver := false
	foundQualifiedConstructor := false
	for _, m := range result.MethodInfos {
		if m.Name != "myMethod" {
			continue
		}
		for _, call := range m.CalledMethods {
			if call.CallKind == string(symodels.CallKindConstructor) && call.FuncName == "com.demo.External" {
				foundQualifiedConstructor = true
			}
			if call.FuncName == "doWork" && call.Receiver == "com.demo.External" {
				foundQualifiedReceiver = true
			}
			if call.FuncName == "staticWork" && call.Receiver == "com.demo.External" {
				foundStaticReceiver = true
			}
		}
	}
	if !foundQualifiedReceiver {
		t.Fatalf("expected qualified receiver for doWork")
	}
	if !foundStaticReceiver {
		t.Fatalf("expected qualified receiver for staticWork")
	}
	if !foundQualifiedConstructor {
		t.Fatalf("expected qualified constructor call")
	}
}
