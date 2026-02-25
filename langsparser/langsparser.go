package langsparser

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/winezer0/xsyntax/internal/langparser"
	"github.com/winezer0/xsyntax/internal/parse_asp"
	"github.com/winezer0/xsyntax/internal/parse_aspx"
	"github.com/winezer0/xsyntax/internal/parse_csharp"
	"github.com/winezer0/xsyntax/internal/parse_go"
	"github.com/winezer0/xsyntax/internal/parse_java"
	"github.com/winezer0/xsyntax/internal/parse_js"
	"github.com/winezer0/xsyntax/internal/parse_php"
	"github.com/winezer0/xsyntax/internal/parse_py"
	"github.com/winezer0/xsyntax/internal/parse_ts"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/cacher"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/progress"
	"github.com/winezer0/xutils/utils"
)

// LangsParser 多语言解析器
type LangsParser struct {
	parsersMap   map[symodels.LangType]langparser.LangParser
	fileExtMap   map[string]symodels.LangType
	parserConfig *symodels.ParserConfig
	mutex        sync.Mutex
	cacheManager *cacher.CacheManager
}

// NewLangsParser 创建多语言解析器
func NewLangsParser(config *symodels.ParserConfig) (*LangsParser, error) {
	if config == nil || config.ProjectPath == "" {
		return nil, fmt.Errorf("parser config is nil")
	}

	// 创建多语言解析器
	mlp := &LangsParser{
		parsersMap:   make(map[symodels.LangType]langparser.LangParser),
		fileExtMap:   make(map[string]symodels.LangType),
		parserConfig: config,
		cacheManager: cacher.NewCacheManager(config.CacheFile),
	}

	// 注册支持的语言解析器
	if err := mlp.registerParsers(); err != nil {
		return nil, err
	}

	return mlp, nil
}

