package parse_java

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

func buildJavaFieldTypeMap(vars []symodels.VariableInfo, pkg string, importMap map[string]string, wildcardPkgs []string, classFullMap map[string]string) map[string]string {
	m := make(map[string]string)
	for _, v := range vars {
		if v.Category != string(symodels.VarCategoryField) || v.Name == "" || v.ValueType == "" {
			continue
		}
		resolved := resolveJavaTypeName(v.ValueType, pkg, importMap, wildcardPkgs, classFullMap)
		if resolved != "" {
			m[v.Name] = resolved
		}
	}
	return m
}

func buildJavaParamTypeMap(params []symodels.ParamInfo, pkg string, importMap map[string]string, wildcardPkgs []string, classFullMap map[string]string) map[string]string {
	m := make(map[string]string)
	for _, p := range params {
		if p.Name == "" || p.Type == "" {
			continue
		}
		resolved := resolveJavaTypeName(p.Type, pkg, importMap, wildcardPkgs, classFullMap)
		if resolved != "" {
			m[p.Name] = resolved
		}
	}
	return m
}

// parseJavaParameters 解析Java参数列表
func parseJavaParameters(node *treesitter.Node, sourceCode []byte) []symodels.ParamInfo {
	var parameters []symodels.ParamInfo

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		if langutils.GetNodeType(child) == "formal_parameter" {
			param := symodels.ParamInfo{}

			// 获取参数名
			nameNode := langutils.GetChildByFieldName(child, "name")
			if nameNode != nil {
				param.Name = langutils.GetNodeText(nameNode, sourceCode)
			}

			// 获取参数类型
			typeNode := langutils.GetChildByFieldName(child, "type")
			if typeNode != nil {
				param.Type = langutils.GetNodeText(typeNode, sourceCode)
			}

			if param.Name != "" || param.Type != "" {
				param.Index = len(parameters)
				parameters = append(parameters, param)
			}
		}
	}

	return parameters
}
