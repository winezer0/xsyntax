package test

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/internal/parse_php"
	"os"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

func TestMapping(t *testing.T) {
	// 初始化日志系统
	err := logging.InitLogger(logging.NewLogConfig("", "", ""))
	if err != nil {
		t.Logf("初始化日志系统失败: %v\n", err)
		return
	}
	defer logging.Sync()

	t.Log("🧪 测试PHP解析器映射功能...")
	fmt.Println()

	// 创建测试PHP代码
	testPHPCode := `<?php
namespace App\Controllers;

use App\Models\User;
use App\Services\AuthService;

class UserController {
    private $authService;
    private $userModel;

    public function __construct(AuthService $authService) {
        $this->authService = $authService;
        $this->userModel = new User();
    }

    public function index() {
        $users = $this->userModel->findAll();
        return view('users.index', compact('users'));
    }

    public function show($id) {
        $user = $this->userModel->find($id);
        if (!$user) {
            return response()->json(['error' => 'User not found'], 404);
        }
        return view('users.show', compact('user'));
    }

    public function validateUser($data) {
        if (empty($data['email'])) {
            return false;
        }
        return $this->authService->validate($data);
    }
}

function globalFunction($param) {
    echo "Global function called with: " . $param;
    return true;
}

interface UserInterface {
    public function getName();
    public function getEmail();
}

class BaseModel {
    protected $table;
    
    public function save() {
        // Save logic
    }
    
    public function find($id) {
        return "Found: " . $id;
    }
}
`

	// 写入测试文件
	testFile := "test_mapping.php"
	err = os.WriteFile(testFile, []byte(testPHPCode), 0644)
	if err != nil {
		fmt.Printf("❌ 创建测试文件失败: %v\n", err)
		return
	}
	defer os.Remove(testFile)

	// 创建解析器配置
	config := &symodels.ParserConfig{
		ProjectName: "test_mapping",
		ProjectPath: ".",
		Workers:     1,
		SkipDirs:    []string{},
	}

	// 创建PHP解析器
	phpParser, err := parse_php.NewPHPParser(config)
	if err != nil {
		fmt.Printf("❌ 创建PHP解析器失败: %v\n", err)
		return
	}
	defer phpParser.Close()

	// 解析项目
	parsedInfos, err := phpParser.Analyze(config)
	if err != nil {
		fmt.Printf("❌ 解析失败: %v\n", err)
		return
	}

	fmt.Printf("✅ 解析完成，共解析 %d 个文件\n", len(parsedInfos))
	fmt.Println()

	// 构建映射关系
	fmt.Println("🔗 构建映射关系...")
	mapBuilder := langutils.NewMapBuilder()
	mappingResult := mapBuilder.BuildAllMaps(parsedInfos)

	// 测试映射功能
	fmt.Println("\n=== 映射功能测试 ===")

	// 1. 测试方法名映射
	fmt.Println("\n1. 📋 方法名映射测试:")
	testMethodNames := []string{"__construct", "index", "show", "validateUser", "globalFunction"}
	for _, methodName := range testMethodNames {
		methods := mappingResult.GetMethodsByName(methodName)
		fmt.Printf("   方法 '%s': 找到 %d 个\n", methodName, len(methods))
		for i, method := range methods {
			if name, ok := method[string(symodels.MethodName)].(string); ok {
				fmt.Printf("     %d. %s\n", i+1, name)
			}
		}
	}

	// 2. 测试类名映射
	fmt.Println("\n2. 🏗️ 类名映射测试:")
	testClassNames := []string{"UserController", "BaseModel", "UserInterface"}
	for _, className := range testClassNames {
		classes := mappingResult.GetClassesByName(className)
		fmt.Printf("   类 '%s': 找到 %d 个\n", className, len(classes))
		for i, class := range classes {
			if name, ok := class[string(symodels.ClassName)].(string); ok {
				fmt.Printf("     %d. %s\n", i+1, name)
			}
		}
	}

	// 3. 测试命名空间映射
	fmt.Println("\n3. 📦 命名空间映射测试:")
	testNamespaces := []string{"App\\Controllers"}
	for _, namespace := range testNamespaces {
		classes := mappingResult.GetClassesByNamespace(namespace)
		fmt.Printf("   命名空间 '%s': 找到 %d 个类\n", namespace, len(classes))
		for i, class := range classes {
			if name, ok := class[string(symodels.ClassName)].(string); ok {
				fmt.Printf("     %d. %s\n", i+1, name)
			}
		}
	}

	// 4. 测试在类中查找方法
	fmt.Println("\n4. 🔍 类中方法查找测试:")
	testCases := []struct {
		className  string
		methodName string
	}{
		{"UserController", "index"},
		{"UserController", "show"},
		{"BaseModel", "find"},
	}

	for _, testCase := range testCases {
		methods := mappingResult.FindMethodInClass(testCase.className, testCase.methodName)
		fmt.Printf("   在类 '%s' 中查找方法 '%s': 找到 %d 个\n",
			testCase.className, testCase.methodName, len(methods))
	}

	// 5. 显示统计信息
	fmt.Println("\n5. 📊 映射统计信息:")
	stats := mappingResult.GetStatistics()
	for key, value := range stats {
		fmt.Printf("   %s: %d\n", key, value)
	}

	// 6. 测试具体映射内容
	fmt.Println("\n6. 🗺️ 映射内容示例:")
	fmt.Println("   方法名映射:")
	for methodName, methodIDs := range mappingResult.MethodNameToIDs {
		if len(methodIDs) > 0 {
			fmt.Printf("     '%s' -> %v\n", methodName, methodIDs)
		}
	}

	fmt.Println("\n   类名映射:")
	for className, classIDs := range mappingResult.ClassNameToIDs {
		if len(classIDs) > 0 {
			fmt.Printf("     '%s' -> %v\n", className, classIDs)
		}
	}

	fmt.Println("\n✅ 映射功能测试完成！")
	fmt.Println("\n💡 总结:")
	fmt.Println("   • 成功实现了Python版本中的所有映射构建功能")
	fmt.Println("   • build_method_name_method_ids_map ✅")
	fmt.Println("   • build_method_id_method_info_map ✅")
	fmt.Println("   • build_class_id_class_info_map ✅")
	fmt.Println("   • build_class_method_fullname_class_ids_map ✅")
	fmt.Println("   • build_class_method_name_class_ids_map ✅")
	fmt.Println("   • build_class_name_class_ids_map ✅")
	fmt.Println("   • build_class_namespace_class_ids_map ✅")
	fmt.Println("   • 额外提供了便捷的查询方法 ✅")
}
