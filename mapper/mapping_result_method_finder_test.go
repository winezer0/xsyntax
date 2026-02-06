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
	targetID := buildStableMethodID(testFileName, "target", 5)
	callerID := buildStableMethodID(testFileName, "caller", 2)
	helperID := buildStableMethodID(testFileName, "helper", 10)

	targetMethod := symodels.MethodInfo{
		UniqId: targetID,
		Name:   "target",
		File:   testFileName,
		Start:  5,
		End:    8,
		CalledMethods: []symodels.CalleeInfo{
			{Name: "helper"},
		},
	}

	callerMethod := symodels.MethodInfo{
		UniqId: callerID,
		Name:   "caller",
		File:   testFileName,
		Start:  2,
		End:    4,
		CalledMethods: []symodels.CalleeInfo{
			{Name: "target"},
		},
	}

	helperMethod := symodels.MethodInfo{
		UniqId: helperID,
		Name:   "helper",
		File:   testFileName,
		Start:  10,
		End:    12,
	}

	parsedInfos := map[string]*symodels.ParsedInfo{
		testFileName: {
			File: testFileName,
			ClassInfos: []symodels.ClassInfo{
				{
					UniqID:  "class_test_id",
					Name:    "TestFinder",
					Methods: []symodels.MethodInfo{callerMethod, targetMethod, helperMethod},
				},
			},
		},
	}

	// 3. 构建 MappingResult
	mb := NewMapBuilder()
	mr := mb.BuildAllMaps(parsedInfos)

	// 4. 测试 FindMethodByLine (单独测试)
	t.Run("FindMethodByLine", func(t *testing.T) {
		info, id := mr.FindMethodByLine(testFileName, 6)
		if info.UniqId == "" {
			t.Fatal("FindMethodByLine failed to find target method")
		}
		if id != targetID {
			t.Errorf("Expected ID %s, got %s", targetID, id)
		}
		if info.Name != "target" {
			t.Errorf("Expected name 'target', got '%s'", info.Name)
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
