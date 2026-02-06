package parse_js

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *JavaScriptLanguageParser) analyzeDependentInfos(root *treesitter.Node, src []byte) []symodels.DependentInfo {
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	var deps []symodels.DependentInfo
	seen := make(map[string]bool)
	for match := m.Next(); match != nil; match = m.Next() {
		var rawImport string
		var importPath string
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "import.def" {
				rawImport = langutils.GetNodeText(&c.Node, src)
			} else if name == "import.path" {
				importPath = langutils.GetNodeText(&c.Node, src)
			}
		}
		cleaned := langutils.CleanImports([]string{importPath})
		if len(cleaned) == 0 || cleaned[0] == "" {
			continue
		}
		if seen[cleaned[0]] {
			continue
		}
		seen[cleaned[0]] = true
		deps = append(deps, symodels.DependentInfo{
			Type:       "import",
			Identifier: cleaned[0],
			RawImport:  rawImport,
		})
	}
	return deps
}
