package syntax

import (
	"fmt"

	"github.com/winezer0/xsyntax/internal/analyser"
	"github.com/winezer0/xsyntax/internal/logging"
)

func Parse(ProjectName, ProjectPath string, Workers int, ExPathDirs []string) (map[string]*analyser.ParsedInfo, error) {
	// 创建解析器配置，默认开启缓存
	parserConfig := &analyser.ParserConfig{
		ProjectName: ProjectName,
		ProjectPath: ProjectPath,
		Workers:     Workers,
		ExPathDirs:  ExPathDirs,
	}

	// 创建多语言解析器
	logging.Infof("create grammar parser...")
	parserInstance, err := analyser.NewMultiLanguageParser(parserConfig)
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
	parsedInfos := make(map[string]*analyser.ParsedInfo)
	for _, result := range parseResults {
		if result.Error == nil {
			parsedInfos[result.RelativePath] = result.ParsedInfo
			// 调试：打印解析结果的文件路径
			logging.Debugf("parse result: RelativePath=%s", result.RelativePath)
		}
	}
	return parsedInfos, nil
}
