package mapper

type MethodSnippet struct {
	MethodID   string
	MethodName string
	File       string
	StartLine  int
	EndLine    int
	Content    string
}
