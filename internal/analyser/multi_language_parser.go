package analyser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/winezer0/xsyntax/internal/utils"

	"github.com/winezer0/xsyntax/internal/logging"
)

// MultiLanguageParser 多语言解析器
type MultiLanguageParser struct {
	parsers      map[LanguageType]LanguageParser
	fileExtMap   map[string]LanguageType
	config       *ParserConfig
	parseResults []*FileParseResult
	mu           sync.Mutex
}

// NewMultiLanguageParser 创建多语言解析器
func NewMultiLanguageParser(config *ParserConfig) (*MultiLanguageParser, error) {
	if config == nil {
		config = &ParserConfig{
			Workers: 10,
		}
	}

	// 创建多语言解析器
	mlp := &MultiLanguageParser{
		parsers:    make(map[LanguageType]LanguageParser),
		fileExtMap: make(map[string]LanguageType),
		config:     config,
	}

	// 注册支持的语言解析器
	if err := mlp.registerParsers(); err != nil {
		return nil, err
	}

	return mlp, nil
}

// registerParsers 注册支持的语言解析器
func (p *MultiLanguageParser) registerParsers() error {
	// 注册PHP解析器
	phpParser, err := NewLanguageParser(PHP)
	if err != nil {
		return err
	}
	p.parsers[PHP] = phpParser

	// 注册Java解析器
	javaParser, err := NewLanguageParser(Java)
	if err != nil {
		return err
	}
	p.parsers[Java] = javaParser

	// 注册Go解析器
	p.parsers[Go] = NewGoLanguageParser()

	// 注册C#解析器（用于ASPX code-behind）
	p.parsers[CSharp] = NewCSharpLanguageParser()

	// 注册ASPX解析器
	p.parsers[ASPX] = NewASPXLanguageParser()

	// 注册ASP(VBScript)最小解析器
	// 中文注释：最常见语法，以正则兜底
	// 注意：此解析器非Tree-sitter，仅作为过渡实现
	p.parsers[ASP] = NewASPVBLanguageParser()

	// 注册JavaScript解析器（Node.js）
	p.parsers[JavaScript] = NewJavaScriptLanguageParser()
	// 注册TypeScript解析器（使用JS grammar轻量支持）
	p.parsers[TypeScript] = NewTypeScriptLanguageParser()
	// 注册Python解析器
	p.parsers[Python] = NewPythonLanguageParser()

	// 构建文件扩展名映射
	for langType, parser := range p.parsers {
		for _, ext := range parser.GetFileExtensions() {
			p.fileExtMap[ext] = langType
		}
	}

	if len(p.config.Languages) > 0 {
		allowed := make(map[LanguageType]bool)
		for _, s := range p.config.Languages {
			lt := parseLangType(strings.ToLower(strings.TrimSpace(s)))
			if lt != "" {
				allowed[lt] = true
			}
		}
		for lt := range p.parsers {
			if !allowed[lt] {
				delete(p.parsers, lt)
			}
		}
		p.fileExtMap = make(map[string]LanguageType)
		for langType, parser := range p.parsers {
			for _, ext := range parser.GetFileExtensions() {
				p.fileExtMap[ext] = langType
			}
		}
	}

	return nil
}

// GetSupportedLanguages 获取支持的语言列表
func (p *MultiLanguageParser) GetSupportedLanguages() []LanguageType {
	var languages []LanguageType
	for langType := range p.parsers {
		languages = append(languages, langType)
	}
	return languages
}

// GetSupportedExtensions 获取支持的文件扩展名列表
func (p *MultiLanguageParser) GetSupportedExtensions() []string {
	var extensions []string
	for ext := range p.fileExtMap {
		extensions = append(extensions, ext)
	}
	return extensions
}

