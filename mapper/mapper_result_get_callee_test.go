package mapper

import (
	"os"
	"testing"

	"github.com/winezer0/xsyntax/internal/parse_java"
	"github.com/winezer0/xsyntax/symodels"
)

func TestGetCalleeMethodCodes_Integration(t *testing.T) {
	// 1. 准备测试环境
	// 创建临时Java文件
	testFileName := "TestCallee.java"
	src := []byte(`
class TestCallee {
    void main() {
        helper();
    }
    
    void helper() {
        System.out.println("Hello");
    }
}
`)
	if err := os.WriteFile(testFileName, src, 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}
	defer os.Remove(testFileName)

	// 2. 解析代码获取 ParsedInfo
	p := parse_java.NewJavaLanguageParser()
	parsedInfo, err := p.ParseContent(testFileName, src)
	if err != nil {
		t.Fatalf("ParseContent failed: %v", err)
	}

	parsedInfos := map[string]*symodels.ParsedInfo{
		testFileName: parsedInfo,
	}

	// 3. 构建 MappingResult
	mb := NewMapBuilder()
	mr := mb.BuildAllMaps(parsedInfos)

	// 4. 定位入口方法 main 的 ID
	var mainID string
	// 注意：Java方法通常在 ClassInfos 中
	for _, classInfo := range parsedInfo.ClassInfos {
		if methods, ok := classInfo[string(symodels.ClassMethods)].([]map[string]interface{}); ok {
			for _, m := range methods {
				if name, ok := m[string(symodels.MethodName)].(string); ok && name == "main" {
					mainID, _ = m[string(symodels.MethodUniqID)].(string)
					break
				}
			}
		}
	}

	if mainID == "" {
		t.Fatal("Could not find 'main' method ID")
	}

	// 5. 调用待测函数
	snippets := mr.GetCalleeMethodCodes(mainID)

	// 6. 验证结果
	if len(snippets) == 0 {
		t.Fatal("Expected at least 1 callee snippet, got 0")
	}

	foundHelper := false
	for _, s := range snippets {
		if s.MethodName == "helper" {
			foundHelper = true
			// 简单验证内容是否包含特定字符串
			// 注意：内容读取依赖于 utils.ReadFileByRange，它会去读磁盘上的文件
			// 由于我们已经写入了 testFileName，只要行号正确，应该能读到
			if s.Content == "" {
				t.Error("Snippet content is empty")
			}
			t.Logf("Found helper snippet: ID=%s, Start=%d, End=%d", s.MethodID, s.StartLine, s.EndLine)
		}
	}

	if !foundHelper {
		t.Error("Did not find 'helper' method in callee snippets")
	}
}
