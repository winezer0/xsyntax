package parse_csharp

import (
	"fmt"
	"github.com/winezer0/xsyntax/internal/langutils"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesittercsharp "github.com/tree-sitter/tree-sitter-c_sharp/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

// CSharpLanguageParser C#语言解析器
type CSharpLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
}

// NewCSharpLanguageParser 创建C#语言解析器
func NewCSharpLanguageParser() (*CSharpLanguageParser, error) {
	lang := treesitter.NewLanguage(treesittercsharp.Language())
	q, err := treesitter.NewQuery(lang, queries.CSharpQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.CSharpQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile C# queries: %v", err)
		}
	}
	return &CSharpLanguageParser{
		language: lang,
		query:    q,
	}, nil
}

func (p *CSharpLanguageParser) GetLanguage() *treesitter.Language {
	return p.language
}

func (p *CSharpLanguageParser) GetFileExtensions() []string {
	return []string{".cs"}
}

// ParseContent 解析文件
func (p *CSharpLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse C# file: %s", path)
	}
	defer tree.Close()

	rootNode := tree.RootNode()

	deps := p.AnalyzeDependentInfos(rootNode, content)

	// Single pass analysis
	methods, classes, calls, vars := p.analyzeAll(rootNode, content)

	// Link calls
	p.linkCallsToMethods(methods, calls)

	// Link methods to classes
	p.linkMethodsToClasses(classes, methods)

	// Identify global/top-level calls
	if globalCalls := p.identifyGlobalCalls(rootNode, methods, calls, content); globalCalls != nil {
		methods = append(methods, globalCalls)
	}

	langutils.RewriteMethodIDs(path, methods)

	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.CSharp,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}

	return parsedInfo, nil
}

type tempCallInfo struct {
	Data  map[string]interface{}
	Start int
	End   int
}

