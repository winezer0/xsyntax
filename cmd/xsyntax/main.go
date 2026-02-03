package main

import (
	"errors"
	"fmt"
	"github.com/winezer0/xsyntax/internal/langsparser"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/winezer0/xsyntax/internal/analysis"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/cmdutils"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"

	"github.com/jessevdk/go-flags"
)

const (
	AppName      = "xsyntax"
	AppShortDesc = "Multilingual code syntax parser"
	AppLongDesc  = "Multilingual code syntax parser"
	AppVersion   = "0.0.1"
	BuildDate    = "2025-12-30"
)

// Options 命令行参数结构
type Options struct {
	ProjectName string `short:"n" long:"project-name" description:"项目名称" default:"default_project"`
	ProjectPath string `short:"p" long:"project-path" description:"项目路径（目录模式）"`
	Workers     int    `short:"w" long:"workers" description:"并发工作线程数" default:"0"`

	ExPathDirs []string `long:"expathdirs" description:"忽略目录，逗号分隔或多次指定，例如: vendor,node_modules,.git"`
	Languages  []string `long:"languages" description:"解析语言列表，逗号分隔，例如: js,ts,go"`
	OutputDir  string   `short:"o" long:"output-dir" description:"输出目录" default:"output"`

	// 日志配置
	LogFile       string `long:"lf" description:"日志文件路径(默认仅输出到控制台)" default:""`
	LogLevel      string `long:"ll" description:"日志级别: debug/info/warn/error" default:"info" choice:"debug" choice:"info" choice:"warn" choice:"error"`
	ConsoleFormat string `long:"lc" description:"控制台日志格式, 支持T(time),L(level),C(caller),F(func),M(消息), 为空或off时关闭" default:"L C M"`
	Version       bool   `short:"v" long:"version" description:"show version"`
}

// validateOptions 验证命令行参数
func validateOptions(opts *Options) error {
	if opts.ProjectPath == "" {
		return fmt.Errorf("需要指定项目路径")
	}

	// 检查工作线程数
	if opts.Workers < 1 {
		opts.Workers = runtime.NumCPU()
	}
	return nil
}

