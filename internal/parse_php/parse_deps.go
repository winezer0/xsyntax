package parse_php

import (
	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

// analyzeDependentInfos 分析依赖信息
func (p *PHPLanguageParser) analyzeDependentInfos(rootNode *treesitter.Node, sourceCode []byte, path string) []symodels.DependentInfo {
	namespaces := p.analyzeNamespaces(rootNode, sourceCode)
	imports := p.analyzeImports(rootNode, sourceCode)
	classes := p.analyzeClassDefinitions(rootNode, sourceCode, path)
	functions := p.analyzeFunctionDefinitions(rootNode, sourceCode, path)
	var deps []symodels.DependentInfo
	for _, ns := range namespaces {
		if ns.Name == "" {
			continue
		}
		id := ns.Name
		deps = append(deps, symodels.DependentInfo{
			Type:       "namespace",
			Identifier: id,
			StartLine:  ns.Start,
			EndLine:    ns.End,
		})
	}
	deps = append(deps, imports...)
	for _, c := range classes {
		if c.Name == "" {
			continue
		}
		deps = append(deps, symodels.DependentInfo{
			Type:       "class",
			Identifier: c.Name,
			StartLine:  c.Start,
			EndLine:    c.End,
		})
	}
	for _, f := range functions {
		if f.Name == "" {
			continue
		}
		deps = append(deps, symodels.DependentInfo{
			Type:       "function",
			Identifier: f.Name,
			StartLine:  f.Start,
			EndLine:    f.End,
		})
	}
	return deps
}

// analyzeImports 分析导入语句
// TODO 需要修复，deps应该保留导入的类信息  DepsImports    DepInfoField = "imports"    // 依赖的导入信息 	DepsNamespaces DepInfoField = "namespaces" // 依赖的命名空间信息
func (p *PHPLanguageParser) analyzeImports(rootNode *treesitter.Node, sourceCode []byte) []symodels.DependentInfo {
	var imports []symodels.DependentInfo
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			if cname == "import.use" || cname == "import.include" || cname == "import.require" {
				node := &capture.Node
				path := langutils.GetNodeText(node, sourceCode)
				if path == "" {
					continue
				}
				imports = append(imports, symodels.DependentInfo{
					Type:       "import",
					Identifier: path,
					StartLine:  int(node.StartPosition().Row) + 1,
					EndLine:    int(node.EndPosition().Row) + 1,
				})
			}
		}
	}
	return imports
}

// analyzeFunctionDefinitions (Lightweight)
func (p *PHPLanguageParser) analyzeFunctionDefinitions(rootNode *treesitter.Node, sourceCode []byte, path string) []symodels.MethodInfo {
	var functions []symodels.MethodInfo
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, rootNode, sourceCode)

	for match := matches.Next(); match != nil; match = matches.Next() {
		var funcNode *treesitter.Node
		var name string
		isFunc := false

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			if cname == "function.def" {
				isFunc = true
				funcNode = &capture.Node
			} else if cname == "function.name" {
				name = langutils.GetNodeText(&capture.Node, sourceCode)
			}
		}

		if isFunc && funcNode != nil {
			funcInfo := symodels.MethodInfo{}
			funcInfo.Name = name
			startPos := funcNode.StartPosition()
			endPos := funcNode.EndPosition()
			funcInfo.Start = int(startPos.Row) + 1
			funcInfo.End = int(endPos.Row) + 1
			funcInfo.MethodType = string(symodels.MethodTypeGeneral)
			funcInfo.UniqId = langutils.GenMethodID(path, funcInfo.Name, funcInfo.Start)
			functions = append(functions, funcInfo)
		}
	}
	return functions
}
