package symodels

type BlockInfo struct {
	File      string
	StartLine int
	EndLine   int
}

// GetGlobalCodeBlocks 获取单个解析文件中的所有全局代码块
// 注意：此方法目前处理单个 ParsedInfo，未来如果需要处理集合，可以扩展
func (p *ParsedInfo) GetGlobalCodeBlocks() []BlockInfo {
	if p == nil {
		return nil
	}
	var ranges [][2]int
	for _, m := range p.MethodInfos {
		s, _ := m[string(MethodStart)].(int)
		e, _ := m[string(MethodEnd)].(int)
		if s > 0 && e >= s {
			ranges = append(ranges, [2]int{s, e})
		}
	}
	for _, c := range p.ClassInfos {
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
	for _, m := range p.MethodInfos {
		if f, ok := m[string(MethodFile)].(string); ok && f != "" {
			file = f
			break
		}
	}
	if file == "" {
		for _, c := range p.ClassInfos {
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
