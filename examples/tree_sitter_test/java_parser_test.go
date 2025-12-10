package test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_java "github.com/tree-sitter/tree-sitter-java/bindings/go"
)

func TestJavaParser(t *testing.T) {
	// 加载Java语法
	language := tree_sitter.NewLanguage(tree_sitter_java.Language())
	if language == nil {
		t.Fatal("错误：无法加载Java语法")
	}
	t.Log("成功加载Java语法")

	// 准备简单的Java源代码
	sourceCode := []byte(`
public class HelloWorld {
    private String message;
    
    public HelloWorld(String message) {
        this.message = message;
    }
    
    public void sayHello() {
        System.out.println("Hello, " + message + "!");
    }
    
    public static void main(String[] args) {
        HelloWorld hello = new HelloWorld("World");
        hello.sayHello();
    }
}
	`)

	// 创建解析器
	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(language)

	// 解析代码
	tree := parser.Parse(sourceCode, nil)
	if tree == nil {
		t.Fatal("错误：解析失败，无法生成语法树")
	}
	defer tree.Close()

	rootNode := tree.RootNode()
	if rootNode.HasError() {
		t.Fatal("错误：解析Java代码时出现错误")
	}

	// 打印解析结果
	t.Log("成功解析Java代码！")
	t.Logf("语法树根节点类型: %s\n", rootNode.Kind())

	// 打印子节点信息
	t.Log("\n子节点信息:")
	for i := 0; i < int(rootNode.NamedChildCount()); i++ {
		child := rootNode.NamedChild(uint(i))
		t.Logf("  子节点 %d - 类型: %s\n", i, child.Kind())
	}

	// 测试查询
	t.Log("\n测试查询类声明:")
	testQuery(t, language, rootNode, sourceCode, "(class_declaration) @class")

	t.Log("\n测试查询方法声明:")
	testQuery(t, language, rootNode, sourceCode, "(method_declaration) @method")

	t.Log("\n测试查询字段声明:")
	testQuery(t, language, rootNode, sourceCode, "(field_declaration) @field")
}

// 测试查询
func testQuery(t *testing.T, language *tree_sitter.Language, rootNode *tree_sitter.Node, sourceCode []byte, queryStr string) {
	query, err := tree_sitter.NewQuery(language, queryStr)
	if err != nil {
		t.Logf("创建查询失败: %v\n", err)
		return
	}
	defer query.Close()

	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(query, rootNode, sourceCode)

	matchCount := 0
	for match := matches.Next(); match != nil; match = matches.Next() {
		matchCount++
		t.Logf("  匹配 %d:\n", matchCount)
		for _, capture := range match.Captures {
			t.Logf("    捕获: %s, 内容: %s\n", 
				query.CaptureNames()[capture.Index],
				capture.Node.Utf8Text(sourceCode))
		}
	}
}
