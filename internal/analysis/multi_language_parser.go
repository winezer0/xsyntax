package analysis

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/winezer0/xsyntax/internal/utils"
	"github.com/winezer0/xsyntax/models"

	"github.com/winezer0/xsyntax/internal/logging"
)

// MultiLanguageParser 多语言解析器
type MultiLanguageParser struct {
	parsers      map[models.LanguageType]LanguageParser
	fileExtMap   map[string]models.LanguageType
	config       *models.ParserConfig
	parseResults []*models.FileParseResult
	mu           sync.Mutex
}

// NewMultiLanguageParser 创建多语言解析器
func NewMultiLanguageParser(config *models.ParserConfig) (*MultiLanguageParser, error) {
	if config == nil {
		config = &models.ParserConfig{
			Workers: 10,
		}
	}

	// 创建多语言解析器
	mlp := &MultiLanguageParser{
		parsers:    make(map[models.LanguageType]LanguageParser),
		fileExtMap: make(map[string]models.LanguageType),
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
	phpParser, err := NewLanguageParser(models.PHP)
	if err != nil {
		return err
	}
	p.parsers[models.PHP] = phpParser

	// 注册Java解析器
	javaParser, err := NewLanguageParser(models.Java)
	if err != nil {
		return err
	}
	p.parsers[models.Java] = javaParser

	// 注册Go解析器
	p.parsers[models.Go] = NewGoLanguageParser()

	// 注册C#解析器（用于ASPX code-behind）
	p.parsers[models.CSharp] = NewCSharpLanguageParser()

	// 注册ASPX解析器
	p.parsers[models.ASPX] = NewASPXLanguageParser()

	// 注册ASP(VBScript)最小解析器
	// 中文注释：最常见语法，以正则兜底
	// 注意：此解析器非Tree-sitter，仅作为过渡实现
	p.parsers[models.ASP] = NewASPVBLanguageParser()

	// 注册JavaScript解析器（Node.js）
	p.parsers[models.JavaScript] = NewJavaScriptLanguageParser()
	// 注册TypeScript解析器（使用JS grammar轻量支持）
	p.parsers[models.TypeScript] = NewTypeScriptLanguageParser()
	// 注册Python解析器
	p.parsers[models.Python] = NewPythonLanguageParser()

	// 构建文件扩展名映射
	for langType, parser := range p.parsers {
		for _, ext := range parser.GetFileExtensions() {
			p.fileExtMap[ext] = langType
		}
	}

	if len(p.config.Languages) > 0 {
		allowed := make(map[models.LanguageType]bool)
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
		p.fileExtMap = make(map[string]models.LanguageType)
		for langType, parser := range p.parsers {
			for _, ext := range parser.GetFileExtensions() {
				p.fileExtMap[ext] = langType
			}
		}
	}

	return nil
}

// GetSupportedLanguages 获取支持的语言列表
func (p *MultiLanguageParser) GetSupportedLanguages() []models.LanguageType {
	var languages []models.LanguageType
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
func (p *MultiLanguageParser) ParseProject(projectPath string) ([]*models.FileParseResult, error) {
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
	resultsChan := make(chan *models.FileParseResult, len(files))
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
	var results []*models.FileParseResult
	for result := range resultsChan {
		results = append(results, result)
	}

	logging.Infof("项目解析完成，耗时: %v", time.Since(startTime))
	return results, nil
}

// ParseFile 解析单个文件
func (p *MultiLanguageParser) ParseFile(filePath string, sourceCode []byte) (*models.ParsedInfo, models.LanguageType, error) {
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
	parsedInfo := &models.ParsedInfo{
		MethodInfos:   result.ParsedInfo.MethodInfos,
		ClassInfos:    result.ParsedInfo.ClassInfos,
		VariableInfos: result.ParsedInfo.VariableInfos,
		DependInfos:   result.ParsedInfo.DependInfos,
	}
	return parsedInfo, langType, nil
}

// parseFile 解析单个文件（内部方法）
func (p *MultiLanguageParser) parseFile(projectPath, relPath string) *models.FileParseResult {
	fullPath := filepath.Join(projectPath, relPath)
	ext := strings.ToLower(filepath.Ext(fullPath))
	langType, ok := p.fileExtMap[ext]
	if !ok {
		return &models.FileParseResult{
			RelativePath: relPath,
			Error:        fmt.Errorf("不支持的文件类型: %s", ext),
		}
	}

	parser, ok := p.parsers[langType]
	if !ok {
		return &models.FileParseResult{
			RelativePath: relPath,
			Error:        fmt.Errorf("找不到对应的解析器: %s", langType),
		}
	}

	// 读取文件内容
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return &models.FileParseResult{
			RelativePath: relPath,
			Error:        fmt.Errorf("读取文件失败: %v", err),
		}
	}

	// 解析文件
	result, err := parser.ParseFile(fullPath, content)
	if err != nil {
		return &models.FileParseResult{
			RelativePath: relPath,
			Error:        fmt.Errorf("解析文件失败: %v", err),
		}
	}

	// 设置相对路径
	result.RelativePath = relPath
	return result
}

func parseLangType(s string) models.LanguageType {
	switch s {
	case string(models.PHP):
		return models.PHP
	case string(models.Java):
		return models.Java
	case string(models.Go):
		return models.Go
	case string(models.CSharp):
		return models.CSharp
	case string(models.ASPX):
		return models.ASPX
	case string(models.ASP):
		return models.ASP
	case string(models.JavaScript):
		return models.JavaScript
	case string(models.TypeScript):
		return models.TypeScript
	case string(models.Python):
		return models.Python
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
