package langparser

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/symodels"
)

// LangParser 语言解析器接口
type LangParser interface {
	// GetLanguage 获取语言对象
	GetLanguage() *treesitter.Language

	// GetFileExtensions 获取文件扩展名列表
	GetFileExtensions() []string

	// ParseContent 解析文件
	ParseContent(path string, content []byte) (*symodels.ParsedInfo, error)
}
