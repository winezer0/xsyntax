package parse_go

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *GoLanguageParser) extractClass(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, path string) symodels.ClassInfo {
	classInfo := symodels.ClassInfo{}

	// node is type_declaration? Or type_spec?
	// Query: ((type_declaration (type_spec name: (type_identifier) @struct.name type: (struct_type) @struct.type)) @struct.def)
	// node is type_declaration (@struct.def)
	// We want the name.

	if n, ok := captures["struct.name"]; ok {
		classInfo.Name = langutils.GetNodeText(n, src)
	}

	classInfo.Start = int(node.StartPosition().Row) + 1
	classInfo.End = int(node.EndPosition().Row) + 1
	classInfo.FullName = classInfo.Name
	classInfo.UniqID = langutils.GenClassID(path, classInfo.Name, classInfo.Start)

	return classInfo
}
