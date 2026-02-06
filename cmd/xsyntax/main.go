package main

import (
	"errors"
	"fmt"
	"github.com/winezer0/xsyntax/langsparser"
	"github.com/winezer0/xsyntax/mapper"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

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

// Options command line arguments structure
type Options struct {
	ProjectName string `short:"n" long:"project-name" description:"Project name" default:"default_project"`
	ProjectPath string `short:"p" long:"project-path" description:"Project path (directory mode)"`
	Workers     int    `short:"w" long:"workers" description:"Concurrent worker threads" default:"0"`

	SkipDirs  []string `short:"s" long:"skipdirs" description:"Directories to skip, comma separated, e.g.: vendor,node_modules,.git"`
	Languages []string `short:"l" long:"languages" description:"Languages to parse, comma separated, e.g.: js,ts,go"`
	OutputDir string   `short:"o" long:"output-dir" description:"Output directory" default:"output"`

	// Log configuration
	LogFile       string `long:"lf" description:"Log file path (default console only)" default:""`
	LogLevel      string `long:"ll" description:"Log level: debug/info/warn/error" default:"info" choice:"debug" choice:"info" choice:"warn" choice:"error"`
	ConsoleFormat string `long:"lc" description:"Console log format, supports T(time),L(level),C(caller),F(func),M(message), empty or off to disable" default:"L C M"`
	Version       bool   `short:"v" long:"version" description:"show version"`
}

func main() {
	// Parse command line arguments
	opts, _ := InitOptionsArgs(1)

	// Create multi-language parser
	startTime := time.Now()

	// Create parser config, enable cache by default
	logging.Infof("Creating grammar parser...")
	cacheFile := utils.GenProjectFileName(opts.ProjectName, opts.ProjectPath, AppName, "cache")
	parserConfig := symodels.NewParserConfig(opts.ProjectName, opts.ProjectPath, opts.Workers, opts.SkipDirs, opts.Languages, cacheFile)
	parserInstance, err := langsparser.NewLangsParser(parserConfig)
	if err != nil {
		logging.Fatalf("Create grammar parser error: %v", err)
	}

	// Parse project
	logging.Infof("Starting to parse project code...")
	parsedInfosMap, err := parserInstance.ParseProject(opts.ProjectPath)
	if err != nil {
		logging.Fatalf("Parsing project code error: %v", err)
	}

	// Build mapping relationships
	logging.Infof("Building mapping relationships...")
	mapBuilder := mapper.NewMapBuilder()
	mappingResult := mapBuilder.BuildAllMaps(parsedInfosMap)

	// Print statistics
	printStatistics(parsedInfosMap, mappingResult, time.Since(startTime))

	// Save results
	if err := saveResults(parsedInfosMap, mappingResult, opts.ProjectName, opts.OutputDir); err != nil {
		logging.Fatalf("Failed to save results: %v", err)
	}

	logging.Infof("Program execution completed")
}

func InitOptionsArgs(minimumParams int) (*Options, *flags.Parser) {
	// Parse command line arguments
	opts := &Options{}
	parser := flags.NewParser(opts, flags.Default)
	parser.Usage = "[OPTIONS]"
	parser.ShortDescription = AppShortDesc
	parser.LongDescription = AppLongDesc

	// Check argument count
	if minimumParams > 0 && len(os.Args)-1 < minimumParams {
		parser.WriteHelp(os.Stdout)
		os.Exit(0)
	}

	// Parse arguments
	if _, err := parser.Parse(); err != nil {
		var flagsErr *flags.Error
		if errors.As(err, &flagsErr) && errors.Is(flagsErr.Type, flags.ErrHelp) {
			os.Exit(0)
		}
		logging.Errorf("Error:%v\n", err)
		os.Exit(1)
	}

	// Output version
	if opts.Version {
		fmt.Printf("%s version %s\n", AppName, AppVersion)
		fmt.Printf("Build Date: %s\n", BuildDate)
		os.Exit(0)
	}

	// Initialize logger
	logCfg := logging.NewLogConfig(opts.LogLevel, opts.LogFile, opts.ConsoleFormat)
	if err := logging.InitLogger(logCfg); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logging.Sync()

	// Check project path
	if !utils.DirExists(opts.ProjectPath) {
		logging.Fatalf("Project path does not exist: %s", opts.ProjectPath)
	}

	// Ensure output directory exists
	if err := utils.EnsureDir(opts.OutputDir, false); err != nil {
		logging.Fatalf("Failed to create output directory: %v", err)
	}

	// Handle comma-separated lists
	if len(opts.Languages) == 1 && opts.Languages[0] != "" && cmdutils.ContainsComma(opts.Languages[0]) {
		opts.Languages = cmdutils.SplitComma(opts.Languages[0])
	}
	if len(opts.SkipDirs) == 1 && opts.SkipDirs[0] != "" && cmdutils.ContainsComma(opts.SkipDirs[0]) {
		opts.SkipDirs = cmdutils.SplitComma(opts.SkipDirs[0])
	}

	// Check workers
	if opts.Workers < 1 {
		opts.Workers = runtime.NumCPU()
	}

	logging.Infof("Starting %s %s", AppName, AppVersion)
	logging.Infof("Project Path: %s", opts.ProjectPath)
	logging.Infof("Project Name: %s", opts.ProjectName)
	logging.Infof("Workers: %d", opts.Workers)
	logging.Infof("Output Directory: %s", opts.OutputDir)

	return opts, parser
}

// printStatistics prints parsing statistics
func printStatistics(parsedInfos map[string]*symodels.ParsedInfo, mappingResult *mapper.MappingResult, totalTime time.Duration) {
	totalFiles := len(parsedInfos)
	totalMethods := 0
	totalClasses := 0
	totalVariables := 0

	for _, info := range parsedInfos {
		totalMethods += len(info.MethodInfos)
		totalClasses += len(info.ClassInfos)
		totalVariables += len(info.VariableInfos)
	}

	// Get mapping statistics
	mapStats := mappingResult.GetStatistics()

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Printf("Parser Statistics\n")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("    Parsed Files: %d\n", totalFiles)
	fmt.Printf("    Total Methods: %d (Unique Names: %d)\n", totalMethods, mapStats["unique_method_names"])
	fmt.Printf("    Total Classes: %d (Unique Names: %d)\n", totalClasses, mapStats["unique_class_names"])
	fmt.Printf("    Total Variables: %d\n", totalVariables)
	fmt.Printf("    Total Namespaces: %d\n", mapStats["unique_namespaces"])
	fmt.Printf("    Class Method Fullnames: %d\n", mapStats["class_method_fullnames"])
	fmt.Printf("    Total Time: %.2f seconds\n", totalTime.Seconds())

	if totalFiles > 0 {
		fmt.Printf("⚡ Average Speed: %.2f files/second\n", float64(totalFiles)/totalTime.Seconds())
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Mapping enabled, supports the following queries:\n")
	fmt.Printf("   • Find method info by method name\n")
	fmt.Printf("   • Find class info by class name\n")
	fmt.Printf("   • Find class by namespace\n")
	fmt.Printf("   • Find method in specific class\n")
	fmt.Println(strings.Repeat("=", 60))
}

// saveResults saves the parsed results to files
func saveResults(parsedInfos map[string]*symodels.ParsedInfo, mappingResult *mapper.MappingResult, projectName, outputDir string) error {
	logging.Infof("Saving parsing results to: %s", outputDir)

	// Separate different types of info
	allMethods := make([]map[string]interface{}, 0)
	allClasses := make([]map[string]interface{}, 0)
	allVariables := make([]map[string]interface{}, 0)
	allDependents := make([]map[string]interface{}, 0)

	fileStats := make(map[string]interface{})

	for filePath, info := range parsedInfos {
		// Add file path to each item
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

		// Handle dependency info
		if info.DependInfos != nil {
			depInfo := map[string]interface{}{
				"file_path":    filePath,
				"dependencies": info.DependInfos,
			}
			allDependents = append(allDependents, depInfo)
		}

		// File statistics
		fileStats[filePath] = map[string]interface{}{
			"methods":   len(info.MethodInfos),
			"classes":   len(info.ClassInfos),
			"variables": len(info.VariableInfos),
		}
	}

	// Save full results
	fullResultFile := filepath.Join(outputDir, fmt.Sprintf("%s_full_results.json", projectName))
	if err := utils.SaveJSON(fullResultFile, parsedInfos); err != nil {
		return fmt.Errorf("failed to save full results: %w", err)
	}

	// Save categorized and mapped results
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
			return fmt.Errorf("failed to save file %s: %w", filename, err)
		}
	}

	logging.Infof("Parsing results saved to: %s", outputDir)
	return nil
}
