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
	outputPath := filepath.Join(opts.OutputDir, "parsedInfo.json")
	if err := utils.SaveJSON(outputPath, parsedInfosMap); err != nil {
		logging.Fatalf("Failed to save results: %v", err)
	}
	if err := saveMappingResultMaps(opts.OutputDir, mappingResult); err != nil {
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

func saveMappingResultMaps(outputDir string, mappingResult *mapper.MappingResult) error {
	mapOutputs := map[string]interface{}{
		"map_method_name_to_ids.json":       mappingResult.MethodNameToIDs,
		"map_method_id_to_info.json":        mappingResult.MethodIDToInfo,
		"map_class_id_to_info.json":         mappingResult.ClassIDToInfo,
		"map_class_name_to_ids.json":        mappingResult.ClassNameToIDs,
		"map_class_namespace_to_ids.json":   mappingResult.ClassNamespaceToIDs,
		"map_file_to_method_ids.json":       mappingResult.FileToMethodIDs,
		"map_callee_to_caller_ids.json":     mappingResult.CalleeToCallerIDs,
	}
	for name, data := range mapOutputs {
		outputMap := filepath.Join(outputDir, name)
		if err := utils.SaveJSON(outputMap, data); err != nil {
			return err
		}
	}
	return nil
}
