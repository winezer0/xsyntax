package mapper

import (
	"os"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestGetCalleeMethodCodes_Integration(t *testing.T) {
	// 1. 准备测试环境
	testFileName := "TestCallee.java"
	src := []byte(`class TestCallee {
    void main() {
        helper();
    }
    
    void helper() {
        System.out.println("Hello");
    }
}`)
	if err := os.WriteFile(testFileName, src, 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}
	defer os.Remove(testFileName)

	// 2. 构造数据结构 (Mock ParsedInfo)
	mainID := "method_main_id"
	helperID := "method_helper_id"

	mainMethod := map[string]interface{}{
		string(symodels.MethodUniqID): mainID,
		string(symodels.MethodName):   "main",
		string(symodels.MethodFile):   testFileName,
		string(symodels.MethodStart):  2,
		string(symodels.MethodEnd):    4,
		string(symodels.MethodCalledMethods): []map[string]interface{}{
			{string(symodels.MethodName): "helper"},
		},
	}

	helperMethod := map[string]interface{}{
		string(symodels.MethodUniqID): helperID,
		string(symodels.MethodName):   "helper",
		string(symodels.MethodFile):   testFileName,
		string(symodels.MethodStart):  6,
		string(symodels.MethodEnd):    8,
	}

	classMethods := []map[string]interface{}{mainMethod, helperMethod}
	classInfo := map[string]interface{}{
		string(symodels.ClassName):    "TestCallee",
		string(symodels.ClassMethods): classMethods,
		string(symodels.ClassUniqID):  "class_test_id",
	}

	parsedInfos := map[string]*symodels.ParsedInfo{
		testFileName: {
			ClassInfos: []map[string]interface{}{classInfo},
		},
	}

	// 3. 构建 MappingResult
	mb := NewMapBuilder()
	mr := mb.BuildAllMaps(parsedInfos)

	// 4. 调用待测函数
	snippets := mr.GetCalleeMethodCodes(mainID)

	// 5. 验证结果
	if len(snippets) == 0 {
		t.Fatal("Expected at least 1 callee snippet, got 0")
	}

	foundHelper := false
	for _, s := range snippets {
		if s.MethodName == "helper" {
			foundHelper = true
			if s.Content == "" {
				t.Error("Snippet content is empty")
			} else {
				t.Logf("Found helper snippet: ID=%s, Start=%d, End=%d, Content: %s", s.MethodID, s.StartLine, s.EndLine, s.Content)
			}
		}
	}

	if !foundHelper {
		t.Error("Did not find 'helper' method in callee snippets")
	}
}
