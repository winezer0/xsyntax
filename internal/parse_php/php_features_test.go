package parse_php

import (
	"testing"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterphp "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/winezer0/xsyntax/symodels"
)

// TestPHPFeatures 测试PHP解析器的新特性
func TestPHPFeatures(t *testing.T) {
	// 准备测试代码
	src := []byte(`<?php
class UserManager {
	public function __construct() {
		$this->init();
	}

	public function getUser($id): string {
		return "User" . $id;
	}

	public function createUser() {
		$user = new User();
		$user->save();
		Log::info("Created");
		return $user;
	}
}
`)

	// 初始化语言
	lang := treesitter.NewLanguage(treesitterphp.LanguagePHP())
	if lang == nil {
		t.Fatal("Failed to load PHP language")
	}

	// 初始化解析器
	p, err := NewPHPLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}

	// 解析代码
	parser := treesitter.NewParser()
	parser.SetLanguage(lang)
	tree := parser.Parse(src, nil)
	rootNode := tree.RootNode()

	// 分析方法信息
	// Note: AnalyzeMethodInfos is now private analyzeMethodInfos, but we are in the same package.
	// But since we are testing, we should check if we can access it.
	// We are in package parse_php, so we can access analyzeMethodInfos.
	// Wait, the test uses p.AnalyzeMethodInfos (Exported).
	// If I renamed it to analyzeMethodInfos, I must update this call.
	methodInfos := p.analyzeMethodInfos(rootNode, src)

	// 验证结果
	if len(methodInfos) != 3 {
		t.Fatalf("Expected 3 methods, got %d", len(methodInfos))
	}

	// 验证构造函数
	constructFound := false
	for _, m := range methodInfos {
		if name, ok := m[string(symodels.MethodName)].(string); ok && name == "__construct" {
			constructFound = true

			// 验证MethodType
			if mType, ok := m[string(symodels.MethodType)].(string); !ok || mType != string(symodels.MethodTypeConstruct) {
				t.Errorf("Constructor should have MethodType 'construct', got %v", mType)
			}
		}
	}
	if !constructFound {
		t.Error("Constructor not found")
	}

	// 验证返回类型
	returnTypeFound := false
	for _, m := range methodInfos {
		if name, ok := m[string(symodels.MethodName)].(string); ok && name == "getUser" {
			returnTypeFound = true

			if rType, ok := m[string(symodels.MethodReturns)].(string); !ok || rType != "string" {
				t.Errorf("getUser should have return_type 'string', got %v", rType)
			}

			if mType, ok := m[string(symodels.MethodType)].(string); !ok || mType != string(symodels.MethodTypeClass) {
				t.Errorf("getUser should have MethodType 'class', got %v", mType)
			}
		}
	}
	if !returnTypeFound {
		t.Error("getUser method not found")
	}

	// 验证方法调用
	callFound := false
	for _, m := range methodInfos {
		if name, ok := m[string(symodels.MethodName)].(string); ok && name == "createUser" {
			callFound = true

			calls, ok := m[string(symodels.MethodCalledMethods)].([]map[string]interface{})
			if !ok {
				t.Errorf("createUser should have calls")
				continue
			}

			// 应该有: new User, $user->save, Log::info
			if len(calls) == 0 {
				t.Errorf("createUser should have calls")
			}

			hasNewUser := false
			hasSave := false

			for _, call := range calls {
				callName := call[string(symodels.CallName)].(string)
				if callName == "User" {
					hasNewUser = true
				}
				if callName == "save" {
					hasSave = true
				}
			}

			if !hasNewUser {
				t.Error("createUser should create User")
			}
			if !hasSave {
				t.Error("createUser should call save")
			}
			// Log::info might be parsed as "info" or "Log" depending on query
			// The query captures (name) inside scoped_call_expression
		}
	}
	if !callFound {
		t.Error("createUser method not found")
	}
}
