package mapper

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/winezer0/xsyntax/langsparser"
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
	targetID := buildStableMethodID(testFileName, "target", 6)
	callerID := buildStableMethodID(testFileName, "caller", 2)
	helperID := buildStableMethodID(testFileName, "helper", 11)
	targetMethod := symodels.MethodInfo{
		UniqId: targetID,
		Name:   "target",
		File:   testFileName,
		Start:  6,
		End:    9,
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
		Start:  11,
		End:    13,
	}
	classInfo := symodels.ClassInfo{
		UniqID:  "class_test_id",
		Name:    "TestFindCode",
		Methods: []symodels.MethodInfo{callerMethod, targetMethod, helperMethod},
	}
	parsedInfos := map[string]*symodels.ParsedInfo{
		testFileName: {
			File:       testFileName,
			ClassInfos: []symodels.ClassInfo{classInfo},
		},
	}
	// 3. 构建 MappingResult
	mb := NewMapBuilder()
	mr := mb.BuildAllMaps(parsedInfos)

	// 4. 执行测试：查找第 7 行（在 target 方法内）
	// 注意：Line 6 is start of target, line 7 is inside.
	targetCode, calleeCodes, callerCodes := mr.FindMethodCodeCalleeCallerInfo(testFileName, 7)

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

func TestFindCodeByPathAndLineWithParserAndMapper(t *testing.T) {
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata")
	config := &symodels.ParserConfig{
		ProjectPath: testDataDir,
		CacheFile:   "",
		Workers:     1,
	}

	parser, err := langsparser.NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	parsedInfosMap, err := parser.ParseProject(testDataDir)
	if err != nil {
		t.Fatalf("Parse project failed: %v", err)
	}

	mb := NewMapBuilder()
	mr := mb.BuildAllMaps(parsedInfosMap)
	jsFile := filepath.Join(testDataDir, "javascript", "test1.js")

	t.Run("functionCode", func(t *testing.T) {
		info, id := mr.FindMethodByLine(jsFile, 4)
		if id == "" || info.UniqId == "" {
			t.Fatal("Expected method ID to be found")
		}
		if info.Name != "add" {
			t.Fatalf("Expected method add, got %s", info.Name)
		}
		targetCode, calleeCodes, callerCodes := mr.FindMethodCodeCalleeCallerInfo(jsFile, 4)
		if targetCode == "" || !strings.Contains(targetCode, "function add") {
			t.Fatal("Expected target code to contain function add")
		}
		t.Logf("Target Code:\n%s", targetCode)
		if len(calleeCodes) != 0 {
			t.Fatalf("Expected no callee code, got %d", len(calleeCodes))
		}
		if len(calleeCodes) == 0 {
			t.Log("Callee Codes: empty")
		}
		foundCaller := false
		for _, caller := range callerCodes {
			if strings.Contains(caller, "helper.calcTotal(add(x, y))") {
				foundCaller = true
				break
			}
		}
		for i, caller := range callerCodes {
			t.Logf("Caller Code[%d]:\n%s", i, caller)
		}
		if !foundCaller {
			t.Fatal("Expected caller code to include helper.calcTotal(add(x, y))")
		}
	})

	t.Run("classMethodCode", func(t *testing.T) {
		info, id := mr.FindMethodByLine(jsFile, 22)
		if id == "" || info.UniqId == "" {
			t.Fatal("Expected method ID to be found")
		}
		if info.Name != "calcTotal" || info.Class != "MathHelper" {
			t.Fatalf("Expected MathHelper.calcTotal, got %s.%s", info.Class, info.Name)
		}
		targetCode, calleeCodes, callerCodes := mr.FindMethodCodeCalleeCallerInfo(jsFile, 22)
		if targetCode == "" || !strings.Contains(targetCode, "calcTotal") {
			t.Fatal("Expected target code to contain calcTotal")
		}
		t.Logf("Target Code:\n%s", targetCode)
		if len(calleeCodes) != 0 {
			t.Fatalf("Expected no callee code, got %d", len(calleeCodes))
		}
		if len(calleeCodes) == 0 {
			t.Log("Callee Codes: empty")
		}
		for i, caller := range callerCodes {
			t.Logf("Caller Code[%d]:\n%s", i, caller)
		}
		if len(callerCodes) != 0 {
			t.Fatalf("Expected no caller code, got %d", len(callerCodes))
		}
	})

	t.Run("globalCodeBlock", func(t *testing.T) {
		info, id := mr.FindMethodByLine(jsFile, 33)
		if id == "" || info.UniqId == "" {
			t.Fatal("Expected method ID to be found")
		}
		if info.Name != "GLOBAL_CODE" {
			t.Fatalf("Expected GLOBAL_CODE, got %s", info.Name)
		}
		targetCode, calleeCodes, callerCodes := mr.FindMethodCodeCalleeCallerInfo(jsFile, 33)
		if targetCode == "" || !strings.Contains(targetCode, "const total = helper.calcTotal(add(x, y));") {
			t.Fatal("Expected target code to include global calculation line")
		}
		t.Logf("Target Code:\n%s", targetCode)
		foundAdd := false
		foundFormatName := false
		foundCalcTotal := false
		for _, callee := range calleeCodes {
			if strings.Contains(callee, "function add") {
				foundAdd = true
			}
			if strings.Contains(callee, "function formatName") {
				foundFormatName = true
			}
			if strings.Contains(callee, "calcTotal") {
				foundCalcTotal = true
			}
		}
		for i, callee := range calleeCodes {
			t.Logf("Callee Code[%d]:\n%s", i, callee)
		}
		if len(calleeCodes) == 0 {
			t.Log("Callee Codes: empty")
		}
		for i, caller := range callerCodes {
			t.Logf("Caller Code[%d]:\n%s", i, caller)
		}
		if !foundAdd || !foundFormatName || !foundCalcTotal {
			t.Fatalf("Expected callee codes to include add=%v formatName=%v calcTotal=%v", foundAdd, foundFormatName, foundCalcTotal)
		}
		if len(callerCodes) != 0 {
			t.Fatalf("Expected no caller codes for global code, got %d", len(callerCodes))
		}
	})
}

