package syntax

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langsparser"

	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

func Parse(ProjectName, ProjectPath string, Workers int, ExPathDirs []string) (map[string]*symodels.ParsedInfo, error) {
	// 创建解析器配置，默认开启缓存
	parserConfig := &symodels.ParserConfig{
		ProjectName: ProjectName,
		ProjectPath: ProjectPath,
		Workers:     Workers,
		ExPathDirs:  ExPathDirs,
	}

	// 创建多语言解析器
	logging.Infof("create grammar parser...")
	parserInstance, err := langsparser.NewLangsParser(parserConfig)
	if err != nil {
		return nil, fmt.Errorf("create grammar parser error: %v", err)
	}

	// 解析项目
	logging.Infof("start parsing the project code...")
	parsedInfos, err := parserInstance.ParseProject(ProjectPath)
	if err != nil {
		return nil, fmt.Errorf("parsing the project code error: %v", err)
	}
	return parsedInfos, nil
}
