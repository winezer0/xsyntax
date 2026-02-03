package syntax

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langsparser"

	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

func Parse(ProjectName, ProjectPath string, Workers int, ExPathDirs []string) (map[string]*symodels.ParsedInfo, error) {
	// 1. 尝试加载缓存
	cacheFile := GenerateCacheFileName(ProjectName, ProjectPath)
	if cachedInfos, err := LoadCacheFromDisk(cacheFile); err == nil && cachedInfos != nil {
		logging.Infof("Using cached syntax info for project: %s", ProjectName)
		return cachedInfos, nil
	}

	// 创建解析器配置，默认开启缓存
	parserConfig := &symodels.ParserConfig{
		ProjectName: ProjectName,
		ProjectPath: ProjectPath,
		Workers:     Workers,
		ExPathDirs:  ExPathDirs,
	}

	// 创建多语言解析器
	logging.Infof("create grammar parser...")
	parserInstance, err := langsparser.NewMultiLanguageParser(parserConfig)
	if err != nil {
		return nil, fmt.Errorf("create grammar parser error: %v", err)
	}

	// 解析项目
	logging.Infof("start parsing the project code...")
	parseResults, err := parserInstance.ParseProject(ProjectPath)
	if err != nil {
		return nil, fmt.Errorf("parsing the project code error: %v", err)
	}

	// 构建解析结果映射
	parsedInfos := make(map[string]*symodels.ParsedInfo)
	for _, result := range parseResults {
		if result.Error == nil {
			parsedInfos[result.RelativePath] = result.ParsedInfo
			// 调试：打印解析结果的文件路径
			logging.Debugf("parse result: RelativePath=%s", result.RelativePath)
		}
	}

	// 2. 保存缓存
	if err := SaveCacheToDisk(cacheFile, parsedInfos); err != nil {
		logging.Warnf("Failed to save syntax cache: %v", err)
	}

	return parsedInfos, nil
}
