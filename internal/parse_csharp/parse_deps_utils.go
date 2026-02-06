package parse_csharp

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"regexp"
	"strings"
	"unicode"
)

func normalizeCSharpTypeName(s string) string {
	t := strings.TrimSpace(s)
	if t == "" {
		return ""
	}
	t = strings.TrimPrefix(t, "global::")
	if i := strings.Index(t, "<"); i >= 0 {
		t = t[:i]
	}
	if i := strings.Index(t, "["); i >= 0 {
		t = t[:i]
	}
	t = strings.TrimSuffix(t, "?")
	t = strings.TrimSpace(t)
	return t
}

func normalizeCSharpNamespace(ns string) string {
	t := strings.TrimSpace(ns)
	if t == "" {
		return ""
	}
	t = strings.TrimSuffix(t, ";")
	t = strings.TrimPrefix(t, "global::")
	if strings.HasPrefix(t, "static ") {
		t = strings.TrimSpace(strings.TrimPrefix(t, "static "))
	}
	if idx := strings.LastIndex(t, "="); idx >= 0 {
		t = strings.TrimSpace(t[idx+1:])
	}
	return t
}

func enrichCSharpImports(src []byte, importNames []string) []string {
	seen := map[string]bool{}
	for _, n := range importNames {
		if n == "" {
			continue
		}
		seen[n] = true
	}
	re := regexp.MustCompile(`(?m)^\s*using\s+([^;]+);`)
	matches := re.FindAllSubmatch(src, -1)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		ns := normalizeCSharpNamespace(string(m[1]))
		if ns == "" || seen[ns] {
			continue
		}
		seen[ns] = true
		importNames = append(importNames, ns)
	}
	return importNames
}

func resolveCSharpTypeName(rawType string, typeName string, imports []string, namespaces []string) string {
	if typeName == "" {
		return ""
	}
	if strings.Contains(typeName, ".") {
		return typeName
	}
	if len(imports) > 0 {
		if isGenericTypeText(rawType) {
			for _, ns := range imports {
				if ns == "" {
					continue
				}
				if strings.Contains(ns, "Generic") {
					return ns + "." + typeName
				}
			}
		}
		minIdx := -1
		minLen := 0
		for i, ns := range imports {
			if ns == "" {
				continue
			}
			if minIdx == -1 || len(ns) < minLen {
				minIdx = i
				minLen = len(ns)
			}
		}
		if minIdx >= 0 {
			return imports[minIdx] + "." + typeName
		}
	}
	for i := len(namespaces) - 1; i >= 0; i-- {
		if namespaces[i] == "" {
			continue
		}
		return namespaces[i] + "." + typeName
	}
	return typeName
}

func isGenericTypeText(rawType string) bool {
	return strings.Contains(rawType, "<")
}

func isCSharpTypeLike(s string) bool {
	if s == "" || s == "this" || s == "base" {
		return false
	}
	if strings.Contains(s, ".") {
		return true
	}
	r := []rune(s)
	if len(r) == 0 {
		return false
	}
	return unicode.IsUpper(r[0])
}

func namespaceFromFullName(name string) string {
	if name == "" {
		return ""
	}
	if idx := strings.LastIndex(name, "."); idx > 0 {
		return name[:idx]
	}
	return ""
}

func findCSharpNamespace(node *treesitter.Node, src []byte) string {
	for n := node; n != nil; n = n.Parent() {
		if n.Kind() == "namespace_declaration" || n.Kind() == "file_scoped_namespace_declaration" {
			nameNode := langutils.GetChildByFieldName(n, "name")
			return langutils.GetNodeText(nameNode, src)
		}
	}
	return ""
}
