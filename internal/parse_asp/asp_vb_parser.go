package parse_asp

import (
	"regexp"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
)

// ASPVBLanguageParser 经典ASP最小解析（VBScript 函数/调用）
// 中文注释：无可用grammar时的兜底解析
type ASPVBLanguageParser struct{}

var aspStrict = true

func NewASPVBLanguageParser() (*ASPVBLanguageParser, error) { return &ASPVBLanguageParser{}, nil }

func (p *ASPVBLanguageParser) GetLanguage() *treesitter.Language { return nil }

func (p *ASPVBLanguageParser) GetFileExtensions() []string { return []string{".asp"} }

func (p *ASPVBLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	s := string(content)

	// 1. Extract Dependencies (Includes)
	deps := p.analyzeDependentInfos(content)
	deps[string(symodels.DepsLanguage)] = "VBScript"

	// 2. Extract Classes
	classes := parseVBClasses(s)

	// 3. Extract Methods
	methods := parseVBFunctionsAndScope(s)

	// 4. Extract Variables
	allVars := parseVBVariables(s)

	// 5. Extract Calls and Assign to Methods or Global
	var globalCalls []map[string]interface{}
	if aspStrict {
		methods, globalCalls = parseVBCalls(s, methods)
	}

	// 6. Post-processing: Link Methods and Variables to Classes
	var finalMethods []map[string]interface{}
	var finalVars []map[string]interface{}

	// Helper to check if line is in range
	inRange := func(line, start, end int) bool {
		return line >= start && line <= end
	}

	// Process Methods
	for _, method := range methods {
		mStart := method[string(symodels.MethodStart)].(int)
		assignedToClass := false
		for _, cls := range classes {
			cStart := cls[string(symodels.ClassStart)].(int)
			cEnd := cls[string(symodels.ClassEnd)].(int)
			if inRange(mStart, cStart, cEnd) {
				// Add to class
				clsMethods := cls[string(symodels.ClassMethods)].([]map[string]interface{})
				cls[string(symodels.ClassMethods)] = append(clsMethods, method)
				assignedToClass = true
				break
			}
		}
		if !assignedToClass {
			finalMethods = append(finalMethods, method)
		}
	}

	// Process Variables
	for _, v := range allVars {
		vStart := v[string(symodels.VarStart)].(int)
		assigned := false

		// Check if inside any method (Local) -> Ignore for global list
		for _, method := range methods {
			mStart := method[string(symodels.MethodStart)].(int)
			mEnd := method[string(symodels.MethodEnd)].(int)
			if inRange(vStart, mStart, mEnd) {
				assigned = true // It's local
				break
			}
		}
		if assigned {
			continue
		}

		// Check if inside any class (Field)
		for _, cls := range classes {
			cStart := cls[string(symodels.ClassStart)].(int)
			cEnd := cls[string(symodels.ClassEnd)].(int)
			if inRange(vStart, cStart, cEnd) {
				// Add to class properties
				if _, ok := cls[string(symodels.ClassProperties)]; !ok {
					cls[string(symodels.ClassProperties)] = []map[string]interface{}{}
				}
				props := cls[string(symodels.ClassProperties)].([]map[string]interface{})
				cls[string(symodels.ClassProperties)] = append(props, v)
				assigned = true
				break
			}
		}

		if !assigned {
			finalVars = append(finalVars, v)
		}
	}

	// Add global calls to a special global method
	if len(globalCalls) > 0 {
		globalMethod := map[string]interface{}{
			string(symodels.MethodName):          symodels.GlobalCodeName,
			string(symodels.MethodStart):         1,
			string(symodels.MethodEnd):           len(regexp.MustCompile("\r?\n").Split(s, -1)),
			string(symodels.MethodType):          symodels.MethodTypeGlobal,
			string(symodels.MethodCalledMethods): globalCalls,
			string(symodels.MethodModifiers):     []string{string(symodels.ModifierPublic)},
			string(symodels.MethodFullName):      symodels.GlobalCodeName,
		}
		globalMethod[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(globalMethod)
		finalMethods = append(finalMethods, globalMethod)
	}

	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.ASP,
		MethodInfos:   finalMethods,
		ClassInfos:    classes,
		VariableInfos: finalVars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}
