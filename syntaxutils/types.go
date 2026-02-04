package syntaxutils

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

type BlockInfo struct {
	File      string
	StartLine int
	EndLine   int
}
