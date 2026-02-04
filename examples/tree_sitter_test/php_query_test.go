package test

import (
	"fmt"
	"testing"
	"time"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langparser"
)

// TestQuerySyntaxCorrectness 验证查询语法正确性
func TestQuerySyntaxCorrectness(t *testing.T) {
	// 实例化 PHPLanguageParser 来测试，因为它会加载查询
	p := langparser.NewPHPLanguageParser()
	if p == nil {
		t.Fatal("Failed to create PHPLanguageParser")
	}

	// 验证查询对象是否成功创建
	sourceCode := []byte(`<?php class A { public function b() {} }`)

	// Manually create xsyntax to generate tree
	tsParser := tree_sitter.NewParser()
	defer tsParser.Close()
	tsParser.SetLanguage(p.GetLanguage())

	tree := tsParser.Parse(sourceCode, nil)
	if tree == nil {
		t.Fatal("Parse returned nil")
	}
	defer tree.Close()

	// 尝试运行一个实际的分析，这将触发查询的使用
	rootNode := tree.RootNode()
	deps := make(map[string]interface{})
	classInfos := p.AnalyzeClassInfos(rootNode, sourceCode, deps)

	if len(classInfos) != 1 {
		t.Errorf("Expected 1 class, got %d", len(classInfos))
	}
}

// TestFaultTolerance 针对语法变动场景添加容错测试
func TestFaultTolerance(t *testing.T) {
	p := langparser.NewPHPLanguageParser()

	tsParser := tree_sitter.NewParser()
	defer tsParser.Close()
	tsParser.SetLanguage(p.GetLanguage())

	testCases := []struct {
		name       string
		code       string
		expectInfo bool // 是否期望提取出部分信息
	}{
		{
			name:       "完整代码",
			code:       `<?php class A { public function test() {} }`,
			expectInfo: true,
		},
		{
			name:       "缺少分号",
			code:       `<?php class A { public function test() {} } echo "oops"`, // PHP requires semicolon
			expectInfo: true,                                                      // Tree-sitter 应该能恢复
		},
		{
			name:       "缺少右大括号",
			code:       `<?php class A { public function test() { `,
			expectInfo: false, // 无法生成 class_declaration 节点，整个文件被解析为 ERROR
		},
		{
			name:       "方法定义不完整",
			code:       `<?php class A { public function }`,
			expectInfo: true, // 至少应该提取类名
		},
		{
			name:       "完全乱码",
			code:       `<?php dhsakjdh sakjdhsajk`,
			expectInfo: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tree := tsParser.Parse([]byte(tc.code), nil)
			if tree == nil {
				t.Fatal("Parse returned nil")
			}
			defer tree.Close()

			rootNode := tree.RootNode()
			if rootNode.HasError() {
				t.Logf("Tree has error as expected for case: %s", tc.name)
			}

			deps := make(map[string]interface{})
			classInfos := p.AnalyzeClassInfos(rootNode, []byte(tc.code), deps)

			if tc.expectInfo {
				if len(classInfos) == 0 {
					// Print tree for debugging
					t.Logf("Tree structure for %s:", tc.name)
					printNode(t, rootNode, 0)

					// 对于完全乱码，可能没有 classInfo，但对于 "方法定义不完整"，如果 class A 定义了，应该有
					// check if the code actually has a class definition
					if len(tc.code) > 10 && tc.code[6:11] == "class" {
						t.Errorf("Expected class info extraction despite syntax error")
					}
				} else {
					t.Logf("Successfully extracted %d classes from imperfect code", len(classInfos))
				}
			}
		})
	}
}

// TestPerformanceBenchmark 简单的性能基准测试
func TestPerformanceBenchmark(t *testing.T) {
	p := langparser.NewPHPLanguageParser()

	tsParser := tree_sitter.NewParser()
	defer tsParser.Close()
	tsParser.SetLanguage(p.GetLanguage())

	// 生成较大的 PHP 代码
	var codeBuilder string
	codeBuilder += "<?php\n"
	for i := 0; i < 1000; i++ {
		// Use simple ASCII names
		className := fmt.Sprintf("Class%d", i)
		codeBuilder += "class " + className + " {\n"
		for j := 0; j < 10; j++ {
			methodName := fmt.Sprintf("method%d", j)
			codeBuilder += "    public function " + methodName + "($p) { return $p; }\n"
		}
		codeBuilder += "}\n"
	}
	sourceCode := []byte(codeBuilder)

	start := time.Now()
	tree := tsParser.Parse(sourceCode, nil)
	parseDuration := time.Since(start)

	if tree == nil {
		t.Fatal("Parse failed")
	}
	defer tree.Close()

	rootNode := tree.RootNode()
	deps := make(map[string]interface{})

	startAnalysis := time.Now()
	classInfos := p.AnalyzeClassInfos(rootNode, sourceCode, deps)
	analysisDuration := time.Since(startAnalysis)

	t.Logf("Parsed 1000 classes with 10 methods each.")
	t.Logf("Parse Duration: %v", parseDuration)
	t.Logf("Analysis Duration: %v", analysisDuration)
	t.Logf("Total Duration: %v", parseDuration+analysisDuration)

	if len(classInfos) != 1000 {
		t.Errorf("Expected 1000 classes, got %d", len(classInfos))
	}
}

func printNode(t *testing.T, node *tree_sitter.Node, depth int) {
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}
	t.Logf("%s%s", indent, node.Kind())
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		printNode(t, child, depth+1)
	}
}
