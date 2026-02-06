package mapper

import (
	"fmt"
	"os"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/hashutils"
	"github.com/winezer0/xutils/utils"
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

	targetID := buildStableMethodID(testFileName, "target", 11)
	caller1ID := buildStableMethodID(testFileName, "caller1", 2)
	caller2ID := buildStableMethodID(testFileName, "caller2", 6)

	// 目标方法
	targetMethod := symodels.MethodInfo{
		UniqId: targetID,
		Name:   "target",
		File:   testFileName,
		Start:  11,
		End:    13,
	}

	// 调用者1：调用了 target
	caller1Method := symodels.MethodInfo{
		UniqId: caller1ID,
		Name:   "caller1",
		File:   testFileName,
		Start:  2,
		End:    4,
		CalledMethods: []symodels.CalleeInfo{
			{Name: "target"},
		},
	}

	// 调用者2：调用了 target
	caller2Method := symodels.MethodInfo{
		UniqId: caller2ID,
		Name:   "caller2",
		File:   testFileName,
		Start:  6,
		End:    8,
		CalledMethods: []symodels.CalleeInfo{
			{Name: "target"},
		},
	}

	// 其他方法：未调用 target
	otherMethod := symodels.MethodInfo{
		UniqId: "method_other_id",
		Name:   "other",
		File:   testFileName,
		Start:  15,
		End:    17,
	}

	// 构造包含所有方法的 ClassInfos
	// 注意：MapBuilder.BuildAllMaps 会同时处理 GlobalMethods 和 ClassMethods
	// 这里我们将它们放入一个类中
	classInfo := symodels.ClassInfo{
		UniqID:  "class_testcaller_id",
		Name:    "TestCaller",
		Methods: []symodels.MethodInfo{caller1Method, caller2Method, targetMethod, otherMethod},
	}

	parsedInfos := map[string]*symodels.ParsedInfo{
		testFileName: {
			File:       testFileName,
			ClassInfos: []symodels.ClassInfo{classInfo},
		},
	}

	// 3. 构建 MappingResult
	// 这一步会调用 mapper_build.go 中的逻辑，包括我们之前修复的 BuildMethodIDMethodInfoMap
	mb := NewMapBuilder()
	mr := mb.BuildAllMaps(parsedInfos)

	// 4. 执行测试：查找谁调用了 target
	callers := mr.GetCallerMethodCodes(targetID)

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

func buildStableMethodID(filePath, methodName string, start int) string {
	normalizedPath := utils.NormalizeFilepath(filePath)
	prefix := hashutils.GetStrHashShort(normalizedPath)
	return fmt.Sprintf("%s_method_%s_%d", prefix, methodName, start)
}

func TestBuildCalleeToCallerIDsMapDedup(t *testing.T) {
	mb := NewMapBuilder()
	allMethods := []symodels.MethodInfo{
		{
			UniqId: "caller1",
			CalledMethods: []symodels.CalleeInfo{
				{Name: "console.log", FuncName: "log", Receiver: "console"},
			},
		},
		{
			UniqId: "caller2",
			CalledMethods: []symodels.CalleeInfo{
				{Name: "log", FuncName: "log"},
			},
		},
	}
	result := mb.BuildCalleeToCallerIDsMap(allMethods)
	if _, ok := result["console.log"]; !ok {
		t.Fatalf("expected key console.log")
	}
	if _, ok := result["log"]; !ok {
		t.Fatalf("expected key log")
	}
	for _, callerID := range result["log"] {
		if callerID == "caller1" {
			t.Fatalf("unexpected caller1 in log list")
		}
	}
}

func TestBuildClassNamespaceClassIDsMapExtended(t *testing.T) {
	mb := NewMapBuilder()
	classInfos := []symodels.ClassInfo{
		{
			UniqID: "go_class",
			Name:   "User",
			Pkg:    "main",
			File:   "main.go",
		},
		{
			UniqID:   "java_class",
			Name:     "Service",
			FullName: "com.example.Service",
			File:     "Service.java",
		},
		{
			UniqID: "aspx_class",
			Name:   "Default",
			File:   "Default.aspx",
		},
	}

	result := mb.BuildClassNamespaceClassIDsMap(classInfos)
	if _, ok := result["main"]; !ok {
		t.Fatalf("expected namespace main")
	}
	if _, ok := result["com.example"]; !ok {
		t.Fatalf("expected namespace com.example")
	}
	if _, ok := result["Default"]; !ok {
		t.Fatalf("expected namespace Default")
	}
}
