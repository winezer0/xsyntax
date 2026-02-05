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

var aspxStrict = true

func NewASPXLanguageParser() *ASPXLanguageParser {
	return &ASPXLanguageParser{language: treesitter.NewLanguage(treesitterhtml.Language())}
}
func (p *ASPXLanguageParser) GetLanguage() *treesitter.Language { return p.language }

func (p *ASPXLanguageParser) GetFileExtensions() []string { return []string{".parse_aspx", ".ascx"} }

func (p *ASPXLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	lang := detectAspxLanguage(string(content))
	blocks := extractAspxCodeBlocks(string(content))
	var methods, classes, vars []map[string]interface{}
	deps := map[string]interface{}{"language": lang}
	for i, b := range blocks {
		m := map[string]interface{}{
			string(symodels.MethodName):  "block_" + strconv.Itoa(i+1),
			string(symodels.MethodStart): i + 1,
			string(symodels.MethodEnd):   i + 1,
		}
		if aspxStrict {
			m["snippet"] = b
		}
		methods = append(methods, m)
	}
	// 识别数据绑定与表达式块
	bindMatches := regexp.MustCompile(`(?s)<%#\s*(.*?)\s*%>`).FindAllStringSubmatchIndex(string(content), -1)
	for i, idx := range bindMatches {
		start := idx[0]
		end := idx[1]
		text := string(content[start:end])
		m := map[string]interface{}{
			string(symodels.MethodName):  "bind_" + strconv.Itoa(i+1),
			string(symodels.MethodStart): pointFromByteOffset(content, start),
			string(symodels.MethodEnd):   pointFromByteOffset(content, end),
		}
		if aspxStrict {
			m["snippet"] = text
		}
		methods = append(methods, m)
	}
	exprMatches := regexp.MustCompile(`(?s)<%=\s*(.*?)\s*%>`).FindAllStringSubmatchIndex(string(content), -1)
	for i, idx := range exprMatches {
		start := idx[0]
		end := idx[1]
		text := string(content[start:end])
		m := map[string]interface{}{
			string(symodels.MethodName):  "expr_" + strconv.Itoa(i+1),
			string(symodels.MethodStart): pointFromByteOffset(content, start),
			string(symodels.MethodEnd):   pointFromByteOffset(content, end),
		}
		if aspxStrict {
			m["snippet"] = text
		}
		methods = append(methods, m)
	}
	// 使用 HTML grammar 的查询尝试捕获包含 <% %> 的文本区域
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
							string(symodels.MethodName):  "html_block",
							string(symodels.MethodStart): int(capture.Node.StartPosition().Row) + 1,
							string(symodels.MethodEnd):   int(capture.Node.EndPosition().Row) + 1,
							"snippet":                    text,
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

func (p *ASPXLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	return nil
}
func (p *ASPXLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	return nil
}
func (p *ASPXLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	return nil
}
func (p *ASPXLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	info := map[string]interface{}{}
	info["language"] = detectAspxLanguage(string(src))
	inherits := regexp.MustCompile(`(?i)<%@\s*Page[^%]*Inherits\s*=\s*"([^"]+)"`).FindStringSubmatch(string(src))
	if len(inherits) > 1 {
		info["inherits"] = inherits[1]
	}
	master := regexp.MustCompile(`(?i)<%@\s*Page[^%]*MasterPageFile\s*=\s*"([^"]+)"`).FindStringSubmatch(string(src))
	if len(master) > 1 {
		info["master"] = master[1]
	}
	return info
}

// AnalyzeGlobalCodeCalls 分析全局代码调用 (ASPX中通常是嵌入的代码块，已由ParseFile处理)
func (p *ASPXLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
	return nil
}

// detectAspxLanguage 检测页面语言
func detectAspxLanguage(text string) string {
	re := regexp.MustCompile(`(?i)<%@\s*Page[^%]*Language\s*=\s*"([A-Za-z#]+)"`) // 中文注释：匹配Page指令
	m := re.FindStringSubmatch(text)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

// extractAspxCodeBlocks 提取 <% ... %> 块
func extractAspxCodeBlocks(text string) []string {
	re := regexp.MustCompile(`(?s)<%([^%]+)%>`) // 中文注释：跨行匹配
	var blocks []string
	ms := re.FindAllStringSubmatch(text, -1)
	for _, m := range ms {
		if len(m) > 1 {
			blocks = append(blocks, m[1])
		}
	}
	return blocks
}

func hasAspxBlock(text string) bool {
	re := regexp.MustCompile(`(?s)<%[^%]*%>`)
	return re.MatchString(text)
}

func pointFromByteOffset(src []byte, byteOffset int) int {
	if byteOffset <= 0 {
		return 1
	}
	nl := 1
	for i := 0; i < len(src) && i < byteOffset; i++ {
		if src[i] == '\n' {
			nl++
		}
	}
	return nl
}
