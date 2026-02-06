package parse_py

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *PythonLanguageParser) analyzeDependentInfos(root *treesitter.Node, src []byte) []symodels.DependentInfo {
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	var imports []string
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "import.def" || name == "import.name" {
				imports = append(imports, langutils.GetNodeText(&c.Node, src))
			}
		}
	}
	var deps []symodels.DependentInfo
	for _, imp := range langutils.CleanImports(imports) {
		if imp == "" {
			continue
		}
		deps = append(deps, symodels.DependentInfo{
			Type:       "import",
			Identifier: imp,
		})
	}
	return deps
}
