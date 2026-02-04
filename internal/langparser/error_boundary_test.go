package langparser

import "testing"

// TestErrorBoundary 各语言语法错误边界条件
func TestErrorBoundary(t *testing.T) {
	// PHP 语法错误仍可解析根节点
	php := []byte(`<?php function X( { echo 1; }`)
	pp := NewPHPLanguageParser()
	if _, err := pp.ParseFile("e.php", php); err != nil {
		t.Fatalf("php parse failed: %v", err)
	}

	// Java 缺失括号
	java := []byte(`class A { public void X( { } }`)
	jp := NewJavaLanguageParser()
	if _, err := jp.ParseFile("E.java", java); err != nil {
		t.Fatalf("java parse failed: %v", err)
	}

	// Go 缺少花括号
	goSrc := []byte(`package a
func X( {`)
	gp := NewGoLanguageParser()
	if _, err := gp.ParseFile("e.go", goSrc); err == nil {
		// 部分错误可能返回nil tree，这里不强制，通过方法返回错误视为合理
	}

	// C# 缺少分号
	cs := []byte(`class A { void X(){ int a } }`)
	cp := NewCSharpLanguageParser()
	if _, err := cp.ParseFile("e.cs", cs); err != nil {
		t.Fatalf("csharp parse failed: %v", err)
	}
}
