package parse_js

import (
	"fmt"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	"github.com/winezer0/xsyntax/internal/langutils"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

type JavaScriptLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
}

func NewJavaScriptLanguageParser() (*JavaScriptLanguageParser, error) {
	lang := treesitter.NewLanguage(treesitterjs.Language())
	// Use our enhanced query from the queries package
	q, err := treesitter.NewQuery(lang, queries.JSQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.JSQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile JS queries: %v", err)
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.JSGlobalCalls)
	if err != nil {
		return nil, fmt.Errorf("failed to compile JS global call queries: %v", err)
	}
	return &JavaScriptLanguageParser{language: lang, query: q, globalQ: gq}, nil
}

func (p *JavaScriptLanguageParser) GetLanguage() *treesitter.Language { return p.language }
func (p *JavaScriptLanguageParser) GetFileExtensions() []string {
	return []string{".js", ".jsx", ".mjs", ".cjs"}
}

func (p *JavaScriptLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse: %s", path)
	}
	defer tree.Close()
	root := tree.RootNode()

	deps := p.AnalyzeDependentInfos(root, content)
	
	// Analyze methods and calls together to ensure proper nesting
	methods, calls := p.analyzeMethodsAndCalls(root, content)
	
	// Link calls to methods
	p.linkCallsToMethods(methods, calls)
	
	// Identify global calls (calls not inside any method)
	globalCalls := p.identifyGlobalCalls(root, methods, calls, content)
	if globalCalls != nil {
		methods = append(methods, globalCalls)
	}

	langutils.RewriteMethodIDs(path, methods)
	
	classes := p.AnalyzeClassInfos(root, content, deps)
    // Link methods to classes
    p.linkMethodsToClasses(classes, methods)

	vars := p.AnalyzeVariableInfos(root, content, deps)

	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.JavaScript,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   deps,
	}
	return parsedInfo, nil
}

// Internal struct to hold call info before assignment
type tempCallInfo struct {
	Data  map[string]interface{}
	Start int
	End   int
}

// analyzeMethodsAndCalls collects all methods and calls in one pass (or using the same query)
func (p *JavaScriptLanguageParser) analyzeMethodsAndCalls(root *treesitter.Node, src []byte) ([]map[string]interface{}, []tempCallInfo) {
	var methods []map[string]interface{}
	var calls []tempCallInfo

	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)

	for match := m.Next(); match != nil; match = m.Next() {
		var methodDef *treesitter.Node
        var callNode *treesitter.Node
		var methodName string
		var paramsNode *treesitter.Node
        var callName string

		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "function.def" || name == "method.def" {
				methodDef = &c.Node
			} else if name == "function.name" || name == "method.name" || name == "class.name" {
				methodName = langutils.GetNodeText(&c.Node, src)
			} else if name == "function.params" {
				paramsNode = &c.Node
			} else if name == "call.expression" {
                callNode = &c.Node
            } else if name == "call.name" {
                callName = langutils.GetNodeText(&c.Node, src)
            }
		}

		if methodDef != nil {
			info := map[string]interface{}{}
			start := int(methodDef.StartPosition().Row) + 1
			end := int(methodDef.EndPosition().Row) + 1
			
			if methodName == "" {
                // Try to find name in parent for arrow functions assigned to variables? 
                // Or just name it anonymous
                if methodDef.Kind() == "arrow_function" {
                    methodName = "anonymous_arrow"
                } else {
				    methodName = "anonymous"
                }
			}

			info[string(symodels.MethodName)] = methodName
			info[string(symodels.MethodStart)] = start
			info[string(symodels.MethodEnd)] = end
            
            // Extract parameters
            if paramsNode != nil {
                params := p.extractParams(paramsNode, src)
                info[string(symodels.MethodParams)] = params
            }

            // Generate ID
			info[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(info)
            
            // Check modifiers
            modifiers := p.extractModifiers(methodDef, src)
            if len(modifiers) > 0 {
                info[string(symodels.MethodModifiers)] = modifiers
            }

			methods = append(methods, info)
		}
        
        if callNode != nil {
             recv, fname, kind := langutils.NormalizeCallName(callName, symodels.JavaScript)
             c := map[string]interface{}{
                 string(symodels.CallName):     callName,
                 string(symodels.CallFuncName): fname,
                 string(symodels.CallReceiver): recv,
                 string(symodels.CallKindKey):  kind,
                 string(symodels.CallStart):    int(callNode.StartPosition().Row) + 1,
                 string(symodels.CallEnd):      int(callNode.EndPosition().Row) + 1,
             }
             calls = append(calls, tempCallInfo{
                 Data:  c,
                 Start: int(callNode.StartPosition().Row) + 1,
                 End:   int(callNode.EndPosition().Row) + 1,
             })
        }
	}
	return methods, calls
}

