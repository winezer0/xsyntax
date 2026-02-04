package mapper

import (
	"os"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestMethodFinderAndFindCode_Refactored(t *testing.T) {
	// 1. 准备测试环境
	testFileName := "TestFinder.java"
	src := []byte(`class TestFinder {
    void caller() {
        target();
    }

    void target() {
        // Line 6 is inside target
        helper();
    }

    void helper() {
        System.out.println("Helper");
    }
}`)
	if err := os.WriteFile(testFileName, src, 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}
	defer os.Remove(testFileName)

	// 2. 构造数据结构
	targetID := "method_target_id"
	callerID := "method_caller_id"
	helperID := "method_helper_id"

	targetMethod := map[string]interface{}{
		string(symodels.MethodUniqID): targetID,
		string(symodels.MethodName):   "target",
		string(symodels.MethodFile):   testFileName,
		string(symodels.MethodStart):  5,
		string(symodels.MethodEnd):    8,
		string(symodels.MethodCalledMethods): []map[string]interface{}{
			{string(symodels.MethodName): "helper"},
		},
	}

	callerMethod := map[string]interface{}{
		string(symodels.MethodUniqID): callerID,
		string(symodels.MethodName):   "caller",
		string(symodels.MethodFile):   testFileName,
		string(symodels.MethodStart):  2,
		string(symodels.MethodEnd):    4,
		string(symodels.MethodCalledMethods): []map[string]interface{}{
			{string(symodels.MethodName): "target"},
		},
	}

	helperMethod := map[string]interface{}{
		string(symodels.MethodUniqID): helperID,
		string(symodels.MethodName):   "helper",
		string(symodels.MethodFile):   testFileName,
		string(symodels.MethodStart):  10,
		string(symodels.MethodEnd):    12,
	}

	parsedInfos := map[string]*symodels.ParsedInfo{
		testFileName: {
			ClassInfos: []map[string]interface{}{
				{
					string(symodels.ClassName):    "TestFinder",
					string(symodels.ClassMethods): []map[string]interface{}{callerMethod, targetMethod, helperMethod},
					string(symodels.ClassUniqID):  "class_test_id",
				},
			},
		},
	}

	// 3. 构建 MappingResult
	mb := NewMapBuilder()
	mr := mb.BuildAllMaps(parsedInfos)

	// 4. 测试 FindMethodByLine (单独测试)
	t.Run("FindMethodByLine", func(t *testing.T) {
		info, id := FindMethodByLine(mr, testFileName, 6)
		if info == nil {
			t.Fatal("FindMethodByLine failed to find target method")
		}
		if id != targetID {
			t.Errorf("Expected ID %s, got %s", targetID, id)
		}
		name, _ := info[string(symodels.MethodName)].(string)
		if name != "target" {
			t.Errorf("Expected name 'target', got '%s'", name)
		}
	})

	// 5. 测试 FindCodeByParsedInfo (集成测试)
	t.Run("FindCodeByParsedInfo", func(t *testing.T) {
		targetCode, calleeCodes, callerCodes := mr.FindMethodCodeCalleeCallerInfo(testFileName, 6)

		if targetCode == "" {
			t.Error("Target code is empty")
		}

		if len(calleeCodes) != 1 {
			t.Errorf("Expected 1 callee, got %d", len(calleeCodes))
		}

		if len(callerCodes) != 1 {
			t.Errorf("Expected 1 caller, got %d", len(callerCodes))
		}
	})
}
