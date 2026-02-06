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
	if deps, ok := result.DependInfos[string(symodels.DepsIncludes)].([]string); !ok || len(deps) == 0 {
		t.Errorf("Expected includes to be captured")
	} else {
		foundHeader := false
		foundConn := false
		for _, dep := range deps {
			if dep == "header.asp" {
				foundHeader = true
			}
			if dep == "/includes/conn.inc" {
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
		if m[string(symodels.MethodName)] == "Calculate" {
			foundCalc = true
			if m[string(symodels.MethodType)] != "function" {
				t.Errorf("Expected Calculate to be function")
			}
			// Verify calls inside Calculate
			calls, _ := m[string(symodels.MethodCalledMethods)].([]map[string]interface{})
			foundInnerLog := false
			for _, c := range calls {
				if c[string(symodels.MethodName)] == "Log" {
					foundInnerLog = true
					break
				}
			}
			if !foundInnerLog {
				t.Errorf("Calculate should call Log")
			}
		}
		if m[string(symodels.MethodName)] == "Log" {
			foundLog = true
			if m[string(symodels.MethodType)] != "sub" {
				t.Errorf("Expected Log to be sub")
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
		if m[string(symodels.MethodName)] == symodels.GlobalCodeName {
			foundGlobal = true
			calls, _ := m[string(symodels.MethodCalledMethods)].([]map[string]interface{})
			foundLogStart := false
			for _, c := range calls {
				if c[string(symodels.CallName)] == "Log" {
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
		if v[string(symodels.VarName)] == "user" {
			foundUser = true
		}
	}
	if !foundUser {
		t.Errorf("Global variable user not found")
	}
}
