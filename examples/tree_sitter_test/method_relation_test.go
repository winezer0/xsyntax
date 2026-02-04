package test

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/internal/parse_php"

	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"

	"os"
	"testing"
)

func TestMethodRelation(t *testing.T) {
	// 初始化日志系统
	err := logging.InitLogger(logging.NewLogConfig("", "", ""))
	if err != nil {
		t.Logf("初始化日志系统失败: %v\n", err)
		return
	}
	defer logging.Sync()

	t.Log("🧪 测试PHP解析器方法关系分析功能...")

	// 创建测试PHP代码
	testPHPCode := `<?php
namespace App\Controllers;

use App\Services\AuthService;

class UserController {
    private $authService;
    private $userModel;

    public function __construct(AuthService $authService) {
        $this->authService = $authService;
        $this->userModel = new UserModel();
    }

    public function index() {
        $users = $this->userModel->findAll();
        return view('users.index', compact('users'));
    }

    public function show($id) {
        $user = $this->userModel->find($id);
        if (!$user) {
            return redirect()->back()->with('error', 'User not found');
        }
        return view('users.show', compact('user'));
    }

    public function validateUser($data) {
        $validator = new Validator($data);
        if (!$validator->passes()) {
            throw new ValidationException($validator->errors());
        }
        return $this->authService->authenticate($data);
    }
}

function globalFunction($param1, $param2) {
    $result = processData($param1);
    $helper = new Helper();
    return $helper->format($result);
}

interface UserInterface {
    public function getName();
    public function getEmail();
}

abstract class BaseModel {
    protected $table;
    
    public function save() {
        // 保存逻辑
    }
    
    public function find($id) {
        return $this->query()->where('id', $id)->first();
    }
}
?>`

	// 创建临时PHP文件
	tempFile := "temp_test_relation.php"
	err = os.WriteFile(tempFile, []byte(testPHPCode), 0644)
	if err != nil {
		fmt.Printf("创建临时文件失败: %v\n", err)
		return
	}
	defer os.Remove(tempFile)

	// 读取文件内容
	sourceCode, err := os.ReadFile(tempFile)
	if err != nil {
		fmt.Printf("读取文件失败: %v\n", err)
		return
	}

	// 创建PHP解析器
	phpParser := parse_php.NewPHPLanguageParser()
	if phpParser == nil {
		fmt.Printf("创建PHP解析器失败\n")
		return
	}

	// 解析单个文件
	fileResult, err := phpParser.ParseContent(tempFile, sourceCode)
	if err != nil {
		fmt.Printf("解析PHP文件失败: %v\n", err)
		return
	}

	// 创建解析结果映射
	parsedInfos := map[string]*symodels.ParsedInfo{
		tempFile: fileResult.ParsedInfo,
	}

	// 构建方法关系映射
	relationBuilder := langutils.NewMethodRelationBuilder()
	relationMap := relationBuilder.BuildMethodRelationMap(parsedInfos)

	// 修补被调用函数信息
	repairedInfos := relationBuilder.RepairParsedInfosCalledInfo(parsedInfos, relationMap, true)

	fmt.Println("\n=== 方法关系分析结果 ===")

	// 显示全局方法映射
	fmt.Printf("\n全局方法映射 (%d个):\n", len(relationMap.GlobalMethodNameToIDs))
	for methodName, methodIDs := range relationMap.GlobalMethodNameToIDs {
		fmt.Printf("  方法名: %s -> IDs: %v\n", methodName, methodIDs)
	}

	// 显示类名映射
	fmt.Printf("\n类名映射 (%d个):\n", len(relationMap.ClassNameToIDs))
	for className, classIDs := range relationMap.ClassNameToIDs {
		fmt.Printf("  类名: %s -> IDs: %v\n", className, classIDs)
	}

	// 显示类方法映射
	fmt.Printf("\n类方法映射 (%d个):\n", len(relationMap.ClassMethodNameToIDs))
	for methodName, classIDs := range relationMap.ClassMethodNameToIDs {
		fmt.Printf("  方法名: %s -> 类IDs: %v\n", methodName, classIDs)
	}

	// 显示方法调用关系修补结果
	fmt.Println("\n=== 方法调用关系修补结果 ===")
	for filePath, info := range repairedInfos {
		fmt.Printf("\n文件: %s\n", filePath)

		// 检查全局方法的调用关系
		if info.MethodInfos != nil {
			for _, methodInfo := range info.MethodInfos {
				if methodName, ok := methodInfo["name"].(string); ok {
					fmt.Printf("  全局方法: %s\n", methodName)
					if calledMethods, ok := methodInfo["called_methods"].([]map[string]interface{}); ok {
						for _, calledMethod := range calledMethods {
							if calledName, ok := calledMethod["name"].(string); ok {
								fmt.Printf("    调用: %s", calledName)
								if maySources, ok := calledMethod["may_sources"].(map[string]string); ok && len(maySources) > 0 {
									fmt.Printf(" -> 可能来源: %v", maySources)
								}
								fmt.Println()
							}
						}
					}
				}
			}
		}

		// 检查类方法的调用关系
		if info.ClassInfos != nil {
			for _, classInfo := range info.ClassInfos {
				if className, ok := classInfo["name"].(string); ok {
					fmt.Printf("  类: %s\n", className)
					if methods, ok := classInfo["methods"].([]map[string]interface{}); ok {
						for _, methodInfo := range methods {
							if methodName, ok := methodInfo["name"].(string); ok {
								fmt.Printf("    方法: %s\n", methodName)
								if calledMethods, ok := methodInfo["called_methods"].([]map[string]interface{}); ok {
									for _, calledMethod := range calledMethods {
										if calledName, ok := calledMethod["name"].(string); ok {
											fmt.Printf("      调用: %s", calledName)
											if maySources, ok := calledMethod["may_sources"].(map[string]string); ok && len(maySources) > 0 {
												fmt.Printf(" -> 可能来源: %v", maySources)
											}
											fmt.Println()
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}

	// 统计信息
	fmt.Println("\n=== 统计信息 ===")
	fmt.Printf("全局方法总数: %d\n", len(relationMap.GlobalMethodIDToInfo))
	fmt.Printf("类总数: %d\n", len(relationMap.ClassIDToInfo))
	fmt.Printf("唯一方法名数: %d\n", len(relationMap.GlobalMethodNameToIDs))
	fmt.Printf("唯一类名数: %d\n", len(relationMap.ClassNameToIDs))
	fmt.Printf("类方法名数: %d\n", len(relationMap.ClassMethodNameToIDs))
	fmt.Printf("类方法全名数: %d\n", len(relationMap.ClassMethodFullnameToIDs))

	fmt.Println("\n✅ 方法关系分析测试完成！")
}