func (p *CSharpLanguageParser) analyzeAll(root *treesitter.Node, src []byte) ([]map[string]interface{}, []map[string]interface{}, []tempCallInfo, []map[string]interface{}) {
	var methods []map[string]interface{}
	var classes []map[string]interface{}
	var calls []tempCallInfo
	var vars []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		// Initialize temporary holders for potential captures
		var methodInfo map[string]interface{}
		var classInfo map[string]interface{}
		var varInfo map[string]interface{}
		
		// Method param tracking
		var pNames []string
		var pTypes []string
		var methodDefNode *treesitter.Node

		// Class tracking
		var classDefNode *treesitter.Node

		// Var tracking
		var varDefNode *treesitter.Node

		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			node := capture.Node

			switch cname {
			// --- Methods ---
			case "method.def":
				if methodInfo == nil { methodInfo = make(map[string]interface{}) }
				methodDefNode = &node
				methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeGeneral)
			case "constructor.def":
				if methodInfo == nil { methodInfo = make(map[string]interface{}) }
				methodDefNode = &node
				methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeConstruct)
			case "method.name", "constructor.name":
				if methodInfo == nil { methodInfo = make(map[string]interface{}) }
				methodInfo[string(symodels.MethodName)] = langutils.GetNodeText(&node, src)
			case "param.name":
				pNames = append(pNames, langutils.GetNodeText(&node, src))
			case "param.type":
				pTypes = append(pTypes, langutils.GetNodeText(&node, src))

			// --- Classes ---
			case "class.def", "interface.def", "struct.def", "enum.def":
				if classInfo == nil { classInfo = make(map[string]interface{}) }
				classDefNode = &node
				classInfo["type"] = cname
			case "class.name", "interface.name", "struct.name", "enum.name":
				if classInfo == nil { classInfo = make(map[string]interface{}) }
				classInfo[string(symodels.ClassName)] = langutils.GetNodeText(&node, src)

			// --- Variables (Fields/Properties) ---
			case "field.def", "property.def":
				if varInfo == nil { varInfo = make(map[string]interface{}) }
				varDefNode = &node
				if cname == "field.def" {
					varInfo[string(symodels.VarCategory)] = string(symodels.VarCategoryField)
				} else {
					varInfo[string(symodels.VarCategory)] = string(symodels.VarCategoryProperty)
				}
			case "field.name", "property.name":
				if varInfo == nil { varInfo = make(map[string]interface{}) }
				varInfo[string(symodels.VarName)] = langutils.GetNodeText(&node, src)
			case "field.type", "property.type":
				if varInfo == nil { varInfo = make(map[string]interface{}) }
				varInfo[string(symodels.VarType)] = langutils.GetNodeText(&node, src)

			// --- Calls ---
			case "call.name":
				callName := langutils.GetNodeText(&node, src)
				// Determine start/end from the invocation_expression if possible, or just the name node
				// The query usually captures the identifier as call.name. 
				// We might want the parent invocation_expression for the full range, but the name range is often sufficient for line info.
				// However, for strict containment checks, the full expression range is better.
				// But our query captures 'name'. Let's use the name node for now.
				start := int(node.StartPosition().Row) + 1
				end := int(node.EndPosition().Row) + 1
				
				callData := map[string]interface{}{
					string(symodels.CallName):  callName,
					string(symodels.CallStart): start,
					string(symodels.CallEnd):   end,
				}
				calls = append(calls, tempCallInfo{Data: callData, Start: start, End: end})
			}
		}

		// Process collected Method Info
		if methodDefNode != nil && methodInfo != nil {
			s := methodDefNode.StartPosition()
			e := methodDefNode.EndPosition()
			methodInfo[string(symodels.MethodStart)] = int(s.Row) + 1
			methodInfo[string(symodels.MethodEnd)] = int(e.Row) + 1
			
			if ret := langutils.GetChildByFieldName(methodDefNode, "type"); ret != nil {
				methodInfo[string(symodels.MethodReturns)] = langutils.GetNodeText(ret, src)
			}
			
			if len(pNames) > 0 || len(pTypes) > 0 {
				max := len(pNames)
				if len(pTypes) > max { max = len(pTypes) }
				var params []map[string]interface{}
				for i := 0; i < max; i++ {
					var nval, tval string
					if i < len(pNames) { nval = pNames[i] }
					if i < len(pTypes) { tval = pTypes[i] }
					params = append(params, map[string]interface{}{
						string(symodels.ParamName): nval, 
						string(symodels.ParamType): tval,
					})
				}
				methodInfo[string(symodels.MethodParams)] = params
			}
			// Calls will be linked later
			methodInfo[string(symodels.MethodCalled)] = []map[string]interface{}{}
			methodInfo[string(symodels.MethodUniqID)] = generateCSharpMethodID(methodInfo)
			methods = append(methods, methodInfo)
		}

		// Process collected Class Info
		if classDefNode != nil && classInfo != nil {
			s := classDefNode.StartPosition()
			e := classDefNode.EndPosition()
			classInfo["start_line"] = int(s.Row) + 1
			classInfo["end_line"] = int(e.Row) + 1
			classes = append(classes, classInfo)
		}

		// Process collected Var Info
		if varDefNode != nil && varInfo != nil {
			s := varDefNode.StartPosition()
			e := varDefNode.EndPosition()
			varInfo[string(symodels.VarStart)] = int(s.Row) + 1
			varInfo[string(symodels.VarEnd)] = int(e.Row) + 1
			vars = append(vars, varInfo)
		}
	}

	return methods, classes, calls, vars
}

func (p *CSharpLanguageParser) linkCallsToMethods(methods []map[string]interface{}, calls []tempCallInfo) {
	for _, call := range calls {
		assigned := false
		// Find the smallest method range containing this call
		var bestMethod map[string]interface{}
		var minLen int = -1

		for _, method := range methods {
			mStart := method[string(symodels.MethodStart)].(int)
			mEnd := method[string(symodels.MethodEnd)].(int)
			
			if call.Start >= mStart && call.End <= mEnd {
				l := mEnd - mStart
				if minLen == -1 || l < minLen {
					minLen = l
					bestMethod = method
				}
			}
		}

		if bestMethod != nil {
			existingCalls := bestMethod[string(symodels.MethodCalled)].([]map[string]interface{})
			bestMethod[string(symodels.MethodCalled)] = append(existingCalls, call.Data)
			assigned = true
		}
		
		// If not assigned to any method, it might be a global/top-level call
		if !assigned {
			// We can mark it as global in the call data, or just leave it for identifyGlobalCalls to pick up
			call.Data[string(symodels.CallIsGlobal)] = true
		}
	}
}

