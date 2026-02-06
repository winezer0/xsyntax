package parse_asp

import (
	"testing"

	"github.com/winezer0/xsyntax/symodels"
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
	if len(result.DependInfos) == 0 {
		t.Errorf("Expected includes to be captured")
	} else {
		foundHeader := false
		foundConn := false
		for _, dep := range result.DependInfos {
			if dep.Type != "include" {
				continue
			}
			if dep.Identifier == "header.asp" {
				foundHeader = true
			}
			if dep.Identifier == "/includes/conn.inc" {
				foundConn = true
			}
		}
		if !foundHeader {
			t.Errorf("header.asp not found in includes")
		}
		if !foundConn {
			t.Errorf("/includes/conn.inc not found in includes")
		}
	}

	// 2. Verify Methods (Function & Sub)
	foundCalc := false
	foundLog := false
	for _, m := range result.MethodInfos {
		if m.Name == "Calculate" {
			foundCalc = true
			if m.MethodType != "function" {
				t.Errorf("Expected Calculate to be function")
			}
			// Verify calls inside Calculate
			foundInnerLog := false
			for _, c := range m.CalledMethods {
				if c.Name == "Log" {
					foundInnerLog = true
					break
				}
			}
			if !foundInnerLog {
				t.Errorf("Calculate should call Log")
			}
		}
		if m.Name == "Log" {
			foundLog = true
			if m.MethodType != "sub" {
				t.Errorf("Expected Log to be sub")
			}
			writeCount := 0
			selfCall := false
			for _, c := range m.CalledMethods {
				if c.Name == "Log" {
					selfCall = true
				}
				if c.Name == "Write" && c.Receiver == "Response" {
					writeCount++
				}
			}
			if selfCall {
				t.Errorf("Log should not call itself")
			}
			if writeCount != 1 {
				t.Errorf("Expected Response.Write to be called once in Log, got %d", writeCount)
			}
		}
	}
	if !foundCalc {
		t.Errorf("Function Calculate not found")
	}
	if !foundLog {
		t.Errorf("Sub Log not found")
	}

	// 3. Verify Global Calls
	// We expect a GLOBAL_CODE method now
	foundGlobal := false
	for _, m := range result.MethodInfos {
		if m.Name == symodels.GlobalCodeName {
			foundGlobal = true
			foundLogStart := false
			for _, c := range m.CalledMethods {
				if c.Name == "Log" {
					foundLogStart = true
					break
				}
			}
			if !foundLogStart {
				t.Errorf("Global call Log not found in GLOBAL_CODE")
			}
			break
		}
	}
	if !foundGlobal {
		// Note: Depending on implementation, global calls might be attached to last method or separate.
		// Our new implementation adds GLOBAL_CODE.
		t.Errorf("Expected GLOBAL_CODE method for global calls")
	}

	// 4. Verify Variables
	// We expect 'user', 'age', 'val' to be found as global variables
	foundUser := false
	for _, v := range result.VariableInfos {
		if v.Name == "user" {
			foundUser = true
		}
	}
	if !foundUser {
		t.Errorf("Global variable user not found")
	}
}
