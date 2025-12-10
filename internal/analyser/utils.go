package analyser

import (
	"bufio"
	"os"
	"strings"
)

type BlockInfo struct {
	File      string
	StartLine int
	EndLine   int
}

type CodeSnippet struct {
	MethodID   string
	MethodName string
	File       string
	StartLine  int
	EndLine    int
	Content    string
}

type CallerRef struct {
	CallerID   string
	CallerName string
	File       string
	StartLine  int
	EndLine    int
}

func GetGlobalExecutableBlocks(parsed *ParsedInfo) []BlockInfo {
	if parsed == nil {
		return nil
	}
	var ranges [][2]int
	for _, m := range parsed.MethodInfos {
		s, _ := m[string(MethodStart)].(int)
		e, _ := m[string(MethodEnd)].(int)
		if s > 0 && e >= s {
			ranges = append(ranges, [2]int{s, e})
		}
	}
	for _, c := range parsed.ClassInfos {
		s, _ := c[string(ClassStart)].(int)
		e, _ := c[string(ClassEnd)].(int)
		if s > 0 && e >= s {
			ranges = append(ranges, [2]int{s, e})
		}
		if methods, ok := c[string(ClassMethods)].([]map[string]interface{}); ok {
			for _, m := range methods {
				s, _ := m[string(MethodStart)].(int)
				e, _ := m[string(MethodEnd)].(int)
				if s > 0 && e >= s {
					ranges = append(ranges, [2]int{s, e})
				}
			}
		}
	}
	if len(ranges) == 0 {
		return nil
	}
	// sort by start
	for i := 0; i < len(ranges); i++ {
		for j := i + 1; j < len(ranges); j++ {
			if ranges[j][0] < ranges[i][0] {
				ranges[i], ranges[j] = ranges[j], ranges[i]
			}
		}
	}
	var blocks []BlockInfo
	// derive file from first method/class if available
	file := ""
	for _, m := range parsed.MethodInfos {
		if f, ok := m[string(MethodFile)].(string); ok && f != "" {
			file = f
			break
		}
	}
	if file == "" {
		for _, c := range parsed.ClassInfos {
			if f, ok := c[string(MethodFile)].(string); ok && f != "" {
				file = f
				break
			}
		}
	}
	prevEnd := 0
	for _, r := range ranges {
		if r[0]-prevEnd > 1 {
			start := prevEnd + 1
			end := r[0] - 1
			if start <= end {
				blocks = append(blocks, BlockInfo{File: file, StartLine: start, EndLine: end})
			}
		}
		if r[1] > prevEnd {
			prevEnd = r[1]
		}
	}
	// trailing block: conservatively add next line after last range
	if prevEnd > 0 {
		blocks = append(blocks, BlockInfo{File: file, StartLine: prevEnd + 1, EndLine: prevEnd + 1})
	}
	// trim zero/negative ranges
	var filtered []BlockInfo
	for _, b := range blocks {
		if b.StartLine > 0 && b.EndLine >= b.StartLine {
			filtered = append(filtered, b)
		}
	}
	return filtered
}

func FindMethodByLine(parsed *ParsedInfo, file string, line int) map[string]interface{} {
	if parsed == nil {
		return nil
	}
	match := func(m map[string]interface{}) bool {
		s, sOk := m[string(MethodStart)].(int)
		e, eOk := m[string(MethodEnd)].(int)
		if !sOk || !eOk {
			return false
		}
		if line < s || line > e {
			return false
		}
		if file == "" {
			return true
		}
		if f, ok := m[string(MethodFile)].(string); ok {
			return f == file
		}
		return true
	}
	for _, m := range parsed.MethodInfos {
		if match(m) {
			return m
		}
	}
	for _, c := range parsed.ClassInfos {
		if methods, ok := c[string(ClassMethods)].([]map[string]interface{}); ok {
			for _, m := range methods {
				if match(m) {
					return m
				}
			}
		}
	}
	return nil
}

func ReadCodeByRange(file string, startLine, endLine int) string {
	if file == "" || startLine <= 0 || endLine < startLine {
		return ""
	}
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	sc.Split(bufio.ScanLines)
	idx := 0
	for sc.Scan() {
		idx++
		if idx < startLine {
			continue
		}
		if idx > endLine {
			break
		}
		lines = append(lines, sc.Text())
	}
	// simple trim leading/trailing blanks
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	j := len(lines) - 1
	for j >= i && strings.TrimSpace(lines[j]) == "" {
		j--
	}
	if i <= j {
		return strings.Join(lines[i:j+1], "\n")
	}
	return ""
}

