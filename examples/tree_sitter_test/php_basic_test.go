package test

import (
	"fmt"
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_php "github.com/tree-sitter/tree-sitter-php/bindings/go"
)

func TestPHPParserBasic(t *testing.T) {
	// 加载PHP语法
	language := tree_sitter.NewLanguage(tree_sitter_php.LanguagePHP())
	if language == nil {
		t.Fatal("错误：无法加载PHP语法")
	}
	t.Log("成功加载PHP语法")

	// 创建解析器
	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(language)
	
	// 测试代码
	sourceCode := []byte(`<?php
	class User {
		public $name;
		public function getName() {
			return $this->name;
		}
	}
	`)
	
	// 解析
	tree := parser.Parse(sourceCode, nil)
	if tree == nil {
		t.Fatal("解析失败")
	}
	defer tree.Close()
	
	rootNode := tree.RootNode()
	if rootNode.HasError() {
		t.Fatal("解析包含错误")
	}
	
	t.Logf("Root node type: %s\n", rootNode.Kind())
}

// 测试简单的PHP代码
func testSimplePHP(parser *tree_sitter.Parser, language *tree_sitter.Language) {
	fmt.Println("\n测试简单的PHP代码:")

	// 准备PHP源代码
	sourceCode := []byte("<?php echo 'Hello, World!';")

	// 解析代码
	tree := parser.Parse(sourceCode, nil)
	if tree == nil {
		fmt.Println("错误：解析失败，无法生成语法树")
		return
	}
	defer tree.Close()

	rootNode := tree.RootNode()
	if rootNode.HasError() {
		fmt.Println("错误：解析PHP代码时出现错误")
		return
	}

	// 打印解析结果
	fmt.Println("成功解析PHP代码！")
	fmt.Printf("语法树根节点类型: %s\n", rootNode.Kind())
	fmt.Printf("语法树根节点范围: (%d, %d) - (%d, %d)\n",
		rootNode.StartPosition().Row, rootNode.StartPosition().Column,
		rootNode.EndPosition().Row, rootNode.EndPosition().Column)

	// 打印子节点信息
	fmt.Println("\n子节点信息:")
	for i := 0; i < int(rootNode.NamedChildCount()); i++ {
		child := rootNode.NamedChild(uint(i))
		fmt.Printf("  子节点 %d - 类型: %s\n", i, child.Kind())
	}
}

// 测试更复杂的PHP代码
func testComplexPHP(parser *tree_sitter.Parser, language *tree_sitter.Language) {
	fmt.Println("\n\n测试更复杂的PHP代码:")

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

	// 解析代码
	tree := parser.Parse(complexCode, nil)
	if tree == nil {
		fmt.Println("错误：解析失败，无法生成语法树")
		return
	}
	defer tree.Close()

	rootNode := tree.RootNode()
	if rootNode.HasError() {
		fmt.Println("错误：解析PHP代码时出现错误")
		return
	}

	// 打印解析结果
	fmt.Println("成功解析复杂PHP代码！")
	fmt.Printf("语法树根节点类型: %s\n", rootNode.Kind())
}
