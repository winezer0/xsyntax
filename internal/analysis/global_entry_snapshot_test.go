package analysis

import (
	"fmt"
	"strings"
	"testing"

	"github.com/winezer0/xsyntax/models"
)

func snapshotGlobal(p LanguageParser, lang models.LanguageType, files map[string]string) string {
	var parts []string
	for name, code := range files {
		res, err := p.ParseFile(name, []byte(code))
		if err != nil || res == nil {
			parts = append(parts, fmt.Sprintf("%s:ERR", name))
			continue
		}
		// GLOBAL_CODE calls
		var calls []string
		for _, m := range res.ParsedInfo.MethodInfos {
			if n, ok := m[string(models.MethodName)].(string); ok && n == "GLOBAL_CODE" {
				if bt, ok := m["block_type"].(string); ok {
					parts = append(parts, fmt.Sprintf("%s:block=%s", name, bt))
				}
				if arr, ok := m[string(models.MethodCalled)].([]map[string]interface{}); ok {
					for _, c := range arr {
						if cn, ok := c["name"].(string); ok {
							calls = append(calls, cn)
						}
					}
				}
			}
		}
		if len(calls) > 0 {
			parts = append(parts, fmt.Sprintf("%s:calls=%s", name, strings.Join(calls, ",")))
		}
		// Global variables
		vars := AnalyzeGlobalVariablesFromSource(lang, p, []byte(code))
		if len(vars) > 0 {
			varnames := []string{}
			for _, v := range vars {
				if nm, ok := v["name"].(string); ok {
					varnames = append(varnames, nm)
				}
			}
			parts = append(parts, fmt.Sprintf("%s:vars=%s", name, strings.Join(varnames, ",")))
		}
	}
	return strings.Join(parts, " | ")
}

func TestGlobalEntrySnapshotCrossFiles(t *testing.T) {
	// Python
	{
		p, _ := NewLanguageParser(models.Python)
		files := map[string]string{
			"a.py": `X = 1\nprint("a")`,
			"b.py": `def f():\n    Y = 2\n\nprint("b")`,
		}
		snap := snapshotGlobal(p, models.Python, files)
		if !strings.Contains(snap, "a.py:calls=print") {
			t.Errorf("Python snapshot missing global calls: %s", snap)
		}
		if !strings.Contains(snap, "a.py:vars=X") || strings.Contains(snap, "b.py:vars=Y") {
			t.Errorf("Python snapshot variable filter incorrect: %s", snap)
		}
	}

	// JavaScript
	{
		p, _ := NewLanguageParser(models.JavaScript)
		files := map[string]string{
			"a.js": `console.log("a")`,
			"b.js": `function f(){console.log("x")}\nconsole.log("b")`,
		}
		snap := snapshotGlobal(p, models.JavaScript, files)
		if !strings.Contains(snap, "a.js:calls=console.log") || !strings.Contains(snap, "b.js:calls=console.log") {
			t.Errorf("JS snapshot missing global calls: %s", snap)
		}
	}

	// TypeScript
	{
		p, _ := NewLanguageParser(models.TypeScript)
		files := map[string]string{
			"a.ts": `console.log("a")`,
			"b.ts": `function f(){console.log("x")}\nconsole.log("b")`,
		}
		snap := snapshotGlobal(p, models.TypeScript, files)
		if !strings.Contains(snap, "a.ts:calls=console.log") || !strings.Contains(snap, "b.ts:calls=console.log") {
			t.Errorf("TS snapshot missing global calls: %s", snap)
		}
	}

	// Go
	{
		p, _ := NewLanguageParser(models.Go)
		files := map[string]string{
			"a.go": `package a\nimport "fmt"\nvar X = fmt.Sprintf("x")`,
			"b.go": `package b\nimport "fmt"\nfunc main(){fmt.Println("b")}`,
		}
		snap := snapshotGlobal(p, models.Go, files)
		if !strings.Contains(snap, "a.go:calls=fmt.Sprintf") || strings.Contains(snap, "b.go:calls=fmt.Println") {
			t.Errorf("Go snapshot incorrect: %s", snap)
		}
		if !strings.Contains(snap, "a.go:vars=X") {
			t.Errorf("Go snapshot missing var: %s", snap)
		}
	}

	// Java
	{
		p, _ := NewLanguageParser(models.Java)
		files := map[string]string{
			"A.java": `public class A{static{System.out.println("a");}}`,
			"B.java": `public class B{static String X = init(); static String init(){return "x";}}`,
		}
		snap := snapshotGlobal(p, models.Java, files)
		if !strings.Contains(snap, "A.java:calls=println") {
			t.Errorf("Java snapshot missing static initializer call: %s", snap)
		}
		if !strings.Contains(snap, "B.java:vars=X") {
			t.Errorf("Java snapshot missing static field var: %s", snap)
		}
	}
}
