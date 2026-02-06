package parse_php

import (
	"strings"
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
	path := "test.php"
	methodInfos := p.analyzeMethodInfos(rootNode, src, path)

	// 验证结果
	if len(methodInfos) != 3 {
		t.Fatalf("Expected 3 methods, got %d", len(methodInfos))
	}

	// 验证构造函数
	constructFound := false
	for _, m := range methodInfos {
		if m.Name == "__construct" {
			constructFound = true

			// 验证MethodType
			if m.MethodType != string(symodels.MethodTypeConstruct) {
				t.Errorf("Constructor should have MethodType 'construct', got %v", m.MethodType)
			}
		}
	}
	if !constructFound {
		t.Error("Constructor not found")
	}

	// 验证返回类型
	returnTypeFound := false
	for _, m := range methodInfos {
		if m.Name == "getUser" {
			returnTypeFound = true

			if len(m.Returns) == 0 || m.Returns[0].Type != "string" {
				t.Errorf("getUser should have return_type 'string', got %v", m.Returns)
			}

			if m.MethodType != string(symodels.MethodTypeClass) {
				t.Errorf("getUser should have MethodType 'class', got %v", m.MethodType)
			}
		}
	}
	if !returnTypeFound {
		t.Error("getUser method not found")
	}

	// 验证方法调用
	callFound := false
	for _, m := range methodInfos {
		if m.Name == "createUser" {
			callFound = true

			// 应该有: new User, $user->save, Log::info
			if len(m.CalledMethods) == 0 {
				t.Errorf("createUser should have calls")
			}

			hasNewUser := false
			hasSave := false

			for _, call := range m.CalledMethods {
				callName := call.Name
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

func TestPHPDependencyImports(t *testing.T) {
	code := []byte(`<?php
use Foo\Bar;
include "a.php";
require 'b.php';
`)
	p, err := NewPHPLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	res, err := p.ParseContent("a.php", code)
	if err != nil || res == nil {
		t.Fatalf("parse error: %v", err)
	}
	deps := res.DependInfos
	if len(deps) == 0 {
		t.Fatal("expected import dependencies")
	}
	expected := []string{"Foo\\Bar", "a.php", "b.php"}
	for _, exp := range expected {
		found := false
		for _, item := range deps {
			if item.Type != "import" {
				continue
			}
			if strings.Contains(item.Identifier, exp) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing import dependency: %s", exp)
		}
	}
}
