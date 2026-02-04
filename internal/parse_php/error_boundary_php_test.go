package parse_php

import (
	"testing"
)

// TestErrorBoundary 各语言语法错误边界条件
func TestErrorBoundary(t *testing.T) {
	// PHP 语法错误仍可解析根节点
	php := []byte(`<?php function X( { echo 1; }`)
	pp := NewPHPLanguageParser()
	if _, err := pp.ParseContent("e.php", php); err != nil {
		t.Fatalf("php parse failed: %v", err)
	}

}
