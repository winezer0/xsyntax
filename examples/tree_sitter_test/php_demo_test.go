package test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_php "github.com/tree-sitter/tree-sitter-php/bindings/go"
)

func TestPHPDemo(t *testing.T) {
	t.Log("开始测试PHP解析...")

	// 加载PHP语法
	t.Log("正在加载PHP语法...")
	language := tree_sitter.NewLanguage(tree_sitter_php.LanguagePHP())
	if language == nil {
		t.Fatal("错误：无法加载PHP语法")
	}
	t.Log("成功加载PHP语法")

	// 准备PHP源代码
	sourceCode := []byte("<?php echo 'Hello, World!';")

	// 创建解析器
	parser := tree_sitter.NewParser()
	parser.SetLanguage(language)
	defer parser.Close()

	// 解析代码
	tree := parser.Parse(sourceCode, nil)
	if tree == nil {
		t.Fatal("错误：解析失败，无法生成语法树")
	}

	rootNode := tree.RootNode()
	if rootNode.HasError() {
		t.Fatal("错误：解析PHP代码时出现错误")
	}

	// 打印解析结果
	t.Log("成功解析PHP代码！")
	t.Logf("语法树根节点类型: %s\n", rootNode.Kind())
}
