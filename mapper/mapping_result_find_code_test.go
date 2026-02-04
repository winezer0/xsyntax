package mapper

import (
	"os"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
)

func TestFindCodeByParsedInfo_Integration(t *testing.T) {
	// 1. 准备测试文件
	testFileName := "TestFindCode.java"
	src := []byte(`class TestFindCode {
    void caller() {
        target();
    }

    void target() {
        // Line 6 is here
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
		string(symodels.MethodStart):  6,
		string(symodels.MethodEnd):    9,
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
		string(symodels.MethodStart):  11,
		string(symodels.MethodEnd):    13,
	}

	classMethods := []map[string]interface{}{callerMethod, targetMethod, helperMethod}
	classInfo := map[string]interface{}{
		string(symodels.ClassName):    "TestFindCode",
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

	// 4. 执行测试：查找第 7 行（在 target 方法内）
	// 注意：Line 6 is start of target, line 7 is inside.
	targetCode, calleeCodes, callerCodes := FindMethodCodeCalleeCallerInfo(testFileName, 7, mr)

	// 5. 验证结果
	// 5.1 验证目标代码
	if targetCode == "" {
		t.Error("Target code is empty")
	} else {
		t.Logf("Target Code:\n%s", targetCode)
	}

	// 5.2 验证 Callee (应包含 helper)
	if len(calleeCodes) != 1 {
		t.Errorf("Expected 1 callee, got %d", len(calleeCodes))
	} else {
		t.Logf("Callee Code:\n%s", calleeCodes[0])
	}

	// 5.3 验证 Caller (应包含 caller)
	if len(callerCodes) != 1 {
		t.Errorf("Expected 1 caller, got %d", len(callerCodes))
	} else {
		t.Logf("Caller Code:\n%s", callerCodes[0])
	}
}
