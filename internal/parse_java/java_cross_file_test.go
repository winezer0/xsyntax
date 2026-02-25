package parse_java_test

import (
	parsejava "github.com/winezer0/xsyntax/internal/parse_java"
	"github.com/winezer0/xsyntax/mapper"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

// TestJavaCrossFileReferences 跨文件引用测试
func TestJavaCrossFileReferences(t *testing.T) {
	a := []byte(`
package com.xdemo;
public class A {
  public void helperMethod() { }
}
`)

	b := []byte(`
package com.xdemo;
public class B {
  public void doSomething() {
    A a = new A();
    a.helperMethod();
  }
}
`)

	pa, err := parsejava.NewJavaLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	ra, err := pa.ParseContent("A.java", a)
	if err != nil {
		t.Fatalf("parse A err: %v", err)
	}

	pb, err := parsejava.NewJavaLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	rb, err := pb.ParseContent("B.java", b)
	if err != nil {
		t.Fatalf("parse B err: %v", err)
	}

	infos := map[string]*symodels.ParsedInfo{
		"A.java": ra,
		"B.java": rb,
	}

	mres := mapper.NewMapper(infos)

	methods := mres.GetMethodsByName("helperMethod")
	if len(methods) == 0 {
		t.Fatalf("expected helperMethod present in project")
	}

	// 验证B.doSomething包含调用
	foundCall := false
	for _, m := range rb.MethodInfos {
		if m.Name == "doSomething" {
			for _, c := range m.CalledMethods {
				if c.FuncName == "helperMethod" {
					foundCall = true
					break
				}
			}
		}
	}
	if !foundCall {
		t.Fatalf("expected doSomething to call helperMethod")
	}
}
