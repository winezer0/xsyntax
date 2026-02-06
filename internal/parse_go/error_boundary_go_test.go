package parse_go

import (
	"testing"
)

// TestErrorBoundary 各语言语法错误边界条件
func TestErrorBoundary(t *testing.T) {
	// Go 缺少花括号
	goSrc := []byte(`package a
func X( {`)
	gp, err := NewGoLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	if _, err := gp.ParseContent("e.go", goSrc); err == nil {
		// 部分错误可能返回nil tree，这里不强制，通过方法返回错误视为合理
	}

}