func (p *JavaScriptLanguageParser) linkCallsToMethods(methods []map[string]interface{}, calls []tempCallInfo) {
    // Sort methods by start position to help with nesting checks? 
    // They usually come sorted.
    // For each call, find the best matching method.
    // Since methods can be nested, we want the *smallest* range that contains the call.
    // Smallest range usually means the one with the latest Start position that is <= call.Start
    
    for _, call := range calls {
        var bestMethod map[string]interface{}
        var maxStart int = -1
        
        for _, method := range methods {
            mStart := method[string(symodels.MethodStart)].(int)
            mEnd := method[string(symodels.MethodEnd)].(int)
            
            if mStart <= call.Start && mEnd >= call.End {
                if mStart > maxStart {
                    maxStart = mStart
                    bestMethod = method
                }
            }
        }
        
        if bestMethod != nil {
            arr, _ := bestMethod[string(symodels.MethodCalled)].([]map[string]interface{})
            arr = append(arr, call.Data)
            bestMethod[string(symodels.MethodCalled)] = arr
        }
    }
}

func (p *JavaScriptLanguageParser) identifyGlobalCalls(root *treesitter.Node, methods []map[string]interface{}, calls []tempCallInfo, src []byte) map[string]interface{} {
    // Identify calls that were NOT assigned to any method
    var globalCallList []map[string]interface{}
    
    for _, call := range calls {
        assigned := false
        for _, method := range methods {
             mStart := method[string(symodels.MethodStart)].(int)
             mEnd := method[string(symodels.MethodEnd)].(int)
             if mStart <= call.Start && mEnd >= call.End {
                 assigned = true
                 break
             }
        }
        if !assigned {
            globalCallList = append(globalCallList, call.Data)
        }
    }
    
    if len(globalCallList) == 0 {
        return nil
    }

    methodInfo := make(map[string]interface{})
	methodInfo[string(symodels.MethodName)] = symodels.GlobalCodeName
	methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeGlobal)
	methodInfo[string(symodels.MethodCalled)] = globalCallList
	methodInfo[string(symodels.MethodStart)] = 1
	methodInfo[string(symodels.MethodEnd)] = int(root.EndPosition().Row) + 1
	methodInfo[string(symodels.MethodUniqID)] = fmt.Sprintf("global_code_%d", len(globalCallList))
	methodInfo[string(symodels.MethodVisibility)] = string(symodels.ModifierPublic)
	methodInfo[string(symodels.BlockTypeKey)] = string(symodels.BlockTypeTopLevel)
    
    return methodInfo
}

func (p *JavaScriptLanguageParser) extractParams(paramsNode *treesitter.Node, src []byte) []map[string]interface{} {
    var params []map[string]interface{}
    count := int(paramsNode.ChildCount())
    for i := 0; i < count; i++ {
        child := paramsNode.Child(uint(i))
        text := langutils.GetNodeText(child, src)
        if text == "(" || text == ")" || text == "," {
            continue
        }
        // Handle identifiers, default values, destructuring
        paramInfo := map[string]interface{}{
            string(symodels.ParamName): text,
            string(symodels.ParamIndex): i,
        }
        params = append(params, paramInfo)
    }
    return params
}

func (p *JavaScriptLanguageParser) extractModifiers(node *treesitter.Node, src []byte) []string {
    var modifiers []string
    // Look at children for "static", "async"
    count := int(node.ChildCount())
    for i := 0; i < count; i++ {
		child := node.Child(uint(i))
		text := langutils.GetNodeText(child, src)
		if text == "static" || text == string(symodels.ModifierAsync) || text == string(symodels.ModifierGet) || text == string(symodels.ModifierSet) {
			modifiers = append(modifiers, text)
		}
	}
    return modifiers
}


// Implement required interface methods by delegating or using simplified logic 
// (since we did the heavy lifting in ParseContent)

func (p *JavaScriptLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
    // This is called by ParseContent, but we overrode the logic in ParseContent.
    // However, if called externally, we should provide the logic.
    methods, calls := p.analyzeMethodsAndCalls(root, src)
    p.linkCallsToMethods(methods, calls)
    return methods
}

