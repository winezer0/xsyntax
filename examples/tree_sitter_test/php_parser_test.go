package test

import (
	"fmt"
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_php "github.com/tree-sitter/tree-sitter-php/bindings/go"
)

func TestTreeSitterBasic(t *testing.T) {
	// 加载PHP语法
	language := tree_sitter.NewLanguage(tree_sitter_php.LanguagePHP())
	if language == nil {
		t.Fatal("错误：无法加载PHP语法")
	}
	t.Log("成功加载PHP语法")

	// 准备PHP源代码
	sourceCode := []byte("<?php echo 'Hello, World!';")
	
	// 创建解析器
	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(language)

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
	
	// 打印子节点信息
	t.Log("\n子节点信息:")
	for i := 0; i < int(rootNode.ChildCount()); i++ {
		child := rootNode.Child(uint(i))
		t.Logf("  子节点 %d - 类型: %s\n", i, child.Kind())
	}

	// 测试更复杂的PHP代码
	testMoreComplexPHP(t)
}

func testMoreComplexPHP(t *testing.T) {
	t.Log("\n\n测试更复杂的PHP代码:")
	
	// 加载PHP语法
	language := tree_sitter.NewLanguage(tree_sitter_php.LanguagePHP())
	
	// 准备更复杂的PHP源代码
	complexCode := []byte(`<?php
class Person {
    private $name;
    private $age;
    
    public function __construct($name, $age) {
        $this->name = $name;
        $this->age = $age;
    }
    
    public function getName() {
        return $this->name;
    }
    
    public function getAge() {
        return $this->age;
    }
}

$person = new Person("张三", 25);
echo "姓名: " . $person->getName() . ", 年龄: " . $person->getAge();
?>`)
	
	// 创建解析器
	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(language)

	// 解析代码
	tree := parser.Parse(complexCode, nil)
	rootNode := tree.RootNode()
	
	if rootNode.HasError() {
		t.Fatal("错误：解析复杂PHP代码时出现错误")
	}
	
	// 打印解析结果
	t.Log("成功解析复杂PHP代码！")
	t.Logf("语法树根节点类型: %s\n", rootNode.Kind())
	
	// 查找类定义
	t.Log("\n查找类定义:")
	cursor := tree_sitter.NewQueryCursor()
	query, _ := tree_sitter.NewQuery(language, "(class_declaration) @class")
	matches := cursor.Matches(query, rootNode, complexCode)
	
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			t.Logf("找到类定义: %s\n", capture.Node.Utf8Text(complexCode))
		}
	}
}

// 递归打印节点信息
func printNodeInfo(node *tree_sitter.Node, depth int) {
	// 限制递归深度，避免输出过多
	if depth > 3 {
		return
	}
	
	// 创建缩进
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}
	
	// 打印当前节点信息
	fmt.Printf("%s- 类型: %s\n", indent, node.Kind())
	
	// 递归打印子节点
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		printNodeInfo(child, depth+1)
	}
}