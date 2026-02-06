package parse_go

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

// analyzeDependentInfos 依赖信息（imports）
func (p *GoLanguageParser) analyzeDependentInfos(root *treesitter.Node, src []byte) []symodels.DependentInfo {
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	var deps []symodels.DependentInfo
	pkgName := getGoPackageName(root, src)
	if pkgName != "" {
		deps = append(deps, symodels.DependentInfo{
			Type:       "package",
			Identifier: pkgName,
		})
	}

	var imports []string
	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			names := p.query.CaptureNames()
			if names[capture.Index] == "import.path" {
				imports = append(imports, langutils.GetNodeText(&capture.Node, src))
			}
		}
	}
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

func getGoPackageName(root *treesitter.Node, src []byte) string {
	if root == nil {
		return ""
	}
	for i := 0; i < int(root.ChildCount()); i++ {
		n := root.Child(uint(i))
		if n.Kind() == "package_clause" {
			nameNode := langutils.GetChildByFieldName(n, "name")
			if nameNode != nil {
				return langutils.GetNodeText(nameNode, src)
			}
			for j := 0; j < int(n.ChildCount()); j++ {
				child := n.Child(uint(j))
				if child.Kind() == "package_identifier" || child.Kind() == "identifier" {
					return langutils.GetNodeText(child, src)
				}
			}
			return ""
		}
	}
	return ""
}