func (p *JavaScriptLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		info := map[string]interface{}{}
		var def *treesitter.Node
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "class.def" {
				def = &c.Node
				info[string(symodels.ClassStart)] = int(c.Node.StartPosition().Row) + 1
				info[string(symodels.ClassEnd)] = int(c.Node.EndPosition().Row) + 1
			} else if name == "class.name" {
				info[string(symodels.ClassName)] = langutils.GetNodeText(&c.Node, src)
			}
		}
		if def != nil {
			info[string(symodels.ClassUniqID)] = langutils.GenerateClassID(info)
			res = append(res, info)
		}
	}
	return res
}

func (p *JavaScriptLanguageParser) linkMethodsToClasses(classes []map[string]interface{}, methods []map[string]interface{}) {
    for _, method := range methods {
        mStart := method[string(symodels.MethodStart)].(int)
        
        var bestClass map[string]interface{}
        var maxStart int = -1
        
        for _, class := range classes {
            cStart := class[string(symodels.ClassStart)].(int)
            cEnd := class[string(symodels.ClassEnd)].(int)
            
            if cStart <= mStart && cEnd >= mStart { // Method starts inside class
                 if cStart > maxStart {
                     maxStart = cStart
                     bestClass = class
                 }
            }
        }
        
        if bestClass != nil {
             // Add method to class
             arr, _ := bestClass[string(symodels.ClassMethods)].([]map[string]interface{})
             arr = append(arr, method) // Or just the name/ID? Usually full info or summary.
             bestClass[string(symodels.ClassMethods)] = arr
             
             // Add class info to method
             method[string(symodels.MethodClass)] = bestClass[string(symodels.ClassName)]
        }
    }
}


func (p *JavaScriptLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
	var res []map[string]interface{}
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	
    // Improved query for variables including destructuring and class fields (public/private)
	q, err := treesitter.NewQuery(p.language, `
        (variable_declaration (variable_declarator name: (identifier) @name) @decl)
        (lexical_declaration (variable_declarator name: (identifier) @name) @decl)
        (field_definition property: (property_identifier) @name) @decl
        (public_field_definition property: (property_identifier) @name) @decl
    `)
	if err != nil {
		return nil
	}
	defer q.Close()
	m := cur.Matches(q, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		var nameNode *treesitter.Node
		var declNode *treesitter.Node
		for _, c := range match.Captures {
			cname := q.CaptureNames()[c.Index]
			if cname == "name" {
				n := c.Node
				nameNode = &n
			}
			if cname == "decl" {
				n := c.Node
				declNode = &n
			}
		}
		if declNode != nil {
			s := declNode.StartPosition()
			e := declNode.EndPosition()
			info := map[string]interface{}{}
			if nameNode != nil {
				info[string(symodels.VarName)] = langutils.GetNodeText(nameNode, src)
			}
			info[string(symodels.VarNameType)] = declNode.Kind()
			info[string(symodels.VarStart)] = int(s.Row) + 1
			info[string(symodels.VarEnd)] = int(e.Row) + 1
			res = append(res, info)
		}
	}
	return res
}

func (p *JavaScriptLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	cur := treesitter.NewQueryCursor()
	defer cur.Close()
	var imports []string
	m := cur.Matches(p.query, root, src)
	for match := m.Next(); match != nil; match = m.Next() {
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			if name == "import.def" || name == "import.path" {
				imports = append(imports, langutils.GetNodeText(&c.Node, src))
			}
		}
	}
	deps["imports"] = langutils.CleanImports(imports)
	return deps
}

// AnalyzeGlobalCodeCalls 分析全局代码调用 (Keep for interface compliance, but logic is mostly handled in ParseContent)
func (p *JavaScriptLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
    // We can just reuse our analyzeMethodsAndCalls + identifyGlobalCalls logic
    // But since this method is exposed via interface, we should implement it fully if called standalone.
    // However, ParseContent calls it *after* AnalyzeMethodInfos.
    // In our new ParseContent, we already handle it. 
    // If we return nil here, the old logic in ParseContent (if we hadn't changed it) would do nothing.
    // But we changed ParseContent to call identifyGlobalCalls directly.
    // So this method is mainly for external callers or interface compliance.
    
    // For now, let's implement a standalone version using the same logic for consistency
    methods, calls := p.analyzeMethodsAndCalls(rootNode, sourceCode)
    return p.identifyGlobalCalls(rootNode, methods, calls, sourceCode)
}

func (p *JavaScriptLanguageParser) isInsideFunctionOrClass(node *treesitter.Node) bool {
    // Deprecated in favor of range checks
	curr := node.Parent()
	for curr != nil {
		t := curr.Kind()
		if t == "function_declaration" ||
			t == "method_definition" ||
			t == "class_declaration" ||
			t == "arrow_function" ||
			t == "function_expression" {
			return true
		}
		curr = curr.Parent()
	}
	return false
}
