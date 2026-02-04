package syntaxutils

import (
	"bufio"
	"os"
	"strings"
)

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