func TestFindCodeByAllLanguages(t *testing.T) {
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata")
	cases := []struct {
		name           string
		langDir        string
		fileName       string
		line           int
		expectContains string
	}{
		{name: "asp", langDir: "asp", fileName: "test1.asp", line: 8, expectContains: "Function Add"},
		{name: "aspx", langDir: "aspx", fileName: "test1.aspx", line: 29, expectContains: "Page_Load"},
		{name: "csharp", langDir: "csharp", fileName: "test1.cs", line: 18, expectContains: "Add"},
		{name: "go", langDir: "go", fileName: "test1.go", line: 16, expectContains: "func main"},
		{name: "java", langDir: "java", fileName: "Test1.java", line: 20, expectContains: "increment"},
		{name: "javascript", langDir: "javascript", fileName: "test1.js", line: 4, expectContains: "function add"},
		{name: "php", langDir: "php", fileName: "test1.php", line: 6, expectContains: "function add"},
		{name: "python", langDir: "python", fileName: "test1.py", line: 4, expectContains: "def add"},
		{name: "typescript", langDir: "typescript", fileName: "test1.ts", line: 4, expectContains: "function greeter"},
	}
	for _, tc := range cases {
		langPath := filepath.Join(testDataDir, tc.langDir)
		config := &symodels.ParserConfig{ProjectPath: langPath, CacheFile: "", Workers: 1}
		parser, err := langsparser.NewLangsParser(config)
		if err != nil {
			t.Fatalf("Failed to create parser: %v", err)
		}
		parsedInfosMap, err := parser.ParseProject(langPath)
		if err != nil {
			t.Fatalf("Parse project failed: %v", err)
		}
		mr := NewMapBuilder().BuildAllMaps(parsedInfosMap)
		filePath := filepath.Join(langPath, tc.fileName)
		targetCode, _, _ := mr.FindMethodCodeCalleeCallerInfo(filePath, tc.line)
		if targetCode == "" || !strings.Contains(targetCode, tc.expectContains) {
			t.Fatalf("Expected code containing %s", tc.expectContains)
		}
		t.Logf("[%s] Target Code:\n%s", tc.name, targetCode)
	}
	config := &symodels.ParserConfig{ProjectPath: testDataDir, CacheFile: "", Workers: 1}
	parser, err := langsparser.NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}
	parsedInfosMap, err := parser.ParseProject(testDataDir)
	if err != nil {
		t.Fatalf("Parse project failed: %v", err)
	}
	mr := NewMapBuilder().BuildAllMaps(parsedInfosMap)
	for _, tc := range cases {
		filePath := filepath.Join(testDataDir, tc.langDir, tc.fileName)
		targetCode, _, _ := mr.FindMethodCodeCalleeCallerInfo(filePath, tc.line)
		if targetCode == "" || !strings.Contains(targetCode, tc.expectContains) {
			t.Fatalf("Expected code containing %s", tc.expectContains)
		}
		t.Logf("[all] %s Target Code:\n%s", tc.name, targetCode)
	}
}
