package parse_java

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"strings"
)

func (p *JavaLanguageParser) analyzeDependentInfos(root *treesitter.Node, src []byte) []symodels.DependentInfo {
	var packages []string
	var imports []string

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, root, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "package.name" {
				packages = append(packages, langutils.GetNodeText(&c.Node, src))
			} else if name == "import.name" {
				imports = append(imports, langutils.GetNodeText(&c.Node, src))
			}
		}
	}

	var deps []symodels.DependentInfo
	for _, pkg := range packages {
		if pkg == "" {
			continue
		}
		deps = append(deps, symodels.DependentInfo{
			Type:       "package",
			Identifier: pkg,
		})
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
func getJavaPackageName(deps []symodels.DependentInfo) string {
	for _, dep := range deps {
		if dep.Type == "package" && dep.Identifier != "" {
			return dep.Identifier
		}
	}
	return ""
}

func buildJavaImportMap(deps []symodels.DependentInfo) (map[string]string, []string) {
	importMap := make(map[string]string)
	var wildcardPkgs []string
	for _, dep := range deps {
		if dep.Type != "import" || dep.Identifier == "" {
			continue
		}
		imp := dep.Identifier
		if strings.HasSuffix(imp, ".*") {
			pkg := strings.TrimSuffix(imp, ".*")
			if pkg != "" {
				wildcardPkgs = append(wildcardPkgs, pkg)
			}
			continue
		}
		parts := strings.Split(imp, ".")
		if len(parts) == 0 {
			continue
		}
		short := parts[len(parts)-1]
		if short != "" {
			importMap[short] = imp
		}
	}
	return importMap, wildcardPkgs
}
