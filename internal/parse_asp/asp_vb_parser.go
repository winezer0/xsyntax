package parse_asp

import (
	"regexp"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

// ASPVBLanguageParser 经典ASP最小解析（VBScript 函数/调用）
// 中文注释：无可用grammar时的兜底解析
type ASPVBLanguageParser struct{}

func NewASPVBLanguageParser() (*ASPVBLanguageParser, error) { return &ASPVBLanguageParser{}, nil }

func (p *ASPVBLanguageParser) GetLanguage() *treesitter.Language { return nil }

func (p *ASPVBLanguageParser) GetFileExtensions() []string {
	return []string{".asp", ".asa", ".inc", ".vb", ".vbs", ".cer"}
}

func (p *ASPVBLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	code := string(content)
	path = utils.NormalizeFilepath(path)

	// 1. Extract Dependencies (Includes)
	deps := analyzeDependentInfos(code)

	// 2. Extract Classes
	classes := parseVBClasses(code, path)

	// 3. Extract Methods
	methods := parseVBFunctionsAndScope(code, path)

	// 4. Extract Variables
	allVars := parseVBVariables(code)

	// 5. Extract Calls and Assign to Methods or Global
	var globalCalls []symodels.CalleeInfo
	methods, globalCalls = parseVBCalls(code, methods)

	// 6. Post-processing: Link Methods and Variables to Classes
	var finalMethods []symodels.MethodInfo
	var finalVars []symodels.VariableInfo

	// Helper to check if line is in range
	inRange := func(line, start, end int) bool {
		return line >= start && line <= end
	}

	// Process Methods
	for _, method := range methods {
		mStart := method.Start
		assignedToClass := false
		for i := range classes {
			cStart := classes[i].Start
			cEnd := classes[i].End
			if inRange(mStart, cStart, cEnd) {
				classes[i].Methods = append(classes[i].Methods, method)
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
		vStart := v.Start
		assigned := false

		// Check if inside any method (Local) -> Ignore for global list
		for _, method := range methods {
			mStart := method.Start
			mEnd := method.End
			if inRange(vStart, mStart, mEnd) {
				assigned = true // It'code local
				break
			}
		}
		if assigned {
			continue
		}

		// Check if inside any class (Field)
		for i := range classes {
			cStart := classes[i].Start
			cEnd := classes[i].End
			if inRange(vStart, cStart, cEnd) {
				prop := symodels.PropertyInfo{
					Name:      v.Name,
					StartLine: v.Start,
					EndLine:   v.End,
					Type:      v.ValueType,
					Modifiers: v.Modifiers,
					Default:   v.Default,
					IsPublic:  v.IsPublic,
					IsStatic:  v.IsStatic,
				}
				classes[i].Properties = append(classes[i].Properties, prop)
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
		globalMethod := symodels.MethodInfo{
			Name:          symodels.GlobalCodeName,
			Start:         1,
			End:           len(regexp.MustCompile("\r?\n").Split(code, -1)),
			MethodType:    string(symodels.MethodTypeGlobal),
			CalledMethods: globalCalls,
			Modifiers:     []symodels.Modifier{symodels.ModifierPublic},
			FullName:      symodels.GlobalCodeName,
		}
		globalMethod.UniqId = langutils.GenMethodID(path, globalMethod.Name, globalMethod.Start)
		finalMethods = append(finalMethods, globalMethod)
	}
	for i := range classes {
		for j := range classes[i].Methods {
			if classes[i].Methods[j].Class == "" && classes[i].Name != "" {
				classes[i].Methods[j].Class = classes[i].Name
			}
			if classes[i].Methods[j].FullName == "" {
				classes[i].Methods[j].FullName = langutils.NormalizeFullName(classes[i].Methods[j].Class, classes[i].Methods[j].Name)
			}
		}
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