// ParseProject 解析项目
func (p *MultiLanguageParser) ParseProject(projectPath string) ([]*FileParseResult, error) {
	startTime := time.Now()
	logging.Infof("开始解析项目: %s", projectPath)

	// 获取项目中的所有文件
	var files []string
	err := filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			if shouldSkipDir(path, p.config.ExPathDirs) {
				return filepath.SkipDir
			}
			return nil
		}

		// 检查文件扩展名
		ext := strings.ToLower(filepath.Ext(path))
		if _, ok := p.fileExtMap[ext]; ok {
			// 计算相对路径
			relPath, err := filepath.Rel(projectPath, path)
			if err != nil {
				logging.Warnf("计算相对路径失败: %v", err)
				return nil
			}

			files = append(files, relPath)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("遍历项目文件失败: %v", err)
	}

	logging.Infof("找到 %d 个文件需要解析", len(files))

	// 创建工作池
	filesChan := make(chan string, len(files))
	resultsChan := make(chan *FileParseResult, len(files))
	var wg sync.WaitGroup

	// 启动工作线程
	for i := 0; i < p.config.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for filePath := range filesChan {
				result := p.parseFile(projectPath, filePath)
				resultsChan <- result
			}
		}()
	}

	// 发送文件到工作池
	for _, filePath := range files {
		filesChan <- filePath
	}
	close(filesChan)

	// 等待所有工作线程完成
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// 收集结果
	var results []*FileParseResult
	for result := range resultsChan {
		results = append(results, result)
	}

	logging.Infof("项目解析完成，耗时: %v", time.Since(startTime))
	return results, nil
}

// ParseFile 解析单个文件
func (p *MultiLanguageParser) ParseFile(filePath string, sourceCode []byte) (*ParsedInfo, LanguageType, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	langType, ok := p.fileExtMap[ext]
	if !ok {
		return nil, "", fmt.Errorf("不支持的文件类型: %s", ext)
	}

	parser, ok := p.parsers[langType]
	if !ok {
		return nil, "", fmt.Errorf("找不到对应的解析器: %s", langType)
	}

	// 解析文件
	result, err := parser.ParseFile(filePath, sourceCode)
	if err != nil {
		return nil, "", fmt.Errorf("解析文件失败: %v", err)
	}

	// 返回解析结果
	parsedInfo := &ParsedInfo{
		MethodInfos:   result.ParsedInfo.MethodInfos,
		ClassInfos:    result.ParsedInfo.ClassInfos,
		VariableInfos: result.ParsedInfo.VariableInfos,
		DependInfos:   result.ParsedInfo.DependInfos,
	}
	return parsedInfo, langType, nil
}

// parseFile 解析单个文件（内部方法）
func (p *MultiLanguageParser) parseFile(projectPath, relPath string) *FileParseResult {
	fullPath := filepath.Join(projectPath, relPath)
	ext := strings.ToLower(filepath.Ext(fullPath))
	langType, ok := p.fileExtMap[ext]
	if !ok {
		return &FileParseResult{
			RelativePath: relPath,
			Error:        fmt.Errorf("不支持的文件类型: %s", ext),
		}
	}

	parser, ok := p.parsers[langType]
	if !ok {
		return &FileParseResult{
			RelativePath: relPath,
			Error:        fmt.Errorf("找不到对应的解析器: %s", langType),
		}
	}

	// 读取文件内容
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return &FileParseResult{
			RelativePath: relPath,
			Error:        fmt.Errorf("读取文件失败: %v", err),
		}
	}

	// 解析文件
	result, err := parser.ParseFile(fullPath, content)
	if err != nil {
		return &FileParseResult{
			RelativePath: relPath,
			Error:        fmt.Errorf("解析文件失败: %v", err),
		}
	}

	// 设置相对路径
	result.RelativePath = relPath
	return result
}

func parseLangType(s string) LanguageType {
	switch s {
	case string(PHP):
		return PHP
	case string(Java):
		return Java
	case string(Go):
		return Go
	case string(CSharp):
		return CSharp
	case string(ASPX):
		return ASPX
	case string(ASP):
		return ASP
	case string(JavaScript):
		return JavaScript
	case string(TypeScript):
		return TypeScript
	case string(Python):
		return Python
	default:
		return ""
	}
}

func shouldSkipDir(path string, exPathDirs []string) bool {
	if len(exPathDirs) == 0 {
		return false
	}
	return utils.StringHasOneKey(path, exPathDirs, true)
}
