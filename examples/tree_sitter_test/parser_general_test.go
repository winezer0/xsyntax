package test

import (
	"fmt"
	"os"
	"testing"

	"github.com/winezer0/xsyntax/internal/analysis"
	"github.com/winezer0/xsyntax/internal/logging"
	"github.com/winezer0/xsyntax/symodels"
)

func TestXSyntaxParserFull(t *testing.T) {
	// 初始化日志系统
	err := logging.InitLogger(logging.NewLogConfig("", "", ""))
	defer logging.Sync()

	// 创建测试PHP代码
	testPHPCode := `<?php
namespace App\Controllers;

use App\Models\User;
use App\Services\AuthService;

class UserController {
    private $authService;
    protected $userModel;
    
    public function __construct(AuthService $authService) {
        $this->authService = $authService;
        $this->userModel = new User();
    }
    
    public function index() {
        $users = $this->userModel->getAllUsers();
        return view('users.index', compact('users'));
    }
    
    public function show($id) {
        $user = $this->userModel->findById($id);
        if (!$user) {
            return response()->json(['error' => 'User not found'], 404);
        }
        return response()->json($user);
    }
    
    private function validateUser($data) {
        $rules = [
            'name' => 'required|string|max:255',
            'email' => 'required|email|unique:users'
        ];
        return validator($data, $rules);
    }
}

function globalFunction($param1, $param2 = 'default') {
    global $globalVar;
    static $counter = 0;
    $counter++;
    
    return $param1 . $param2 . $counter;
}

interface UserInterface {
    public function getName();
    public function getEmail();
}

abstract class BaseModel {
    protected $table;
    
    abstract public function save();
    
    public function find($id) {
        return "Finding record with ID: " . $id;
    }
}

const APP_VERSION = '1.0.0';
define('DEBUG_MODE', true);

$globalVar = 'test';
$users = ['john', 'jane', 'bob'];
?>`

	fmt.Println("开始测试PHP解析器...")

	// 创建临时PHP文件
	tempFile := "test_sample.php"
	if err := os.WriteFile(tempFile, []byte(testPHPCode), 0644); err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tempFile)

	// 创建PHP解析器
	phpParser := analysis.NewPHPLanguageParser()
	if phpParser == nil {
		t.Fatal("创建PHP解析器失败")
	}

	// 读取文件内容
	sourceCode, err := os.ReadFile(tempFile)
	if err != nil {
		t.Fatalf("读取文件失败: %v", err)
	}

	// 解析单个文件
	result, err := phpParser.ParseFile(tempFile, sourceCode)
	if err != nil {
		t.Fatalf("解析文件失败: %v", err)
	}

	if result.Error != nil {
		t.Fatalf("解析文件出错: %v", result.Error)
	}

	parsedInfo := result.ParsedInfo

	// 打印解析结果
	fmt.Println("\n=== 解析结果 ===")

	fmt.Printf("\n方法信息 (%d个):\n", len(parsedInfo.MethodInfos))
	for i, method := range parsedInfo.MethodInfos {
		fmt.Printf("  %d. %s (行 %d-%d)\n",
			i+1,
			method[string(symodels.MethodName)],
			method[string(symodels.MethodStart)],
			method[string(symodels.MethodEnd)])

		if params, ok := method[string(symodels.MethodParams)].([]map[string]interface{}); ok && len(params) > 0 {
			fmt.Printf("     参数: ")
			for j, param := range params {
				if j > 0 {
					fmt.Printf(", ")
				}
				fmt.Printf("%s", param["name"])
				if paramType, exists := param["type"]; exists && paramType != "" {
					fmt.Printf(":%s", paramType)
				}
			}
			fmt.Println()
		}
	}

	fmt.Printf("\n类信息 (%d个):\n", len(parsedInfo.ClassInfos))
	for i, class := range parsedInfo.ClassInfos {
		fmt.Printf("  %d. %s (行 %d-%d)\n",
			i+1,
			class[string(symodels.ClassName)],
			class[string(symodels.ClassStart)],
			class[string(symodels.ClassEnd)])

		if isInterface, ok := class[string(symodels.ClassIsInterface)].(bool); ok && isInterface {
			fmt.Printf("     类型: 接口\n")
		} else {
			fmt.Printf("     类型: 类\n")
		}

		if extends, ok := class[string(symodels.ClassExtends)].(string); ok && extends != "" {
			fmt.Printf("     继承: %s\n", extends)
		}

		if interfaces, ok := class[string(symodels.ClassInterfaces)].([]string); ok && len(interfaces) > 0 {
			fmt.Printf("     实现接口: %v\n", interfaces)
		}
	}

	fmt.Printf("\n变量信息 (%d个):\n", len(parsedInfo.VariableInfos))
	for i, variable := range parsedInfo.VariableInfos {
		if i >= 10 { // 只显示前10个变量
			fmt.Printf("  ... 还有 %d 个变量\n", len(parsedInfo.VariableInfos)-10)
			break
		}
		fmt.Printf("  %d. %s (行 %d)\n",
			i+1,
			variable[string(symodels.VarName)],
			variable[string(symodels.VarStart)])
	}

	fmt.Printf("\n依赖信息:\n")
	dependentInfos := parsedInfo.DependInfos
	if dependentInfos != nil {
		if namespaces, exists := dependentInfos["namespaces"].([]map[string]interface{}); exists {
			fmt.Printf("  命名空间 (%d个): ", len(namespaces))
			for i, ns := range namespaces {
				if i > 0 {
					fmt.Printf(", ")
				}
				fmt.Printf("%s", ns["name"])
			}
			fmt.Println()
		}

		if imports, exists := dependentInfos["imports"].([]map[string]interface{}); exists {
			fmt.Printf("  导入语句 (%d个): ", len(imports))
			for i, imp := range imports {
				if i > 0 {
					fmt.Printf(", ")
				}
				fmt.Printf("%s", imp["type"])
			}
			fmt.Println()
		}
	}

	fmt.Println("\n✅ PHP解析器测试完成！")
}
