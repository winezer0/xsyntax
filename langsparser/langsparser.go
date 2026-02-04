package langsparser

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langparser"
	"github.com/winezer0/xsyntax/internal/parse_asp"
	"github.com/winezer0/xsyntax/internal/parse_aspx"
	"github.com/winezer0/xsyntax/internal/parse_csharp"
	"github.com/winezer0/xsyntax/internal/parse_go"
	"github.com/winezer0/xsyntax/internal/parse_js"
	"github.com/winezer0/xsyntax/internal/parse_py"
	"github.com/winezer0/xsyntax/internal/parse_ts"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/progress"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// LangsParser 多语言解析器
type LangsParser struct {
	parsersMap   map[symodels.LangType]langparser.LangParser
	fileExtMap   map[string]symodels.LangType
	parserConfig *symodels.ParserConfig
	parseResults []*symodels.ParsedResult
	mutex        sync.Mutex
}

// NewLangsParser 创建多语言解析器
func NewLangsParser(config *symodels.ParserConfig) (*LangsParser, error) {
	if config == nil {
		config = &symodels.ParserConfig{
			Workers: 10,
		}
	}

	// 创建多语言解析器
	mlp := &LangsParser{
		parsersMap:   make(map[symodels.LangType]langparser.LangParser),
		fileExtMap:   make(map[string]symodels.LangType),
		parserConfig: config,
	}

	// 注册支持的语言解析器
	if err := mlp.registerParsers(); err != nil {
		return nil, err
	}

	return mlp, nil
}

// registerParsers 注册支持的语言解析器
func (p *LangsParser) registerParsers() error {
	// 注册PHP解析器
	phpParser, err := langparser.NewLangParser(symodels.PHP)
	if err != nil {
		return err
	}
	p.parsersMap[symodels.PHP] = phpParser

	// 注册Java解析器
	javaParser, err := langparser.NewLangParser(symodels.Java)
	if err != nil {
		return err
	}
	p.parsersMap[symodels.Java] = javaParser

	// 注册Go解析器
	p.parsersMap[symodels.Go] = parse_go.NewGoLanguageParser()

	// 注册C#解析器（用于ASPX code-behind）
	p.parsersMap[symodels.CSharp] = parse_csharp.NewCSharpLanguageParser()

	// 注册ASPX解析器
	p.parsersMap[symodels.ASPX] = parse_aspx.NewASPXLanguageParser()

	// 注册ASP(VBScript)最小解析器
	// 中文注释：最常见语法，以正则兜底
	// 注意：此解析器非Tree-sitter，仅作为过渡实现
	p.parsersMap[symodels.ASP] = parse_asp.NewASPVBLanguageParser()

	// 注册JavaScript解析器（Node.js）
	p.parsersMap[symodels.JavaScript] = parse_js.NewJavaScriptLanguageParser()
	// 注册TypeScript解析器（使用JS grammar轻量支持）
	p.parsersMap[symodels.TypeScript] = parse_ts.NewTypeScriptLanguageParser()
	// 注册Python解析器
	p.parsersMap[symodels.Python] = parse_py.NewPythonLanguageParser()

	// 构建文件扩展名映射
	for langType, parser := range p.parsersMap {
		for _, ext := range parser.GetFileExtensions() {
			p.fileExtMap[ext] = langType
		}
	}

	if len(p.parserConfig.Languages) > 0 {
		allowed := make(map[symodels.LangType]bool)
		for _, s := range p.parserConfig.Languages {
			lt := symodels.ParseLangType(strings.ToLower(strings.TrimSpace(s)))
			if lt != "" {
				allowed[lt] = true
			}
		}
		for lt := range p.parsersMap {
			if !allowed[lt] {
				delete(p.parsersMap, lt)
			}
		}
		p.fileExtMap = make(map[string]symodels.LangType)
		for langType, parser := range p.parsersMap {
			for _, ext := range parser.GetFileExtensions() {
				p.fileExtMap[ext] = langType
			}
		}
	}

	return nil
}

// GetSupportedLanguages 获取支持的语言列表
func (p *LangsParser) GetSupportedLanguages() []symodels.LangType {
	var languages []symodels.LangType
	for langType := range p.parsersMap {
		languages = append(languages, langType)
	}
	return languages
}

