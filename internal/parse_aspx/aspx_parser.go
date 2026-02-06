package parse_aspx

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"regexp"
	"strconv"
	"strings"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterhtml "github.com/tree-sitter/tree-sitter-html/bindings/go"
	"github.com/winezer0/xsyntax/internal/parse_asp"
	"github.com/winezer0/xsyntax/internal/parse_csharp"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

// ASPXLanguageParser 解析 .parse_aspx/.ascx 文件：提取代码块与语言指令，然后转交C#或VB解析
// 中文注释：最常见语法支持：C# 代码块与 code-behind
type ASPXLanguageParser struct{ language *treesitter.Language }

func NewASPXLanguageParser() (*ASPXLanguageParser, error) {
	return &ASPXLanguageParser{language: treesitter.NewLanguage(treesitterhtml.Language())}, nil
}

func (p *ASPXLanguageParser) GetLanguage() *treesitter.Language { return p.language }

func (p *ASPXLanguageParser) GetFileExtensions() []string {
	return []string{".aspx", ".ascx", ".asmx", ".ashx", ".asax", ".axd", ".master", ".cshtml", ".vbhtml", ".soap", ".svc"}
}

func (p *ASPXLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	normalizedPath := utils.NormalizeFilepath(path)
	var methods []symodels.MethodInfo
	var classInfos []symodels.ClassInfo
	var variableInfos []symodels.VariableInfo

	var inlineBlocks []inlineBlock

	// 1. Analyze Dependencies (Inherits, Master, Language)
	deps := p.analyzeDependentInfos(content)

	// 2. Extract Script Blocks (<script runat="server">)
	scriptBlocks := extractScriptBlocks(string(content))
	for i, b := range scriptBlocks {
		startLine := pointFromByteOffset(content, b.Start)
		m := symodels.MethodInfo{
			Name:       "script_block_" + strconv.Itoa(i+1),
			File:       normalizedPath,
			Start:      startLine,
			End:        pointFromByteOffset(content, b.End),
			MethodType: string(symodels.MethodTypeGlobal),
			FullName:   "script_block_" + strconv.Itoa(i+1),
		}
		m.UniqId = langutils.GenMethodID(path, m.Name, startLine)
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
		subStart, subEnd := idx[2], idx[3]
		blockContent := content[subStart:subEnd]
		contentStartLine := pointFromByteOffset(content, subStart) + leadingNewlineCount(blockContent)
		// inner content
		m := symodels.MethodInfo{
			Name:       "code_block_" + strconv.Itoa(i+1),
			File:       normalizedPath,
			Start:      pointFromByteOffset(content, start),
			End:        pointFromByteOffset(content, end),
			MethodType: string(symodels.MethodTypeHtmlMixedBlock),
			FullName:   "code_block_" + strconv.Itoa(i+1),
		}
		m.UniqId = langutils.GenMethodID(path, m.Name, m.Start)
		methods = append(methods, m)
		inlineBlocks = append(inlineBlocks, inlineBlock{
			name:             m.Name,
			content:          string(blockContent),
			startLine:        m.Start,
			endLine:          m.End,
			contentStartLine: contentStartLine,
		})
	}

	// B. Data Binding <%# ... %>
	bindMatches := regexp.MustCompile(`(?s)<%#\s*(.*?)\s*%>`).FindAllStringSubmatchIndex(string(content), -1)
	for i, idx := range bindMatches {
		start, end := idx[0], idx[1]
		subStart, subEnd := idx[2], idx[3]
		blockContent := content[subStart:subEnd]
		contentStartLine := pointFromByteOffset(content, subStart) + leadingNewlineCount(blockContent)
		m := symodels.MethodInfo{
			Name:       "bind_" + strconv.Itoa(i+1),
			File:       normalizedPath,
			Start:      pointFromByteOffset(content, start),
			End:        pointFromByteOffset(content, end),
			MethodType: string(symodels.MethodTypeHtmlMixedBlock),
			FullName:   "bind_" + strconv.Itoa(i+1),
		}
		m.UniqId = langutils.GenMethodID(path, m.Name, m.Start)
		methods = append(methods, m)
		inlineBlocks = append(inlineBlocks, inlineBlock{
			name:             m.Name,
			content:          string(blockContent),
			startLine:        m.Start,
			endLine:          m.End,
			contentStartLine: contentStartLine,
		})
	}

	// C. Expressions <%= ... %>
	exprMatches := regexp.MustCompile(`(?s)<%=\s*(.*?)\s*%>`).FindAllStringSubmatchIndex(string(content), -1)
	for i, idx := range exprMatches {
		start, end := idx[0], idx[1]
		subStart, subEnd := idx[2], idx[3]
		blockContent := content[subStart:subEnd]
		contentStartLine := pointFromByteOffset(content, subStart) + leadingNewlineCount(blockContent)
		m := symodels.MethodInfo{
			Name:       "expr_" + strconv.Itoa(i+1),
			File:       normalizedPath,
			Start:      pointFromByteOffset(content, start),
			End:        pointFromByteOffset(content, end),
			MethodType: string(symodels.MethodTypeHtmlMixedBlock),
			FullName:   "expr_" + strconv.Itoa(i+1),
		}
		m.UniqId = langutils.GenMethodID(path, m.Name, m.Start)
		methods = append(methods, m)
		inlineBlocks = append(inlineBlocks, inlineBlock{
			name:             m.Name,
			content:          string(blockContent),
			startLine:        m.Start,
			endLine:          m.End,
			contentStartLine: contentStartLine,
		})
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
						start := int(capture.Node.StartPosition().Row) + 1
						m := symodels.MethodInfo{
							Name:       string(symodels.MethodTypeHtmlMixedBlock),
							File:       normalizedPath,
							Start:      start,
							End:        int(capture.Node.EndPosition().Row) + 1,
							MethodType: string(symodels.MethodTypeHtmlMixedBlock),
							FullName:   string(symodels.MethodTypeHtmlMixedBlock),
						}
						m.UniqId = langutils.GenMethodID(path, m.Name, start)
						methods = append(methods, m)
					}
				}
			}
		}
		q.Close()
	}

	methodIndex := make(map[string]int)
	for i := range methods {
		methodIndex[methods[i].Name] = i
	}

	langType := aspxLangType(detectAspxLanguage(string(content)))
	var inherits []string
	for _, dep := range deps {
		if dep.Type == "inherit" && dep.Identifier != "" {
			inherits = append(inherits, dep.Identifier)
		}
	}
	pageClassName := aspxPageClassName(inherits)

	if langType == symodels.CSharp {
		csharpParser, err := parse_csharp.NewCSharpLanguageParser()
		if err == nil {
			for _, b := range scriptBlocks {
				wrapper := buildCSharpScriptWrapper(pageClassName, b.Content)
				parsed, err := csharpParser.ParseContent(normalizedPath, []byte(wrapper))
				if err == nil && parsed != nil {
					offset := b.contentOffset(content, 1)
					blockStart := pointFromByteOffset(content, b.OffsetStart)
					blockEnd := pointFromByteOffset(content, b.OffsetEnd)
					parsedMethods, parsedClasses, parsedVars := normalizeParsedInfo(parsed, normalizedPath, offset, pageClassName, blockStart, blockEnd, 1)
					methods = appendDedupMethods(methods, parsedMethods)
					classInfos = mergeClassInfos(classInfos, parsedClasses)
					variableInfos = append(variableInfos, parsedVars...)
				}
			}
			for _, b := range inlineBlocks {
				blockBody := strings.TrimLeft(b.content, "\r\n")
				if strings.HasPrefix(b.name, "bind_") || strings.HasPrefix(b.name, "expr_") {
					blockBody = "var __aspxValue = " + strings.TrimSpace(blockBody) + ";"
				}
				wrapper := buildCSharpInlineWrapper(pageClassName, b.name, blockBody)
				parsed, err := csharpParser.ParseContent(normalizedPath, []byte(wrapper))
				if err == nil && parsed != nil {
					offset := inlineContentOffset(b.contentStartLine, 2)
					if idx, ok := methodIndex[b.name]; ok {
						calls := extractCallsFromParsed(parsed, offset, 2)
						methods[idx].CalledMethods = mergeCalls(methods[idx].CalledMethods, calls)
					}
				}
			}
		}
	} else if langType == symodels.ASP {
		vbParser, err := parse_asp.NewASPVBLanguageParser()
		if err == nil {
			for _, b := range scriptBlocks {
				parsed, err := vbParser.ParseContent(normalizedPath, []byte(b.Content))
				if err == nil && parsed != nil {
					offset := inlineContentOffset(pointFromByteOffset(content, b.OffsetStart), 0)
					blockStart := pointFromByteOffset(content, b.OffsetStart)
					blockEnd := pointFromByteOffset(content, b.OffsetEnd)
					parsedMethods, parsedClasses, parsedVars := normalizeParsedInfo(parsed, normalizedPath, offset, pageClassName, blockStart, blockEnd, 0)
					methods = appendDedupMethods(methods, parsedMethods)
					classInfos = mergeClassInfos(classInfos, parsedClasses)
					variableInfos = append(variableInfos, parsedVars...)
				}
			}
			for _, b := range inlineBlocks {
				blockBody := strings.TrimLeft(b.content, "\r\n")
				wrapper := buildVBInlineWrapper(b.name, blockBody)
				parsed, err := vbParser.ParseContent(normalizedPath, []byte(wrapper))
				if err == nil && parsed != nil {
					offset := inlineContentOffset(b.contentStartLine, 1)
					if idx, ok := methodIndex[b.name]; ok {
						calls := extractCallsFromParsed(parsed, offset, 1)
						methods[idx].CalledMethods = mergeCalls(methods[idx].CalledMethods, calls)
					}
				}
			}
		}
	}

	parsedInfo := &symodels.ParsedInfo{
		File:          normalizedPath,
		Lang:          symodels.ASPX,
		MethodInfos:   methods,
		ClassInfos:    classInfos,
		VariableInfos: variableInfos,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}
