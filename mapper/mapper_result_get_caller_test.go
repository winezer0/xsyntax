package mapper

import (
	"os"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

// TestGetCallerMethodCodes_Integration 验证方法调用者查找功能
// 该测试模拟了一个包含多个方法调用的场景，验证 GetCallerMethodCodes 是否能正确找到所有调用了指定方法的方法
func TestGetCallerMethodCodes_Integration(t *testing.T) {
	// 1. 准备测试文件内容
	// 为了验证 MethodSnippet 中的 Content 字段，我们需要在磁盘上有一个真实的文件
	testFileName := "TestCaller.java"
	src := []byte(`class TestCaller {
    void caller1() {
        target();
    }
    
    void caller2() {
        target();
    }

    void target() {
        System.out.println("I am target");
    }

    void other() {
        System.out.println("I do not call target");
    }
}`)
	if err := os.WriteFile(testFileName, src, 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}
	defer os.Remove(testFileName)

	// 2. 构造模拟的 ParsedInfo 数据结构
	// 我们手动构建数据结构，以确保测试数据的准确性，不依赖外部解析器的行为

	targetID := "method_target_id"
	caller1ID := "method_caller1_id"
	caller2ID := "method_caller2_id"

	// 目标方法
	targetMethod := map[string]interface{}{
		string(symodels.MethodUniqID): targetID,
		string(symodels.MethodName):   "target",
		string(symodels.MethodFile):   testFileName,
		string(symodels.MethodStart):  11,
		string(symodels.MethodEnd):    13,
	}

	// 调用者1：调用了 target
	caller1Method := map[string]interface{}{
		string(symodels.MethodUniqID): caller1ID,
		string(symodels.MethodName):   "caller1",
		string(symodels.MethodFile):   testFileName,
		string(symodels.MethodStart):  2,
		string(symodels.MethodEnd):    4,
		string(symodels.MethodCalledMethods): []map[string]interface{}{
			{
				string(symodels.MethodName): "target",
			},
		},
	}

	// 调用者2：调用了 target
	caller2Method := map[string]interface{}{
		string(symodels.MethodUniqID): caller2ID,
		string(symodels.MethodName):   "caller2",
		string(symodels.MethodFile):   testFileName,
		string(symodels.MethodStart):  6,
		string(symodels.MethodEnd):    8,
		string(symodels.MethodCalledMethods): []map[string]interface{}{
			{
				string(symodels.MethodName): "target",
			},
		},
	}

	// 其他方法：未调用 target
	otherMethod := map[string]interface{}{
		string(symodels.MethodUniqID): "method_other_id",
		string(symodels.MethodName):   "other",
		string(symodels.MethodFile):   testFileName,
		string(symodels.MethodStart):  15,
		string(symodels.MethodEnd):    17,
		// No calls
	}

	// 构造包含所有方法的 ClassInfos
	// 注意：MapBuilder.BuildAllMaps 会同时处理 GlobalMethods 和 ClassMethods
	// 这里我们将它们放入一个类中
	classMethods := []map[string]interface{}{caller1Method, caller2Method, targetMethod, otherMethod}
	classInfo := map[string]interface{}{
		string(symodels.ClassName):    "TestCaller",
		string(symodels.ClassMethods): classMethods,
		string(symodels.ClassUniqID):  "class_testcaller_id",
	}

	parsedInfos := map[string]*symodels.ParsedInfo{
		testFileName: {
			ClassInfos: []map[string]interface{}{classInfo},
		},
	}

	// 3. 构建 MappingResult
	// 这一步会调用 mapper_build.go 中的逻辑，包括我们之前修复的 BuildMethodIDMethodInfoMap
	mb := NewMapBuilder()
	mr := mb.BuildAllMaps(parsedInfos)

	// 4. 执行测试：查找谁调用了 target
	callers := GetCallerMethodCodes(targetID, mr)

	// 5. 验证结果
	t.Logf("Found %d callers for target method", len(callers))

	// 预期应该有2个调用者: caller1 和 caller2
	if len(callers) != 2 {
		t.Fatalf("Expected 2 callers, got %d", len(callers))
	}

	foundCaller1 := false
	foundCaller2 := false

	for _, c := range callers {
		t.Logf("Caller Found: Name=%s, ID=%s, File=%s, Lines=%d-%d",
			c.MethodName, c.MethodID, c.File, c.StartLine, c.EndLine)

		if c.MethodName == "caller1" {
			foundCaller1 = true
			if c.MethodID != caller1ID {
				t.Errorf("Expected caller1 ID %s, got %s", caller1ID, c.MethodID)
			}
		} else if c.MethodName == "caller2" {
			foundCaller2 = true
			if c.MethodID != caller2ID {
				t.Errorf("Expected caller2 ID %s, got %s", caller2ID, c.MethodID)
			}
		}

		// 验证内容读取是否成功
		if c.Content == "" {
			t.Error("Caller content is empty")
		} else {
			t.Logf("Caller Content Preview: %.20s...", c.Content)
		}
	}

	if !foundCaller1 {
		t.Error("Did not find 'caller1'")
	}
	if !foundCaller2 {
		t.Error("Did not find 'caller2'")
	}
}