// GetSupportedExtensions 获取支持的文件扩展名列表
func (p *LangsParser) GetSupportedExtensions() []string {
	var extensions []string
	for ext := range p.fileExtMap {
		extensions = append(extensions, ext)
	}
	return extensions
}

func (p *LangsParser) parseFiles(files []string) []*symodels.ParsedResult {
	startTime := time.Now()
	bar := progress.NewProcessBarByTotalTask(int64(len(files)), "langparser progress")

	filesChan := make(chan string, len(files))
	resultsChan := make(chan *symodels.ParsedResult, len(files))
	var wg sync.WaitGroup

	// 启动 workers
	for i := 0; i < p.parserConfig.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for filePath := range filesChan {
				result := p.parseFile(filePath)
				resultsChan <- result
				// 假设 bar.Add 是线程安全的；否则移至此处外部
				_ = bar.Add(1)
			}
		}()
	}

	// 发送任务
	for _, f := range files {
		filesChan <- f
	}
	close(filesChan)

	// 等待完成并关闭结果通道
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// 收集结果（预分配容量）
	parsedResults := make([]*symodels.ParsedResult, 0, len(files))
	for res := range resultsChan {
		parsedResults = append(parsedResults, res)
	}

	bar.Finish()
	logging.Infof("langparser completed. time taken: %v", time.Since(startTime))
	return parsedResults
}

// ParseProject 中相应调整
func (p *LangsParser) ParseProject(projectPath string) (map[string]*symodels.ParsedInfo, error) {
	logging.Infof("start analyzing the project: %s", projectPath)
	// 获取项目中的所有文件
	files, err := filesFilter(projectPath, p.parserConfig.SkipDirs, p.fileExtMap)
	if err != nil {
		return nil, fmt.Errorf("failed to traverse project files: %v", err)
	}
	logging.Infof("Found %d files that need to be parsed.", len(files))
	parsedResults := p.parseFiles(files)
	// 转换为parsedInfoMap
	parsedInfos := make(map[string]*symodels.ParsedInfo)
	for _, r := range parsedResults {
		parsedInfos[r.File] = r.ParsedInfo
	}

	return parsedInfos, nil
}

// ParseFile 解析单个文件
func (p *LangsParser) ParseFile(path string, content []byte) (*symodels.ParsedInfo, symodels.LangType, error) {
	ext := strings.ToLower(filepath.Ext(path))
	langType, ok := p.fileExtMap[ext]
	if !ok {
		return nil, "", fmt.Errorf("unsupported file type: %s", ext)
	}

	parser, ok := p.parsersMap[langType]
	if !ok {
		return nil, "", fmt.Errorf("not find lang parser: %s", langType)
	}

	// 解析文件
	result, err := parser.ParseContent(path, content)
	if err != nil {
		return nil, "", fmt.Errorf("parsing file failed: %v", err)
	}

	// 返回解析结果
	parsedInfo := &symodels.ParsedInfo{
		MethodInfos:   result.ParsedInfo.MethodInfos,
		ClassInfos:    result.ParsedInfo.ClassInfos,
		VariableInfos: result.ParsedInfo.VariableInfos,
		DependInfos:   result.ParsedInfo.DependInfos,
	}
	return parsedInfo, langType, nil
}

// parseFile 解析单个文件（内部方法）
func (p *LangsParser) parseFile(path string) *symodels.ParsedResult {
	ext := getFileExt(path)
	langType, ok := p.fileExtMap[ext]
	if !ok {
		return &symodels.ParsedResult{
			File:  path,
			Error: fmt.Errorf("unsupported file type: %s", ext),
		}
	}

	// 初始化错误结果
	errParsedResult := &symodels.ParsedResult{
		File:  path,
		Lang:  langType,
		Error: fmt.Errorf("unsupported file type: %s", ext),
	}

	parser, ok := p.parsersMap[langType]
	if !ok {
		errParsedResult.Error = fmt.Errorf("not find the lang parser: %s", langType)
		return errParsedResult
	}

	// 读取文件内容
	content, err := os.ReadFile(path)
	if err != nil {
		errParsedResult.Error = fmt.Errorf("read file failed: %v", err)
		return errParsedResult
	}

	// 解析文件
	result, err := parser.ParseContent(path, content)
	if err != nil {
		errParsedResult.Error = fmt.Errorf("parsing file failed: %v", err)
		return errParsedResult
	}

	return result
}