func (p *CSharpLanguageParser) linkMethodsToClasses(classes []map[string]interface{}, methods []map[string]interface{}) {
	for _, method := range methods {
		mStart := method[string(symodels.MethodStart)].(int)
		mEnd := method[string(symodels.MethodEnd)].(int)
		
		var bestClass map[string]interface{}
		var minLen int = -1

		for _, class := range classes {
			cStart := class["start_line"].(int)
			cEnd := class["end_line"].(int)
			
			if mStart >= cStart && mEnd <= cEnd {
				l := cEnd - cStart
				if minLen == -1 || l < minLen {
					minLen = l
					bestClass = class
				}
			}
		}

		if bestClass != nil {
			if className, ok := bestClass[string(symodels.ClassName)].(string); ok {
				method["struct_name"] = className // Use struct_name for class name compatibility
			}
		}
	}
}

func (p *CSharpLanguageParser) identifyGlobalCalls(root *treesitter.Node, methods []map[string]interface{}, calls []tempCallInfo, src []byte) map[string]interface{} {
	var globalCalls []map[string]interface{}
	
	// Collect calls that were marked as global or not assigned to any method
	// Actually, linkCallsToMethods already handled assignment. 
	// We can iterate calls again or rely on the "is_global" flag if we set it.
	// But since we didn't persist the "is_global" flag into a list accessible here easily (unless we pass calls),
	// we can just check containment again or assume unassigned ones are global.
	// A simpler way: Iterate calls, if not contained in any method, it's global.
	
	for _, call := range calls {
		isContained := false
		for _, method := range methods {
			mStart := method[string(symodels.MethodStart)].(int)
			mEnd := method[string(symodels.MethodEnd)].(int)
			if call.Start >= mStart && call.End <= mEnd {
				isContained = true
				break
			}
		}
		if !isContained {
			globalCalls = append(globalCalls, call.Data)
		}
	}

	if len(globalCalls) > 0 {
		return map[string]interface{}{
			string(symodels.MethodName):   "GLOBAL_CODE",
			string(symodels.MethodType):   "global_code",
			string(symodels.MethodStart):  1,
			string(symodels.MethodEnd):    int(root.EndPosition().Row) + 1,
			string(symodels.MethodCalled): globalCalls,
		}
	}
	return nil
}

// Remove old AnalyzeMethodInfos, analyzeCalls, AnalyzeClassInfos, AnalyzeVariableInfos, AnalyzeGlobalCodeCalls
// Or keep them as deprecated/unused if needed, but better to replace.
// Since I'm using SearchReplace, I should replace the whole block.



// generateCSharpMethodID 生成方法唯一ID
func generateCSharpMethodID(methodInfo map[string]interface{}) string {
	name, _ := methodInfo[string(symodels.MethodName)].(string)
	start, _ := methodInfo[string(symodels.MethodStart)].(int)
	return fmt.Sprintf("method_%s_%d", name, start)
}

func (p *CSharpLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
    m, _, c, _ := p.analyzeAll(root, src)
    p.linkCallsToMethods(m, c)
    return m
}

func (p *CSharpLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
    _, c, _, _ := p.analyzeAll(root, src)
    return c
}

func (p *CSharpLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
    _, _, _, v := p.analyzeAll(root, src)
    return v
}

func (p *CSharpLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
     m, _, c, _ := p.analyzeAll(rootNode, sourceCode)
     return p.identifyGlobalCalls(rootNode, m, c, sourceCode)
}
