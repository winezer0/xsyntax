package test

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langsparser"
	"io/ioutil"
	"testing"

	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

func TestMultiLanguageParser(t *testing.T) {
	// 初始化日志
	err := logging.InitLogger(logging.NewLogConfig("", "", ""))

	// 创建解析器配置
	config := &symodels.ParserConfig{
		Workers: 4,
	}

	// 创建多语言解析器
	multiParser, err := langsparser.NewMultiLanguageParser(config)
	if err != nil {
		t.Fatalf("创建多语言解析器失败: %v\n", err)
	}

	// 获取支持的语言
	languages := multiParser.GetSupportedLanguages()
	t.Log("支持的语言:")
	for _, lang := range languages {
		t.Logf("- %s\n", lang)
	}

	// 获取支持的文件扩展名
	extensions := multiParser.GetSupportedExtensions()
	fmt.Println("\n支持的文件扩展名:")
	for _, ext := range extensions {
		fmt.Printf("- %s\n", ext)
	}

	// 测试解析本地文件
	fmt.Println("\n测试解析本地文件:")
	testParseLocalFiles(multiParser)

	// 测试PHP解析
	fmt.Println("\n测试PHP解析:")
	testPHPParsing(multiParser)

	// 测试Java解析
	fmt.Println("\n测试Java解析:")
	testJavaParsing(multiParser)
}

// 测试解析本地文件
func testParseLocalFiles(multiParser *langsparser.MultiLanguageParser) {
	// 要解析的文件列表
	files := []string{
		"demo.php",
		"demo.java",
		"demo.jsp",
	}

	for _, file := range files {
		fmt.Printf("\n解析文件: %s\n", file)

		// 读取文件内容
		content, err := ioutil.ReadFile(file)
		if err != nil {
			fmt.Printf("读取文件失败: %v\n", err)
			continue
		}

		// 解析文件
		parsedInfo, lang, err := multiParser.ParseFile(file, content)
		if err != nil {
			fmt.Printf("解析文件失败: %v\n", err)
			continue
		}

		fmt.Printf("语言类型: %s\n", lang)
		fmt.Printf("类数量: %d\n", len(parsedInfo.ClassInfos))
		fmt.Printf("方法数量: %d\n", len(parsedInfo.MethodInfos))
		fmt.Printf("变量数量: %d\n", len(parsedInfo.VariableInfos))

		// 打印类信息
		if len(parsedInfo.ClassInfos) > 0 {
			fmt.Println("\n类信息:")
			for _, classInfo := range parsedInfo.ClassInfos {
				fmt.Printf("- 类名: %s\n", classInfo[string(symodels.ClassName)])
				fmt.Printf("  开始行: %d\n", classInfo[string(symodels.ClassStart)])
				fmt.Printf("  结束行: %d\n", classInfo[string(symodels.ClassEnd)])
			}
		}

		// 打印方法信息
		if len(parsedInfo.MethodInfos) > 0 {
			fmt.Println("\n方法信息:")
			for _, methodInfo := range parsedInfo.MethodInfos {
				fmt.Printf("- 方法名: %s\n", methodInfo[string(symodels.MethodName)])
				fmt.Printf("  开始行: %d\n", methodInfo[string(symodels.MethodStart)])
				fmt.Printf("  结束行: %d\n", methodInfo[string(symodels.MethodEnd)])
			}
		}
	}
}

func testPHPParsing(multiParser *langsparser.MultiLanguageParser) {
	// PHP代码示例
	phpCode := []byte(`<?php
namespace App\Controllers;

use App\Models\User;

class UserController {
    private $user;
    
    public function __construct() {
        $this->user = new User();
    }
    
    public function getUser($id) {
        return $this->user->find($id);
    }
    
    public function createUser($data) {
        return $this->user->create($data);
    }
}
`)

	// 解析PHP代码
	parsedInfo, lang, err := multiParser.ParseFile("test.php", phpCode)
	if err != nil {
		fmt.Printf("解析PHP代码失败: %v\n", err)
		return
	}

	fmt.Printf("语言类型: %s\n", lang)
	fmt.Printf("类数量: %d\n", len(parsedInfo.ClassInfos))
	fmt.Printf("方法数量: %d\n", len(parsedInfo.MethodInfos))

	// 打印类信息
	if len(parsedInfo.ClassInfos) > 0 {
		fmt.Println("\n类信息:")
		for _, classInfo := range parsedInfo.ClassInfos {
			fmt.Printf("- 类名: %s\n", classInfo[string(symodels.ClassName)])
			fmt.Printf("  开始行: %d\n", classInfo[string(symodels.ClassStart)])
			fmt.Printf("  结束行: %d\n", classInfo[string(symodels.ClassEnd)])
		}
	}

	// 打印方法信息
	if len(parsedInfo.MethodInfos) > 0 {
		fmt.Println("\n方法信息:")
		for _, methodInfo := range parsedInfo.MethodInfos {
			fmt.Printf("- 方法名: %s\n", methodInfo[string(symodels.MethodName)])
			fmt.Printf("  开始行: %d\n", methodInfo[string(symodels.MethodStart)])
			fmt.Printf("  结束行: %d\n", methodInfo[string(symodels.MethodEnd)])
		}
	}
}

func testJavaParsing(multiParser *langsparser.MultiLanguageParser) {
	// Java代码示例
	javaCode := []byte(`package com.example.demo;

import java.util.List;
import java.util.ArrayList;

public class Person {
    private String name;
    private int age;
    
    public Person(String name, int age) {
        this.name = name;
        this.age = age;
    }
    
    public String getName() {
        return name;
    }
    
    public int getAge() {
        return age;
    }
    
    public void setName(String name) {
        this.name = name;
    }
    
    public void setAge(int age) {
        this.age = age;
    }
}
`)

	// 解析Java代码
	parsedInfo, lang, err := multiParser.ParseFile("Person.java", javaCode)
	if err != nil {
		fmt.Printf("解析Java代码失败: %v\n", err)
		return
	}

	fmt.Printf("语言类型: %s\n", lang)
	fmt.Printf("类数量: %d\n", len(parsedInfo.ClassInfos))
	fmt.Printf("方法数量: %d\n", len(parsedInfo.MethodInfos))

	// 打印类信息
	if len(parsedInfo.ClassInfos) > 0 {
		fmt.Println("\n类信息:")
		for _, classInfo := range parsedInfo.ClassInfos {
			fmt.Printf("- 类名: %s\n", classInfo[string(symodels.ClassName)])
			fmt.Printf("  开始行: %d\n", classInfo[string(symodels.ClassStart)])
			fmt.Printf("  结束行: %d\n", classInfo[string(symodels.ClassEnd)])
		}
	}

	// 打印方法信息
	if len(parsedInfo.MethodInfos) > 0 {
		fmt.Println("\n方法信息:")
		for _, methodInfo := range parsedInfo.MethodInfos {
			fmt.Printf("- 方法名: %s\n", methodInfo[string(symodels.MethodName)])
			fmt.Printf("  开始行: %d\n", methodInfo[string(symodels.MethodStart)])
			fmt.Printf("  结束行: %d\n", methodInfo[string(symodels.MethodEnd)])
		}
	}
}
