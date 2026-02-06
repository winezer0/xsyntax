package parse_go

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"strings"
)

func (p *GoLanguageParser) extractMethod(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, isMethod bool, path string) symodels.MethodInfo {
	methodInfo := symodels.MethodInfo{}

	if n, ok := captures["function.name"]; ok {
		methodInfo.Name = langutils.GetNodeText(n, src)
	} else if n, ok := captures["method.name"]; ok {
		methodInfo.Name = langutils.GetNodeText(n, src)
	}

	methodInfo.Start = int(node.StartPosition().Row) + 1
	methodInfo.End = int(node.EndPosition().Row) + 1

	if params := langutils.GetChildByFieldName(node, "parameters"); params != nil {
		methodInfo.Params = parseGoParams(params, src)
	}
	if result := langutils.GetChildByFieldName(node, "result"); result != nil {
		var returns []symodels.ReturnInfo
		if result.Kind() == "parameter_list" {
			for i := 0; i < int(result.ChildCount()); i++ {
				child := result.Child(uint(i))
				if child.Kind() != "parameter_declaration" {
					continue
				}
				typeNode := langutils.GetChildByFieldName(child, "type")
				if typeNode == nil {
					continue
				}
				retType := strings.TrimSpace(langutils.GetNodeText(typeNode, src))
				if retType != "" {
					returns = append(returns, symodels.ReturnInfo{Type: retType})
				}
			}
		} else {
			retType := strings.TrimSpace(langutils.GetNodeText(result, src))
			if retType != "" {
				returns = append(returns, symodels.ReturnInfo{Type: retType})
			}
		}
		if len(returns) > 0 {
			methodInfo.Returns = returns
		}
	}

	if isMethod {
		methodInfo.MethodType = string(symodels.MethodTypeClass)
		// Receiver
		// The query doesn't explicitly capture receiver node in captures map (unless we add it)
		// But we can traverse.
		// In Go tree-sitter: method_declaration has field `receiver`
		if recv := langutils.GetChildByFieldName(node, "receiver"); recv != nil {
			recvText := langutils.GetNodeText(recv, src)
			methodInfo.Object = recvText

			// Extract struct name from receiver
			// Receiver is usually (r *Type) or (Type) or (*Type)
			// We want "Type"
			// Simple heuristic: remove parens, remove variable name if present, remove *
			// Better: parse children of receiver (parameter_list -> parameter_declaration -> type)
			// parameter_declaration has name and type.
			// Let's traverse down.
			// receiver -> parameter_list -> parameter_declaration
			paramList := recv // receiver node IS a parameter_list in grammar? No, receiver field IS a parameter_list
			if paramList.ChildCount() > 0 {
				// Usually ( param_decl ) - so child 1? Or just find parameter_declaration
				// ( parameter_list ( parameter_declaration ... ) )
				// wait, GetChildByFieldName(node, "receiver") returns the parameter_list node.
				// We iterate children to find parameter_declaration
				var paramDecl *treesitter.Node
				for i := 0; i < int(paramList.ChildCount()); i++ {
					child := paramList.Child(uint(i))
					if child.Kind() == "parameter_declaration" {
						paramDecl = child
						break
					}
				}

				if paramDecl != nil {
					// type field
					typeNode := langutils.GetChildByFieldName(paramDecl, "type")
					if typeNode != nil {
						typeName := langutils.GetNodeText(typeNode, src)
						// Handle pointer: *TypeName -> TypeName
						typeName = strings.TrimPrefix(typeName, "*")
						// Handle formatting/spaces
						typeName = strings.TrimSpace(typeName)
						methodInfo.Class = typeName
					}
				}
			}
		}
	} else {
		methodInfo.MethodType = string(symodels.MethodTypeGeneral)
	}

	methodInfo.UniqId = langutils.GenMethodID(path, methodInfo.Name, methodInfo.Start)
	methodInfo.CalledMethods = []symodels.CalleeInfo{}
	return methodInfo
}
