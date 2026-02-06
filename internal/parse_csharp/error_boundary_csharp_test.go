package parse_csharp

import (
	"testing"
)

// TestErrorBoundary 各语言语法错误边界条件
func TestErrorBoundary(t *testing.T) {
	// C# 缺少分号
	cs := []byte(`class A { void X(){ int a } }`)
	cp, err := NewCSharpLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	if _, err := cp.ParseContent("e.cs", cs); err != nil {
		t.Fatalf("csharp parse failed: %v", err)
	}
}
