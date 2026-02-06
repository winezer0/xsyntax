package parse_java

import (
	"strings"
	"unicode"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

// parseJavaModifiers 解析Java修饰符
func parseJavaModifiers(node *treesitter.Node, sourceCode []byte) []string {
	var modifiers []string

	// 查找修饰符节点
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if langutils.GetNodeType(child) == "modifiers" {
			for j := 0; j < int(child.ChildCount()); j++ {
				modChild := child.Child(uint(j))
				modifiers = append(modifiers, langutils.GetNodeText(modChild, sourceCode))
			}
			break
		}
	}

	return modifiers
}

func applyJavaCallTypeResolution(methods []symodels.MethodInfo, classes []symodels.ClassInfo, vars []symodels.VariableInfo, deps []symodels.DependentInfo) {
	pkg := getJavaPackageName(deps)
	importMap, wildcardPkgs := buildJavaImportMap(deps)
	classFullMap := buildJavaClassFullMap(classes, pkg)
	fieldTypes := buildJavaFieldTypeMap(vars, pkg, importMap, wildcardPkgs, classFullMap)

	for i := range methods {
		paramTypes := buildJavaParamTypeMap(methods[i].Params, pkg, importMap, wildcardPkgs, classFullMap)
		for j := range methods[i].CalledMethods {
			call := &methods[i].CalledMethods[j]
			if call.CallKind == string(symodels.CallKindConstructor) {
				applyJavaConstructorCallResolution(call, pkg, importMap, wildcardPkgs, classFullMap)
				continue
			}
			applyJavaReceiverResolution(call, paramTypes, fieldTypes, pkg, importMap, wildcardPkgs, classFullMap)
		}
	}
}

func resolveJavaTypeName(typeName string, pkg string, importMap map[string]string, wildcardPkgs []string, classFullMap map[string]string) string {
	base := normalizeJavaTypeName(typeName)
	if base == "" {
		return ""
	}
	if strings.Contains(base, ".") {
		return base
	}
	if full, ok := importMap[base]; ok {
		return full
	}
	if full, ok := classFullMap[base]; ok {
		return full
	}
	for _, wp := range wildcardPkgs {
		if wp != "" {
			return wp + "." + base
		}
	}
	if pkg != "" {
		return pkg + "." + base
	}
	return base
}

func normalizeJavaTypeName(typeName string) string {
	t := normalizeTypeName(typeName)
	if t == "" {
		return ""
	}
	for strings.HasSuffix(t, "[]") {
		t = strings.TrimSuffix(t, "[]")
	}
	t = strings.TrimSpace(t)
	if strings.HasPrefix(t, "? extends ") {
		t = strings.TrimPrefix(t, "? extends ")
	}
	if strings.HasPrefix(t, "? super ") {
		t = strings.TrimPrefix(t, "? super ")
	}
	return strings.TrimSpace(t)
}

func applyJavaReceiverResolution(call *symodels.CalleeInfo, paramTypes map[string]string, fieldTypes map[string]string, pkg string, importMap map[string]string, wildcardPkgs []string, classFullMap map[string]string) {
	if call == nil || call.Receiver == "" || call.FuncName == "" {
		return
	}
	recv := call.Receiver
	if recv == "this" || recv == "super" {
		return
	}
	if strings.Contains(recv, ".") {
		return
	}
	if t, ok := paramTypes[recv]; ok {
		call.Receiver = t
		call.Name = t + "." + call.FuncName
		return
	}
	if t, ok := fieldTypes[recv]; ok {
		call.Receiver = t
		call.Name = t + "." + call.FuncName
		return
	}
	if isJavaTypeLike(recv) {
		t := resolveJavaTypeName(recv, pkg, importMap, wildcardPkgs, classFullMap)
		if t != "" {
			call.Receiver = t
			call.Name = t + "." + call.FuncName
		}
	}
}

func applyJavaConstructorCallResolution(call *symodels.CalleeInfo, pkg string, importMap map[string]string, wildcardPkgs []string, classFullMap map[string]string) {
	if call == nil {
		return
	}
	base := call.FuncName
	if base == "" {
		base = call.Name
	}
	if base == "" {
		return
	}
	if base == "this" || base == "super" {
		return
	}
	resolved := resolveJavaTypeName(base, pkg, importMap, wildcardPkgs, classFullMap)
	if resolved != "" {
		call.Name = resolved
		call.FuncName = resolved
	}
}

func isJavaTypeLike(s string) bool {
	if s == "" {
		return false
	}
	r := []rune(s)
	return unicode.IsUpper(r[0])
}