func GetCalledMethodCodes(method string, parsed *ParsedInfo) []CodeSnippet {
	if parsed == nil || method == "" {
		return nil
	}
	// locate target method info
	var target map[string]interface{}
	for _, m := range parsed.MethodInfos {
		if id, ok := m[string(MethodUniqID)].(string); ok && id == method {
			target = m
			break
		}
	}
	if target == nil {
		for _, c := range parsed.ClassInfos {
			if methods, ok := c[string(ClassMethods)].([]map[string]interface{}); ok {
				for _, m := range methods {
					if id, ok := m[string(MethodUniqID)].(string); ok && id == method {
						target = m
						break
					}
				}
			}
		}
	}
	if target == nil {
		return nil
	}
	called, _ := target[string(MethodCalledMethods)].([]map[string]interface{})
	var snippets []CodeSnippet
	// naive resolution: match by name in global methods and class methods within the same parsed
	for _, cm := range called {
		cname, _ := cm[string(MethodName)].(string)
		if cname == "" {
			continue
		}
		// search global methods
		for _, info := range parsed.MethodInfos {
			if n, _ := info[string(MethodName)].(string); n == cname {
				mid, _ := info[string(MethodUniqID)].(string)
				file, _ := info[string(MethodFile)].(string)
				s, _ := info[string(MethodStart)].(int)
				e, _ := info[string(MethodEnd)].(int)
				content := ReadCodeByRange(file, s, e)
				snippets = append(snippets, CodeSnippet{MethodID: mid, MethodName: n, File: file, StartLine: s, EndLine: e, Content: content})
			}
		}
		// search class methods
		for _, cls := range parsed.ClassInfos {
			if methods, ok := cls[string(ClassMethods)].([]map[string]interface{}); ok {
				for _, info := range methods {
					if n, _ := info[string(MethodName)].(string); n == cname {
						mid, _ := info[string(MethodUniqID)].(string)
						file, _ := info[string(MethodFile)].(string)
						s, _ := info[string(MethodStart)].(int)
						e, _ := info[string(MethodEnd)].(int)
						content := ReadCodeByRange(file, s, e)
						snippets = append(snippets, CodeSnippet{MethodID: mid, MethodName: n, File: file, StartLine: s, EndLine: e, Content: content})
					}
				}
			}
		}
	}
	return snippets
}

func FindCallers(targetMethodID string, allParsedInfos map[string]*ParsedInfo) []CallerRef {
	if targetMethodID == "" || len(allParsedInfos) == 0 {
		return nil
	}
	mr := NewMapBuilder().BuildAllMaps(allParsedInfos)
	targetInfo, ok := mr.MethodIDToInfo[targetMethodID]
	if !ok {
		return nil
	}
	targetName, _ := targetInfo[string(MethodName)].(string)
	var refs []CallerRef
	for _, parsed := range allParsedInfos {
		// global methods
		for _, m := range parsed.MethodInfos {
			called, _ := m[string(MethodCalledMethods)].([]map[string]interface{})
			for _, cm := range called {
				cname, _ := cm[string(MethodName)].(string)
				if cname == targetName && targetName != "" {
					name, _ := m[string(MethodName)].(string)
					file, _ := m[string(MethodFile)].(string)
					s, _ := m[string(MethodStart)].(int)
					e, _ := m[string(MethodEnd)].(int)
					id, _ := m[string(MethodUniqID)].(string)
					refs = append(refs, CallerRef{CallerID: id, CallerName: name, File: file, StartLine: s, EndLine: e})
					break
				}
			}
		}
		// class methods
		for _, c := range parsed.ClassInfos {
			if methods, ok := c[string(ClassMethods)].([]map[string]interface{}); ok {
				for _, m := range methods {
					called, _ := m[string(MethodCalledMethods)].([]map[string]interface{})
					for _, cm := range called {
						cname, _ := cm[string(MethodName)].(string)
						if cname == targetName && targetName != "" {
							name, _ := m[string(MethodName)].(string)
							file, _ := m[string(MethodFile)].(string)
							s, _ := m[string(MethodStart)].(int)
							e, _ := m[string(MethodEnd)].(int)
							id, _ := m[string(MethodUniqID)].(string)
							refs = append(refs, CallerRef{CallerID: id, CallerName: name, File: file, StartLine: s, EndLine: e})
							break
						}
					}
				}
			}
		}
	}
	return refs
}