func main() {
	// 解析命令行参数
	var opts Options
	flgparser := flags.NewParser(&opts, flags.Default)
	flgparser.Usage = "[OPTIONS]"
	flgparser.ShortDescription = AppShortDesc
	flgparser.LongDescription = AppLongDesc

	// 解析命令行参数
	if _, err := flgparser.Parse(); err != nil {
		if errors.Is(err, flags.ErrHelp) {
			os.Exit(0)
		}
		fmt.Fprintf(os.Stderr, "flag parsing error: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志系统
	logCfg := logging.NewLogConfig(opts.LogLevel, opts.LogFile, opts.ConsoleFormat)
	if err := logging.InitLogger(logCfg); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logging.Sync()

	// 新增：判断是否需要显示版本信息
	if opts.Version {
		fmt.Printf("%s version %s\n", AppName, AppVersion)
		fmt.Printf("Build Date: %s\n", BuildDate)
		os.Exit(0) // 显示后退出，不执行后续逻辑
	}

	// 语言列表、忽略目录支持逗号拆分
	if len(opts.Languages) == 1 && opts.Languages[0] != "" && cmdutils.ContainsComma(opts.Languages[0]) {
		opts.Languages = cmdutils.SplitComma(opts.Languages[0])
	}
	if len(opts.ExPathDirs) == 1 && opts.ExPathDirs[0] != "" && cmdutils.ContainsComma(opts.ExPathDirs[0]) {
		opts.ExPathDirs = cmdutils.SplitComma(opts.ExPathDirs[0])
	}

	// 验证参数
	if err := validateOptions(&opts); err != nil {
		logging.Fatalf("options validation error: %v\n", err)
	}

	projectPath := opts.ProjectPath
	logging.Infof("启动 %s %s", AppName, AppVersion)
	logging.Infof("项目路径: %s", projectPath)
	logging.Infof("项目名称: %s", opts.ProjectName)
	logging.Infof("工作线程: %d", opts.Workers)
	logging.Infof("输出目录: %s", opts.OutputDir)

	// 检查项目路径是否存在
	if !utils.DirExists(projectPath) {
		logging.Errorf("项目路径不存在: %s", projectPath)
		os.Exit(1)
	}

	// 确保输出目录存在
	if err := utils.EnsureDir(opts.OutputDir, false); err != nil {
		logging.Errorf("创建输出目录失败: %v", err)
		os.Exit(1)
	}

	// 创建解析器配置
	config := &symodels.ParserConfig{
		ProjectName: opts.ProjectName,
		ProjectPath: projectPath,
		Workers:     opts.Workers,
		Languages:   opts.Languages,
		ExPathDirs:  opts.ExPathDirs,
	}

	// 创建多语言解析器
	xparser, err := langsparser.NewMultiLanguageParser(config)
	if err != nil {
		logging.Errorf("创建解析器失败: %v", err)
		os.Exit(1)
	}

	startTime := time.Now()
	logging.Infof("开始解析项目...")

	parsedInfos := make(map[string]*symodels.ParsedInfo)
	var parseResults []*symodels.FileParseResult
	if utils.FileExists(projectPath) {
		content, err := os.ReadFile(projectPath)
		if err != nil {
			logging.Errorf("读取文件失败: %v", err)
			os.Exit(1)
		}
		info, _, err := xparser.ParseFile(projectPath, content)
		if err != nil {
			logging.Errorf("解析文件失败: %v", err)
			os.Exit(1)
		}
		fileBase := filepath.Base(projectPath)
		parsedInfos[fileBase] = info
		parseResults = []*symodels.FileParseResult{{RelativePath: fileBase, ParsedInfo: info, Error: nil}}
	} else {
		pr, err := xparser.ParseProject(config.ProjectPath)
		if err != nil {
			logging.Errorf("解析失败: %v", err)
			os.Exit(1)
		}
		parseResults = pr
		for _, result := range parseResults {
			parsedInfos[result.RelativePath] = result.ParsedInfo
		}
	}

	// 构建映射关系
	logging.Infof("开始构建映射关系...")
	mapBuilder := analysis.NewMapBuilder()
	mappingResult := mapBuilder.BuildAllMaps(parsedInfos)

	totalTime := time.Since(startTime)
	logging.Infof("解析完成，总用时: %.2f 秒", totalTime.Seconds())

	// 保存解析结果
	if err := saveResults(parsedInfos, mappingResult, opts.ProjectName, opts.OutputDir); err != nil {
		logging.Errorf("保存结果失败: %v", err)
		os.Exit(1)
	}

	// 打印统计信息
	printStatistics(parsedInfos, mappingResult, totalTime)

	logging.Infof("程序执行完成")
}

// printStatistics 打印统计信息
func printStatistics(parsedInfos map[string]*symodels.ParsedInfo, mappingResult *analysis.MappingResult, totalTime time.Duration) {
	totalFiles := len(parsedInfos)
	totalMethods := 0
	totalClasses := 0
	totalVariables := 0

	for _, info := range parsedInfos {
		totalMethods += len(info.MethodInfos)
		totalClasses += len(info.ClassInfos)
		totalVariables += len(info.VariableInfos)
	}

	// 获取映射统计信息
	mapStats := mappingResult.GetStatistics()

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Printf("📊 解析器统计信息\n")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("📁 解析文件数: %d\n", totalFiles)
	fmt.Printf("🔧 方法总数: %d (唯一方法名: %d)\n", totalMethods, mapStats["unique_method_names"])
	fmt.Printf("🏗️  类总数: %d (唯一类名: %d)\n", totalClasses, mapStats["unique_class_names"])
	fmt.Printf("📝 变量总数: %d\n", totalVariables)
	fmt.Printf("📦 命名空间数: %d\n", mapStats["unique_namespaces"])
	fmt.Printf("🔗 类方法全名: %d\n", mapStats["class_method_fullnames"])
	fmt.Printf("⏱️  总用时: %.2f 秒\n", totalTime.Seconds())

	if totalFiles > 0 {
		fmt.Printf("⚡ 平均速度: %.2f 文件/秒\n", float64(totalFiles)/totalTime.Seconds())
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("💡 映射功能已启用，支持以下查询:\n")
	fmt.Printf("   • 根据方法名查找方法信息\n")
	fmt.Printf("   • 根据类名查找类信息\n")
	fmt.Printf("   • 根据命名空间查找类\n")
	fmt.Printf("   • 在指定类中查找方法\n")
	fmt.Println(strings.Repeat("=", 60))
}

// saveResults 保存解析结果到文件
func saveResults(parsedInfos map[string]*symodels.ParsedInfo, mappingResult *analysis.MappingResult, projectName, outputDir string) error {
	logging.Infof("正在保存解析结果到: %s", outputDir)

	// 分离不同类型的信息
	allMethods := make([]map[string]interface{}, 0)
	allClasses := make([]map[string]interface{}, 0)
	allVariables := make([]map[string]interface{}, 0)
	allDependents := make([]map[string]interface{}, 0)

	fileStats := make(map[string]interface{})

	for filePath, info := range parsedInfos {
		// 为每个文件的信息添加文件路径
		for _, method := range info.MethodInfos {
			method["file_path"] = filePath
			allMethods = append(allMethods, method)
		}

		for _, class := range info.ClassInfos {
			class["file_path"] = filePath
			allClasses = append(allClasses, class)
		}

		for _, variable := range info.VariableInfos {
			variable["file_path"] = filePath
			allVariables = append(allVariables, variable)
		}

		// 依赖信息处理
		if info.DependInfos != nil {
			depInfo := map[string]interface{}{
				"file_path":    filePath,
				"dependencies": info.DependInfos,
			}
			allDependents = append(allDependents, depInfo)
		}

		// 文件统计信息
		fileStats[filePath] = map[string]interface{}{
			"methods":   len(info.MethodInfos),
			"classes":   len(info.ClassInfos),
			"variables": len(info.VariableInfos),
		}
	}

	// 保存完整结果
	fullResultFile := filepath.Join(outputDir, fmt.Sprintf("%s_full_results.json", projectName))
	if err := utils.SaveJSON(fullResultFile, parsedInfos); err != nil {
		return fmt.Errorf("保存完整结果失败: %w", err)
	}

	// 保存分类结果和映射结果
	files := map[string]interface{}{
		fmt.Sprintf("%s_methods.json", projectName):         allMethods,
		fmt.Sprintf("%s_classes.json", projectName):         allClasses,
		fmt.Sprintf("%s_variables.json", projectName):       allVariables,
		fmt.Sprintf("%s_dependents.json", projectName):      allDependents,
		fmt.Sprintf("%s_stats.json", projectName):           fileStats,
		fmt.Sprintf("%s_method_name_map.json", projectName): mappingResult.MethodNameToIDs,
		fmt.Sprintf("%s_class_name_map.json", projectName):  mappingResult.ClassNameToIDs,
		fmt.Sprintf("%s_namespace_map.json", projectName):   mappingResult.ClassNamespaceToIDs,
		fmt.Sprintf("%s_mapping_stats.json", projectName):   mappingResult.GetStatistics(),
	}

	for filename, data := range files {
		filePath := filepath.Join(outputDir, filename)
		if err := utils.SaveJSON(filePath, data); err != nil {
			return fmt.Errorf("保存文件 %s 失败: %w", filename, err)
		}
	}

	logging.Infof("解析结果已保存到: %s", outputDir)
	return nil
}
