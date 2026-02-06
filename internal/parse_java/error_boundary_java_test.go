package parse_java

import (
	"testing"
)

// TestErrorBoundary 各语言语法错误边界条件
func TestErrorBoundary(t *testing.T) {

	// Java 缺失括号
	java := []byte(`class A { public void X( { } }`)
	jp, err := NewJavaLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	if _, err := jp.ParseContent("E.java", java); err != nil {
		t.Fatalf("java parse failed: %v", err)
	}

}
