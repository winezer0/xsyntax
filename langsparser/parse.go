package langsparser

import (
	"fmt"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

func Parse(projectName, projectPath string, workers int, skipDirs, languages []string) (map[string]*symodels.ParsedInfo, error) {
	// 创建解析器配置，默认开启缓存
	parserConfig := &symodels.ParserConfig{
		ProjectName: projectName,
		ProjectPath: projectPath,
		Workers:     workers,
		SkipDirs:    skipDirs,
		Languages:   languages,
		CacheFile:   fmt.Sprintf("%s.parse.cache", projectName),
	}

	// 创建多语言解析器
	logging.Infof("create grammar parser...")
	parserInstance, err := NewLangsParser(parserConfig)
	if err != nil {
		return nil, fmt.Errorf("create grammar parser error: %v", err)
	}

	// 解析项目
	logging.Infof("start parsing the project code...")
	parsedInfosMap, err := parserInstance.ParseProject(projectPath)
	if err != nil {
		return nil, fmt.Errorf("parsing the project code error: %v", err)
	}

	return parsedInfosMap, nil
}
