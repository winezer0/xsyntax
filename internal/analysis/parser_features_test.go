package analysis

import (
	"strings"
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

// TestJavaFeatures 测试Java解析器的新特性
func TestJavaFeatures(t *testing.T) {
	// 准备测试代码
	src := []byte(`
public class TestClass {
	public TestClass() {
		// Constructor
	}

	public String getMessage() {
		return "Hello";
	}

	public void doSomething() {
		System.out.println("Doing something");
		this.getMessage();
		new Helper();
	}
}
`)

	// 初始化解析器
	p := NewJavaLanguageParser()
	lang := p.GetLanguage()

	// 解析代码
	parser := tree_sitter.NewParser()
	parser.SetLanguage(lang)
	tree := parser.Parse(src, nil)
	rootNode := tree.RootNode()

	// 分析方法信息
	methodInfos := p.AnalyzeMethodInfos(rootNode, src, nil)

	// 验证结果
	if len(methodInfos) != 3 {
		t.Fatalf("Expected 3 methods, got %d", len(methodInfos))
	}

	// 验证构造函数
	constructorFound := false
	for _, m := range methodInfos {
		if name, ok := m[string(symodels.MethodName)].(string); ok && name == "TestClass" {
			constructorFound = true

			// 验证MethodType
			if mType, ok := m[string(symodels.MethodType)].(string); !ok || mType != symodels.MethodTypeConstruct {
				t.Errorf("Constructor should have MethodType 'construct', got %v", mType)
			}

			// 验证is_constructor
			if isC, ok := m["is_constructor"].(bool); !ok || !isC {
				t.Errorf("Constructor should have is_constructor=true")
			}
		}
	}
	if !constructorFound {
		t.Error("Constructor not found")
	}

	// 验证返回类型
	returnTypeFound := false
	for _, m := range methodInfos {
		if name, ok := m[string(symodels.MethodName)].(string); ok && name == "getMessage" {
			returnTypeFound = true

			if rType, ok := m["return_type"].(string); !ok || rType != "String" {
				t.Errorf("getMessage should have return_type 'String', got %v", rType)
			}

			if mType, ok := m[string(symodels.MethodType)].(string); !ok || mType != symodels.MethodTypeGeneral {
				t.Errorf("getMessage should have MethodType 'general', got %v", mType)
			}
		}
	}
	if !returnTypeFound {
		t.Error("getMessage method not found")
	}

	// 验证方法调用
	callFound := false
	for _, m := range methodInfos {
		if name, ok := m[string(symodels.MethodName)].(string); ok && name == "doSomething" {
			callFound = true

			calls, ok := m[string(symodels.MethodCalled)].([]map[string]interface{})
			if !ok {
				t.Errorf("doSomething should have calls")
				continue
			}

			// 应该有: System.out.println, this.getMessage, new Helper
			// 具体的解析结果取决于 analyzeJavaCalls 的实现细节
			// 这里至少验证数量
			if len(calls) == 0 {
				t.Errorf("doSomething should have calls")
			}

			// 验证是否包含特定的调用
			hasGetMessage := false
			hasHelper := false
			for _, call := range calls {
				callName := call["name"].(string)
				if strings.Contains(callName, "getMessage") {
					hasGetMessage = true
				}
				if strings.Contains(callName, "Helper") {
					hasHelper = true
				}
			}

			if !hasGetMessage {
				t.Error("doSomething should call getMessage")
			}
			if !hasHelper {
				t.Error("doSomething should create Helper")
			}
		}
	}
	if !callFound {
		t.Error("doSomething method not found")
	}
}
