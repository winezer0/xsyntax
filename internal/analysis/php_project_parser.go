package analysis

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/winezer0/xsyntax/symodels"
)

// PHPParser PHP解析器结构体
type PHPParser struct {
	Parser      *tree_sitter.Parser
	Language    *tree_sitter.Language
	ProjectPath string
	ProjectRoot string
	ProjectName string
}

// NewPHPParser 创建新的PHP项目解析器
func NewPHPParser(config *symodels.ParserConfig) (*PHPParser, error) {
	lang := tree_sitter.NewLanguage(tree_sitter_php.LanguagePHP())
	parser := tree_sitter.NewParser()
	parser.SetLanguage(lang)

	return &PHPParser{
		Parser:      parser,
		Language:    lang,
		ProjectPath: config.ProjectPath,
		ProjectName: config.ProjectName,
	}, nil
}

// Analyze 分析项目
func (p *PHPParser) Analyze(config *symodels.ParserConfig) (map[string]*symodels.ParsedInfo, error) {
	parsedInfos := make(map[string]*symodels.ParsedInfo)
	languageParser := NewPHPLanguageParser()
	fileExts := languageParser.GetFileExtensions()

	err := filepath.Walk(config.ProjectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// 检查文件扩展名
		ext := filepath.Ext(path)
		isPHP := false
		for _, e := range fileExts {
			if strings.EqualFold(ext, e) {
				isPHP = true
				break
			}
		}

		if !isPHP {
			return nil
		}

		// 读取文件内容
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %v", path, err)
		}

		// 解析文件
		result, err := languageParser.ParseFile(path, content)
		if err != nil {
			return fmt.Errorf("failed to parse file %s: %v", path, err)
		}

		if result != nil && result.ParsedInfo != nil {
			parsedInfos[path] = result.ParsedInfo
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return parsedInfos, nil
}

// Close 关闭解析器
func (p *PHPParser) Close() {
	if p.Parser != nil {
		p.Parser.Close()
	}
}
