package parse_asp

import (
	"testing"
)

func TestASPFeatures(t *testing.T) {
	src := []byte(`
<!-- #include file="header.asp" -->
<!-- #include virtual="/includes/conn.inc" -->

<%
' Variable Declaration
Dim user, age
user = "Admin"

' Function Definition
Function Calculate(a, b)
    Dim result
    result = a + b
    Log("Calculation done")
    Calculate = result
End Function

' Subroutine Definition
Sub Log(msg)
    Response.Write(msg)
End Sub

' Global Scope Call
Log("Starting")
Dim val
val = Calculate(10, 20)
%>

<html>
<body>
    Welcome <%= user %>
</body>
</html>
`)

	p, err := NewASPVBLanguageParser()
	if err != nil {
		t.Fatalf("failed to create parser: %v", err)
	}
	result, err := p.ParseContent("test.asp", src)
	if err != nil {
		t.Fatalf("ParseContent failed: %v", err)
	}

	// 1. Verify Includes
	if deps, ok := result.DependInfos["includes"].([]string); !ok || len(deps) == 0 {
		t.Errorf("Expected includes to be captured")
	} else {
		foundHeader := false
		foundConn := false
		for _, dep := range deps {
			if dep == "header.asp" { foundHeader = true }
			if dep == "/includes/conn.inc" { foundConn = true }
		}
		if !foundHeader { t.Errorf("header.asp not found in includes") }
		if !foundConn { t.Errorf("/includes/conn.inc not found in includes") }
	}

	// 2. Verify Methods (Function & Sub)
	foundCalc := false
	foundLog := false
	for _, m := range result.MethodInfos {
		if m["name"] == "Calculate" {
			foundCalc = true
			if m["method_type"] != "function" {
				t.Errorf("Expected Calculate to be function")
			}
			// Verify calls inside Calculate
			calls, _ := m["called_methods"].([]map[string]interface{})
			foundInnerLog := false
			for _, c := range calls {
				if c["name"] == "Log" {
					foundInnerLog = true
					break
				}
			}
			if !foundInnerLog {
				t.Errorf("Calculate should call Log")
			}
		}
		if m["name"] == "Log" {
			foundLog = true
			if m["method_type"] != "sub" {
				t.Errorf("Expected Log to be sub")
			}
		}
	}
	if !foundCalc { t.Errorf("Function Calculate not found") }
	if !foundLog { t.Errorf("Sub Log not found") }

	// 3. Verify Global Calls
	// Current implementation puts everything in methods, but we might want a GLOBAL_CODE container
	// or check if global calls are captured at all.
	// The original implementation attached calls to the "last method", which is buggy for global calls before/after methods.
	// We should optimize to handle global calls correctly.
	
	// 4. Verify Variables
	// Not implemented in original, but good to have
}