// registerParsers 注册支持的语言解析器
func (p *LangsParser) registerParsers() error {
	var errs error

	// 注册PHP解析器
	if parser, err := parse_php.NewPHPLanguageParser(); err == nil {
		p.parsersMap[symodels.PHP] = parser
	} else {
		errs = errors.Join(errs, err)
	}

	// 注册Java解析器
	if parser, err := parse_java.NewJavaLanguageParser(); err == nil {
		p.parsersMap[symodels.Java] = parser
	} else {
		errs = errors.Join(errs, err)
	}

	// 注册Go解析器
	if parser, err := parse_go.NewGoLanguageParser(); err == nil {
		p.parsersMap[symodels.Go] = parser
	} else {
		errs = errors.Join(errs, err)
	}

	// 注册C#解析器（用于ASPX code-behind）
	if parser, err := parse_csharp.NewCSharpLanguageParser(); err == nil {
		p.parsersMap[symodels.CSharp] = parser
	} else {
		errs = errors.Join(errs, err)
	}

	// 注册ASPX解析器
	if parser, err := parse_aspx.NewASPXLanguageParser(); err == nil {
		p.parsersMap[symodels.ASPX] = parser
	} else {
		errs = errors.Join(errs, err)
	}

	// 注册ASP(VBScript)最小解析器
	// 中文注释：最常见语法，以正则兜底
	// 注意：此解析器非Tree-sitter，仅作为过渡实现
	if parser, err := parse_asp.NewASPVBLanguageParser(); err == nil {
		p.parsersMap[symodels.ASP] = parser
	} else {
		errs = errors.Join(errs, err)
	}

	// 注册JavaScript解析器（Node.js）
	if parser, err := parse_js.NewJavaScriptLanguageParser(); err == nil {
		p.parsersMap[symodels.JavaScript] = parser
	} else {
		errs = errors.Join(errs, err)
	}

	// 注册TypeScript解析器（使用JS grammar轻量支持）
	if parser, err := parse_ts.NewTypeScriptLanguageParser(); err == nil {
		p.parsersMap[symodels.TypeScript] = parser
	} else {
		errs = errors.Join(errs, err)
	}

	// 注册Python解析器
	if parser, err := parse_py.NewPythonLanguageParser(); err == nil {
		p.parsersMap[symodels.Python] = parser
	} else {
		errs = errors.Join(errs, err)
	}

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

	return errs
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

// parseFiles 并行解析文件列表。
// 它使用工作池模式，其中指定数量的工作者 (p.parserConfig.Workers)
// 从通道中消费文件路径，解析它们，并将结果发送到结果通道。
// 它还管理进度条并确保所有资源都被正确关闭。
func (p *LangsParser) parseFiles(files []string) []*symodels.ParsedInfo {
	startTime := time.Now()
	bar := progress.NewProcessBar(int64(len(files)), "langparser progress")

	filesChan := make(chan string, len(files))
	resultsChan := make(chan *symodels.ParsedInfo, len(files))
	var wg sync.WaitGroup

	// 启动 workers
	for i := 0; i < p.parserConfig.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for filePath := range filesChan {
				parsedInfo, err := p.parseFile(filePath)
				if err != nil {
					logging.Warnf("failed to parse file %s: %v", filePath, err)
				}
				if parsedInfo != nil && err == nil {
					resultsChan <- parsedInfo
				}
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
	parsedResults := make([]*symodels.ParsedInfo, 0, len(files))
	for res := range resultsChan {
		parsedResults = append(parsedResults, res)
	}

	bar.Finish()
	if err := p.cacheManager.Close(); err != nil {
		logging.Warnf("cache close error: %v", err)
	}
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
	parsedInfos := p.parseFiles(files)
	// 转换为parsedInfoMap
	parsedInfosMap := make(map[string]*symodels.ParsedInfo)
	for _, parsedInfo := range parsedInfos {
		parsedInfosMap[parsedInfo.File] = parsedInfo
	}

	return parsedInfosMap, nil
}

// parseFile 根据文件扩展名解析单个文件。
// 它首先检查缓存，看文件是否已经被解析且未更改。
// 如果不在缓存中，它根据文件扩展名确定语言解析器，
// 读取文件内容，并委托给特定的语言解析器。
// 最后，它将新的解析结果更新到缓存中。
func (p *LangsParser) parseFile(path string) (*symodels.ParsedInfo, error) {
	path = utils.NormalizeFilepath(path)

	// 先从缓存获取文件结果
	taskUniq := symodels.GetPathHash(path)
	var cachedResult symodels.ParsedInfo
	if exists, err := p.cacheManager.GetAs(taskUniq, &cachedResult); err == nil && exists {
		if cachedResult.File == "" {
			cachedResult.File = path
		} else {
			cachedResult.File = utils.NormalizeFilepath(cachedResult.File)
		}
		fillParsedInfoFileFields(&cachedResult, path)
		fillParsedInfoPkgFields(&cachedResult, p.parserConfig.ProjectPath)
		ensureDependInfos(&cachedResult)
		return &cachedResult, nil
	}

	ext := getFileExt(path)
	langType, ok := p.fileExtMap[ext]
	if !ok {
		return nil, fmt.Errorf("file extension %s not supported", ext)
	}

	parser, ok := p.parsersMap[langType]
	if !ok {
		return nil, fmt.Errorf("not find the lang parser: %s", langType)
	}

	// 读取文件内容
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file failed: %v", err)
	}

	// 解析文件
	parsedInfo, err := parser.ParseContent(path, content)
	if err != nil {
		return nil, fmt.Errorf("parsing file failed: %v", err)
	}

	if parsedInfo.File != path {
		logging.Warnf("file %s path %s != %s", path, parsedInfo.File, path)
	}

	if parsedInfo.Lang != langType {
		logging.Warnf("file %s type %s != %s", path, parsedInfo.Lang, langType)
	}

	fillParsedInfoFileFields(parsedInfo, path)
	fillParsedInfoPkgFields(parsedInfo, p.parserConfig.ProjectPath)
	ensureDependInfos(parsedInfo)

	// 更新结果到缓存中去 允许缓存空结果
	if parsedInfo != nil {
		if err := p.cacheManager.Set(taskUniq, parsedInfo); err != nil {
			logging.Warnf("cache set error: %v", err)
		}
	}

	return parsedInfo, nil
}

func fillParsedInfoFileFields(parsedInfo *symodels.ParsedInfo, normalizedPath string) {
	if parsedInfo == nil || normalizedPath == "" {
		return
	}
	if parsedInfo.File == "" {
		parsedInfo.File = normalizedPath
	}
	for i := range parsedInfo.MethodInfos {
		if parsedInfo.MethodInfos[i].File == "" {
			parsedInfo.MethodInfos[i].File = normalizedPath
		}
	}
	for i := range parsedInfo.ClassInfos {
		if parsedInfo.ClassInfos[i].File == "" {
			parsedInfo.ClassInfos[i].File = normalizedPath
		}
		for j := range parsedInfo.ClassInfos[i].Methods {
			if parsedInfo.ClassInfos[i].Methods[j].File == "" {
				parsedInfo.ClassInfos[i].Methods[j].File = normalizedPath
			}
		}
	}
}

func fillParsedInfoPkgFields(parsedInfo *symodels.ParsedInfo, projectPath string) {
	if parsedInfo == nil || projectPath == "" || parsedInfo.File == "" {
		return
	}
	normalizedProject := utils.NormalizeFilepath(projectPath)
	if normalizedProject == "" {
		return
	}
	normalizedFile := utils.NormalizeFilepath(parsedInfo.File)
	if normalizedFile == "" {
		return
	}
	rel, err := filepath.Rel(normalizedProject, normalizedFile)
	if err != nil {
		return
	}
	rel = filepath.ToSlash(rel)
	if rel == "" || strings.HasPrefix(rel, "..") {
		return
	}
	switch parsedInfo.Lang {
	case symodels.Python:
		modulePath := strings.TrimSuffix(rel, filepath.Ext(rel))
		modulePath = strings.TrimPrefix(modulePath, "./")
		if strings.HasSuffix(modulePath, "/__init__") {
			modulePath = strings.TrimSuffix(modulePath, "/__init__")
		}
		modulePath = strings.Trim(modulePath, "/")
		if modulePath == "" {
			return
		}
		modulePath = strings.ReplaceAll(modulePath, "/", ".")
		for i := range parsedInfo.ClassInfos {
			parsedInfo.ClassInfos[i].Pkg = modulePath
		}
	case symodels.Go:
		pkgName := ""
		for _, dep := range parsedInfo.DependInfos {
			if dep.Type == "package" && dep.Identifier != "" {
				pkgName = dep.Identifier
				break
			}
		}
		if pkgName == "" {
			return
		}
		for i := range parsedInfo.ClassInfos {
			if parsedInfo.ClassInfos[i].Pkg == "" {
				parsedInfo.ClassInfos[i].Pkg = pkgName
			}
		}
	}
}

func ensureDependInfos(parsedInfo *symodels.ParsedInfo) {
	if parsedInfo == nil {
		return
	}
	if parsedInfo.DependInfos == nil {
		parsedInfo.DependInfos = []symodels.DependentInfo{}
	}
}
