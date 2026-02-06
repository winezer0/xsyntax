package parse_aspx

import (
	"github.com/winezer0/xsyntax/internal/langutils"
	"regexp"
	"strings"

	"github.com/winezer0/xsyntax/symodels"
)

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
				Content:     text[m[2]:m[3]],
				Start:       m[0],
				End:         m[1],
				OffsetStart: m[2],
				OffsetEnd:   m[3],
			})
		}
	}
	return blocks
}

// detectAspxLanguage 检测页面语言
func detectAspxLanguage(text string) string {
	re := regexp.MustCompile(`(?i)<%@\s*Page[^%]*Language\s*=\s*["']([A-Za-z#]+)["']`)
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

func leadingNewlineCount(content []byte) int {
	count := 0
	for i := 0; i < len(content); i++ {
		if content[i] == '\n' {
			count++
			continue
		}
		if content[i] == '\r' {
			continue
		}
		break
	}
	return count
}

func aspxLangType(lang string) symodels.LangType {
	l := strings.ToLower(strings.TrimSpace(lang))
	if l == "" {
		return symodels.CSharp
	}
	if strings.Contains(l, "c#") || strings.Contains(l, "csharp") || strings.Contains(l, "cs") {
		return symodels.CSharp
	}
	if strings.Contains(l, "vb") {
		return symodels.ASP
	}
	return symodels.CSharp
}

func aspxPageClassName(inherits []string) string {
	if len(inherits) == 0 {
		return "AspxPage"
	}
	name := strings.TrimSpace(inherits[0])
	if name == "" {
		return "AspxPage"
	}
	parts := strings.Split(name, ".")
	candidate := strings.TrimSpace(parts[len(parts)-1])
	if candidate == "" {
		return "AspxPage"
	}
	return candidate
}

func buildCSharpScriptWrapper(className, code string) string {
	return "public partial class " + className + " {\n" + code + "\n}\n"
}

func buildCSharpInlineWrapper(className, methodName, code string) string {
	return "public partial class " + className + " {\npublic void " + methodName + "() {\n" + code + "\n}\n}\n"
}

func buildVBInlineWrapper(methodName, code string) string {
	return "Sub " + methodName + "()\n" + code + "\nEnd Sub\n"
}

func inlineContentOffset(contentStartLine, headerLines int) int {
	return contentStartLine - 1 - headerLines
}

func applyLineOffset(line, offset int) int {
	if line <= 0 {
		return line
	}
	res := line + offset
	if res <= 0 {
		return 1
	}
	return res
}

func normalizeParsedInfo(parsed *symodels.ParsedInfo, path string, offset int, pageClassName string, blockStart, blockEnd int, headerLines int) ([]symodels.MethodInfo, []symodels.ClassInfo, []symodels.VariableInfo) {
	var methods []symodels.MethodInfo
	for _, m := range parsed.MethodInfos {
		mi := offsetMethodInfo(m, offset, headerLines)
		mi.File = path
		mi.UniqId = langutils.GenMethodID(path, mi.Name, mi.Start)
		methods = append(methods, mi)
	}
	var classes []symodels.ClassInfo
	for _, c := range parsed.ClassInfos {
		ci := offsetClassInfo(c, offset, headerLines, path)
		ci.File = path
		if ci.Name == pageClassName && blockStart > 0 && blockEnd > 0 {
			ci.Start = blockStart
			ci.End = blockEnd
		}
		if ci.Name != "" && ci.Start > 0 {
			ci.UniqID = langutils.GenClassID(path, ci.Name, ci.Start)
		}
		classes = append(classes, ci)
	}
	var vars []symodels.VariableInfo
	for _, v := range parsed.VariableInfos {
		vi := offsetVariableInfo(v, offset)
		vars = append(vars, vi)
	}
	return methods, classes, vars
}
