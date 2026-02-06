package parse_aspx

import (
	"regexp"
	"strconv"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterhtml "github.com/tree-sitter/tree-sitter-html/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

// ASPXLanguageParser 解析 .parse_aspx/.ascx 文件：提取代码块与语言指令，然后转交C#或VB解析
// 中文注释：最常见语法支持：C# 代码块与 code-behind
type ASPXLanguageParser struct{ language *treesitter.Language }

func NewASPXLanguageParser() (*ASPXLanguageParser, error) {
	return &ASPXLanguageParser{language: treesitter.NewLanguage(treesitterhtml.Language())}, nil
}

func (p *ASPXLanguageParser) GetLanguage() *treesitter.Language { return p.language }

func (p *ASPXLanguageParser) GetFileExtensions() []string { return []string{".aspx", ".ascx"} }

func (p *ASPXLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	var methods, classes, vars []map[string]interface{}

	// 1. Analyze Dependencies (Inherits, Master, Language)
	deps := p.analyzeDependentInfos(content)

	// 2. Extract Script Blocks (<script runat="server">)
	scriptBlocks := extractScriptBlocks(string(content))
	for i, b := range scriptBlocks {
		m := map[string]interface{}{
			string(symodels.MethodName):    "script_block_" + strconv.Itoa(i+1),
			string(symodels.MethodStart):   pointFromByteOffset(content, b.Start),
			string(symodels.MethodEnd):     pointFromByteOffset(content, b.End),
			string(symodels.MethodSnippet): b.Content,
			string(symodels.MethodType):    string(symodels.MethodTypeGlobal),
		}
		methods = append(methods, m)
	}

	// 3. Extract Code Render Blocks (<% ... %>)
	// Note: The original extractAspxCodeBlocks captured ALL <%...%> including directives and expressions if not careful.
	// We should refine it to capture standard code blocks.
	// But sticking to existing logic for now, just merged into methods.

	// Re-implementing extraction with indices for all types in one pass ideally,
	// or just sequential regex passes with indices.

	// A. Standard Blocks <% ... %> (excluding @, =, #)
	blockMatches := regexp.MustCompile(`(?s)<%([^@=#].*?)%>`).FindAllStringSubmatchIndex(string(content), -1)
	for i, idx := range blockMatches {
		start, end := idx[0], idx[1]
		// inner content
		cStart, cEnd := idx[2], idx[3]
		text := string(content[cStart:cEnd])

		m := map[string]interface{}{
			string(symodels.MethodName):    "code_block_" + strconv.Itoa(i+1),
			string(symodels.MethodStart):   pointFromByteOffset(content, start),
			string(symodels.MethodEnd):     pointFromByteOffset(content, end),
			string(symodels.MethodSnippet): text,
			string(symodels.MethodType):    string(symodels.MethodTypeHtmlMixedBlock),
		}
		methods = append(methods, m)
	}

	// B. Data Binding <%# ... %>
	bindMatches := regexp.MustCompile(`(?s)<%#\s*(.*?)\s*%>`).FindAllStringSubmatchIndex(string(content), -1)
	for i, idx := range bindMatches {
		start, end := idx[0], idx[1]
		// inner content
		cStart, cEnd := idx[2], idx[3]
		text := string(content[cStart:cEnd])
		m := map[string]interface{}{
			string(symodels.MethodName):    "bind_" + strconv.Itoa(i+1),
			string(symodels.MethodStart):   pointFromByteOffset(content, start),
			string(symodels.MethodEnd):     pointFromByteOffset(content, end),
			string(symodels.MethodSnippet): text,
			string(symodels.MethodType):    string(symodels.MethodTypeHtmlMixedBlock),
		}
		methods = append(methods, m)
	}

	// C. Expressions <%= ... %>
	exprMatches := regexp.MustCompile(`(?s)<%=\s*(.*?)\s*%>`).FindAllStringSubmatchIndex(string(content), -1)
	for i, idx := range exprMatches {
		start, end := idx[0], idx[1]
		// inner content
		cStart, cEnd := idx[2], idx[3]
		text := string(content[cStart:cEnd])
		m := map[string]interface{}{
			string(symodels.MethodName):    "expr_" + strconv.Itoa(i+1),
			string(symodels.MethodStart):   pointFromByteOffset(content, start),
			string(symodels.MethodEnd):     pointFromByteOffset(content, end),
			string(symodels.MethodSnippet): text,
			string(symodels.MethodType):    string(symodels.MethodTypeHtmlMixedBlock),
		}
		methods = append(methods, m)
	}

	// 使用 HTML grammar 的查询尝试捕获包含 <% %> 的文本区域
	// This is kept as fallback/supplement
	q, err := treesitter.NewQuery(p.language, queries.HTMLQueryStrict)
	if err != nil {
		q, _ = treesitter.NewQuery(p.language, queries.HTMLQueryLight)
	}
	if q != nil {
		cur := treesitter.NewQueryCursor()
		defer cur.Close()
		parser := treesitter.NewParser()
		defer parser.Close()
		parser.SetLanguage(p.language)
		tree := parser.Parse(content, nil)
		if tree != nil {
			defer tree.Close()
			root := tree.RootNode()
			matches := cur.Matches(q, root, content)
			for m := matches.Next(); m != nil; m = matches.Next() {
				for _, capture := range m.Captures {
					text := capture.Node.Utf8Text(content)
					if hasAspxBlock(text) {
						methods = append(methods, map[string]interface{}{
							string(symodels.MethodName):    string(symodels.MethodTypeHtmlMixedBlock),
							string(symodels.MethodStart):   int(capture.Node.StartPosition().Row) + 1,
							string(symodels.MethodEnd):     int(capture.Node.EndPosition().Row) + 1,
							string(symodels.MethodSnippet): text,
							string(symodels.MethodType):    string(symodels.MethodTypeHtmlMixedBlock),
						})
					}
				}
			}
		}
		q.Close()
	}
	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.ASPX,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}
