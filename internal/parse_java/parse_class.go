package parse_java

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func (p *JavaLanguageParser) extractClass(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, kind string, deps []symodels.DependentInfo, path string) symodels.ClassInfo {
	classInfo := symodels.ClassInfo{}

	if n, ok := captures[kind+".name"]; ok {
		classInfo.Name = langutils.GetNodeText(n, src)
	}

	classInfo.Start = int(node.StartPosition().Row) + 1
	classInfo.End = int(node.EndPosition().Row) + 1

	if kind == string(symodels.CallKindInterface) {
		classInfo.IsInterface = true
	} else if kind == string(symodels.CallKindEnum) {
		classInfo.IsEnum = true
	}

	if n, ok := captures[kind+".extends"]; ok {
		classInfo.Extends = langutils.GetNodeText(n, src)
	}

	modifiers := parseJavaModifiers(node, src)
	for _, m := range modifiers {
		if m == string(symodels.ModifierAbstract) {
			classInfo.IsAbstract = true
		}
	}

	for _, dep := range deps {
		if dep.Type == "package" && dep.Identifier != "" {
			classInfo.Pkg = dep.Identifier
			if classInfo.Name != "" {
				classInfo.FullName = dep.Identifier + "." + classInfo.Name
			} else {
				classInfo.FullName = dep.Identifier
			}
			break
		}
	}
	if classInfo.FullName == "" {
		classInfo.FullName = classInfo.Name
	}

	classInfo.UniqID = langutils.GenClassID(path, classInfo.Name, classInfo.Start)
	return classInfo
}

func buildJavaClassFullMap(classes []symodels.ClassInfo, pkg string) map[string]string {
	m := make(map[string]string)
	for _, cls := range classes {
		if cls.Name == "" {
			continue
		}
		full := cls.Name
		if pkg != "" {
			full = pkg + "." + cls.Name
		}
		m[cls.Name] = full
	}
	return m
}
