package parse_aspx

import (
	"github.com/winezer0/xsyntax/symodels"
	"regexp"
)

type scriptBlock struct {
	Content string
	Start   int
	End     int
}

func extractScriptBlocks(text string) []scriptBlock {
	// Match <script runat="server"> ... </script>
	// Case insensitive for tag and attribute
	// We use a regex that looks for <script ... runat="server" ... >
	// This is a bit complex for regex, but typical ASPX is standard.
	// Pattern: <script[^>]*runat="server"[^>]*>(.*?)</script>
	// Using (?is) for case-insensitive and dot-matches-newline
	re := regexp.MustCompile(`(?is)<script[^>]*runat=["']server["'][^>]*>(.*?)</script>`)
	matches := re.FindAllStringSubmatchIndex(text, -1)
	var blocks []scriptBlock
	for _, m := range matches {
		if len(m) >= 4 {
			// m[0], m[1] is full match
			// m[2], m[3] is group 1 (content)
			blocks = append(blocks, scriptBlock{
				Content: text[m[2]:m[3]],
				Start:   m[0],
				End:     m[1],
			})
		}
	}
	return blocks
}

// analyzeDependentInfos extracts directives like <%@ Page Language="C#" ... %>
func (p *ASPXLanguageParser) analyzeDependentInfos(src []byte) map[string]interface{} {
	info := map[string]interface{}{}
	info[string(symodels.DepsLanguage)] = detectAspxLanguage(string(src))
	inherits := regexp.MustCompile(`(?i)<%@\s*Page[^%]*Inherits\s*=\s*"([^"]+)"`).FindStringSubmatch(string(src))
	if len(inherits) > 1 {
		info[string(symodels.DepsInherits)] = inherits[1]
	}
	master := regexp.MustCompile(`(?i)<%@\s*Page[^%]*MasterPageFile\s*=\s*"([^"]+)"`).FindStringSubmatch(string(src))
	if len(master) > 1 {
		info[string(symodels.DepsMaster)] = master[1]
	}
	return info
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
