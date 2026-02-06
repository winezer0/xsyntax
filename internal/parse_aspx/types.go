package parse_aspx

type scriptBlock struct {
	Content     string // 块内容
	Start       int    // 块起始偏移
	End         int    // 块结束偏移
	OffsetStart int    // 内容起始偏移
	OffsetEnd   int    // 内容结束偏移
}
type inlineBlock struct {
	name             string // 块名称
	content          string // 块内容
	startLine        int    // 块起始行
	endLine          int    // 块结束行
	contentStartLine int    // 块内容起始行
}

func (b scriptBlock) contentOffset(src []byte, headerLines int) int {
	return inlineContentOffset(pointFromByteOffset(src, b.OffsetStart), headerLines)
}
