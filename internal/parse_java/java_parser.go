package parse_java

import (
	"fmt"

	"github.com/winezer0/xsyntax/internal/langutils"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterjava "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/logging"
)

// JavaLanguageParser Java语言解析器
type JavaLanguageParser struct {
	language      *treesitter.Language
	query         *treesitter.Query
	globalBlocksQ *treesitter.Query
	globalCallsQ  *treesitter.Query
}

// NewJavaLanguageParser 创建Java语言解析器
func NewJavaLanguageParser() (*JavaLanguageParser, error) {
	language := treesitter.NewLanguage(treesitterjava.Language())
	q, err := treesitter.NewQuery(language, queries.JavaQueryStrict)
	if err != nil {
		logging.Warnf("Failed to compile JavaQueryStrict: %v", err)
		q, err = treesitter.NewQuery(language, queries.JavaQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile Java queries: %v", err)
		}
	}
	gbq, err := treesitter.NewQuery(language, queries.JavaGlobalBlocks)
	if err != nil {
		return nil, fmt.Errorf("failed to compile Java global blocks queries: %v", err)
	}
	gcq, err := treesitter.NewQuery(language, queries.JavaGlobalCalls)
	if err != nil {
		return nil, fmt.Errorf("failed to compile Java global calls queries: %v", err)
	}
	return &JavaLanguageParser{
		language:      language,
		query:         q,
		globalBlocksQ: gbq,
		globalCallsQ:  gcq,
	}, nil
}

// GetLanguage 获取语言对象
func (p *JavaLanguageParser) GetLanguage() *treesitter.Language {
	return p.language
}

// GetFileExtensions 获取文件扩展名列表
func (p *JavaLanguageParser) GetFileExtensions() []string {
	return []string{".java"}
}

// ParseContent 解析文件
func (p *JavaLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	// 创建解析器
	parser := treesitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(p.language)

	// 解析代码
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, nil
	}
	defer tree.Close()

	rootNode := tree.RootNode()

	// 分析依赖信息
	dependentInfos := p.AnalyzeDependentInfos(rootNode, content)

	// 统一分析方法、类、变量、调用
	methods, classes, calls, vars := p.analyzeAll(rootNode, content, dependentInfos)

	// 关联调用到方法
	p.linkCallsToMethods(methods, calls)

	// 关联方法到类
	p.linkMethodsToClasses(classes, methods)
    
    // 识别全局调用 (Field initializers, static blocks outside methods)
    globalCalls := p.identifyGlobalCalls(rootNode, methods, calls, content)
	if globalCalls != nil {
		methods = append(methods, globalCalls)
	}

    // 重写ID
	langutils.RewriteMethodIDs(path, methods)

	// 返回解析结果
	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.Java,
		MethodInfos:   methods,
		ClassInfos:    classes,
		VariableInfos: vars,
		DependInfos:   dependentInfos,
	}

	return parsedInfo, nil
}

// Temp struct for call linking
type tempCallInfo struct {
	Data  map[string]interface{}
	Start int
	End   int
}

func (p *JavaLanguageParser) analyzeAll(root *treesitter.Node, src []byte, deps map[string]interface{}) ([]map[string]interface{}, []map[string]interface{}, []tempCallInfo, []map[string]interface{}) {
	var methods []map[string]interface{}
	var classes []map[string]interface{}
	var calls []tempCallInfo
	var vars []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, root, src)

	for match := matches.Next(); match != nil; match = matches.Next() {
		// Prepare capture map for this match
		captures := make(map[string]*treesitter.Node)
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			n := c.Node
			captures[name] = &n
		}

		// Check for Method
		if node, ok := captures["method.def"]; ok {
			methods = append(methods, p.extractMethod(node, src, captures, false))
		} else if node, ok := captures["constructor.def"]; ok {
			methods = append(methods, p.extractMethod(node, src, captures, true))
		}

		// Check for Class/Interface/Enum
		if node, ok := captures["class.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures, "class", deps))
		} else if node, ok := captures["interface.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures, "interface", deps))
		} else if node, ok := captures["enum.def"]; ok {
			classes = append(classes, p.extractClass(node, src, captures, "enum", deps))
		}

		// Check for Calls
		if node, ok := captures["call.name"]; ok {
            // Check if it's explicitly explicitly captured as call.name
            // Wait, for method_invocation, name is the identifier. 
            // We need the full call expression for range usually, but here we got the name node.
            // Let's get the parent for range? Or is call.name node enough?
            // Usually we want the call expression range.
            // In query: (method_invocation name: (identifier) @call.name)
            // The @call.name is on the identifier.
            // But we can get parent method_invocation.
            callExpr := node.Parent() // method_invocation
            if callExpr == nil {
                callExpr = node
            }
            
			nm := langutils.GetNodeText(node, src)
			recv, fname, kind := langutils.NormalizeCallName(nm, symodels.Java)
			
            c := map[string]interface{}{
				string(symodels.CallName):     nm,
				string(symodels.CallFuncName): fname,
				string(symodels.CallReceiver): recv,
				string(symodels.CallKindKey):  kind,
				string(symodels.CallStart):    int(callExpr.StartPosition().Row) + 1,
				string(symodels.CallEnd):      int(callExpr.EndPosition().Row) + 1,
			}
			calls = append(calls, tempCallInfo{
				Data:  c,
				Start: int(callExpr.StartPosition().Row) + 1,
				End:   int(callExpr.EndPosition().Row) + 1,
			})
		} else if node, ok := captures["call.explicit"]; ok {
            // Explicit constructor invocation (this/super)
            // Node is explicit_constructor_invocation
            // Get text "this" or "super" from children
            name := "this" // Default
            for i := 0; i < int(node.ChildCount()); i++ {
                child := node.Child(uint(i))
                txt := langutils.GetNodeText(child, src)
                if txt == "this" || txt == "super" {
                    name = txt
                    break
                }
            }
            
            c := map[string]interface{}{
				string(symodels.CallName):     name,
				string(symodels.CallFuncName): name,
				string(symodels.CallReceiver): "",
				string(symodels.CallKindKey):  "constructor",
				string(symodels.CallStart):    int(node.StartPosition().Row) + 1,
				string(symodels.CallEnd):      int(node.EndPosition().Row) + 1,
			}
            calls = append(calls, tempCallInfo{
				Data:  c,
				Start: int(node.StartPosition().Row) + 1,
				End:   int(node.EndPosition().Row) + 1,
			})
        }

		// Check for Variables
		if node, ok := captures["field.def"]; ok {
			vars = append(vars, p.extractVar(node, src, captures, string(symodels.VarCategoryField)))
		} else if node, ok := captures["local.def"]; ok {
			vars = append(vars, p.extractVar(node, src, captures, string(symodels.VarCategoryLocal)))
		}
	}

	return methods, classes, calls, vars
}

func (p *JavaLanguageParser) extractMethod(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, isConstructor bool) map[string]interface{} {
	methodInfo := make(map[string]interface{})
    
    // Name
    if nameNode, ok := captures["method.name"]; ok {
        methodInfo[string(symodels.MethodName)] = langutils.GetNodeText(nameNode, src)
    } else if nameNode, ok := captures["constructor.name"]; ok {
        methodInfo[string(symodels.MethodName)] = langutils.GetNodeText(nameNode, src)
    }

	// Range
	methodInfo[string(symodels.MethodStart)] = int(node.StartPosition().Row) + 1
	methodInfo[string(symodels.MethodEnd)] = int(node.EndPosition().Row) + 1

    // Params (Need to traverse parameters node or use captures if query captured them individually)
    // Query: (formal_parameter name: (identifier) @param.name type: (_) @param.type)*
    // But since we are iterating matches, and "method.def" match contains all params...
    // Wait, tree-sitter matches with `*` quantifier might produce multiple matches OR one match with multiple captures?
    // It produces ONE match with multiple captures for the array fields.
    // So we can iterate captures in the match to find all param.name/param.type.
    // BUT `analyzeAll` iterates matches.
    // We need to re-extract params from the captures map carefully?
    // Actually, captures map keys are unique strings. If multiple captures have same name, map overwrites!
    // FIX: `captures` map approach is flawed for list items.
    // We should iterate the match.Captures again inside extractMethod?
    // No, `analyzeAll` iterates matches. If we pass the `match` object or just re-traverse the node for params.
    // Re-traversing node for params is safer and easier.
    
    paramsNode := langutils.GetChildByFieldName(node, "parameters")
	if paramsNode != nil {
		methodInfo[string(symodels.MethodParams)] = parseJavaParameters(paramsNode, src)
	}
    
    // Return Type (for methods)
    if !isConstructor {
        typeNode := langutils.GetChildByFieldName(node, "type")
        if typeNode != nil {
             methodInfo[string(symodels.MethodReturns)] = langutils.GetNodeText(typeNode, src)
        }
    }

    methodInfo["is_constructor"] = isConstructor
    if isConstructor {
		methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeConstruct)
	} else {
        methodInfo[string(symodels.MethodType)] = string(symodels.MethodTypeGeneral)
    }

    // Modifiers
    modifiers := parseJavaModifiers(node, src)
	methodInfo[string(symodels.MethodModifiers)] = modifiers
	methodInfo = langutils.UpdateMethodModifiers(modifiers, methodInfo)

    // ID
    methodInfo[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(methodInfo)

	return methodInfo
}

func (p *JavaLanguageParser) extractClass(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, kind string, deps map[string]interface{}) map[string]interface{} {
    info := make(map[string]interface{})
    
    // Name
    if n, ok := captures[kind + ".name"]; ok {
        info[string(symodels.ClassName)] = langutils.GetNodeText(n, src)
    }
    
    info[string(symodels.ClassStart)] = int(node.StartPosition().Row) + 1
	info[string(symodels.ClassEnd)] = int(node.EndPosition().Row) + 1
    
    if kind == "interface" {
        info[string(symodels.ClassIsInterface)] = true
    } else if kind == "enum" {
        info[string(symodels.ClassIsEnum)] = true
    }
    
    // Extends
    if n, ok := captures[kind + ".extends"]; ok {
        info[string(symodels.ClassExtends)] = langutils.GetNodeText(n, src)
    }
    
    // Implements - similar to params, might be multiple. Safer to traverse children or re-check captures if we had access to the match list.
    // Since we don't want to re-iterate match captures here easily without passing match, let's traverse.
    // Actually, `parseJavaClassInfo` did some of this.
    // We can just reuse traversal logic for reliability.
    
    // Modifiers
    modifiers := parseJavaModifiers(node, src)
    for _, m := range modifiers {
        if m == "abstract" {
            info[string(symodels.ClassIsAbstract)] = true
        }
    }
    
    // Package
    if packages, ok := deps["packages"].([]string); ok && len(packages) > 0 {
		info[string(symodels.ClassNamespace)] = packages[0]
	}

    info[string(symodels.ClassUniqID)] = langutils.GenerateClassID(info)
    return info
}

func (p *JavaLanguageParser) extractVar(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, kind string) map[string]interface{} {
    info := make(map[string]interface{})
    
    if n, ok := captures[kind + ".name"]; ok {
        info[string(symodels.VarName)] = langutils.GetNodeText(n, src)
    }
    
    // Type - traverse because capture might overwrite or be complex
    typeNode := langutils.GetChildByFieldName(node, "type")
	if typeNode != nil {
		info[string(symodels.VarType)] = langutils.GetNodeText(typeNode, src)
	}

    info[string(symodels.VarStart)] = int(node.StartPosition().Row) + 1
	info[string(symodels.VarEnd)] = int(node.EndPosition().Row) + 1
    info[string(symodels.VarNameType)] = node.Kind()
    
    modifiers := parseJavaModifiers(node, src)
    for _, m := range modifiers {
        if m == "static" {
            info[string(symodels.VarIsStatic)] = true
        } else if m == "public" {
            info[string(symodels.VarIsPublic)] = true
        }
    }
    
    return info
}

func (p *JavaLanguageParser) linkCallsToMethods(methods []map[string]interface{}, calls []tempCallInfo) {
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

func (p *JavaLanguageParser) linkMethodsToClasses(classes []map[string]interface{}, methods []map[string]interface{}) {
    for _, method := range methods {
        mStart := method[string(symodels.MethodStart)].(int)
        
        var bestClass map[string]interface{}
        var maxStart int = -1
        
        for _, class := range classes {
            cStart := class[string(symodels.ClassStart)].(int)
            cEnd := class[string(symodels.ClassEnd)].(int)
            
            if cStart <= mStart && cEnd >= mStart {
                 if cStart > maxStart {
                     maxStart = cStart
                     bestClass = class
                 }
            }
        }
        
        if bestClass != nil {
             // Add method to class
             arr, _ := bestClass[string(symodels.ClassMethods)].([]map[string]interface{})
             arr = append(arr, method)
             bestClass[string(symodels.ClassMethods)] = arr
             
             // Add class info to method
             method[string(symodels.MethodClass)] = bestClass[string(symodels.ClassName)]
        }
    }
}

func (p *JavaLanguageParser) identifyGlobalCalls(root *treesitter.Node, methods []map[string]interface{}, calls []tempCallInfo, src []byte) map[string]interface{} {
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

// Implement Interface methods by delegating to analyzeAll (or simplified)
// Note: These methods are less efficient if called individually, but we reuse the logic.

func (p *JavaLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
    m, _, c, _ := p.analyzeAll(root, src, deps)
    p.linkCallsToMethods(m, c)
    return m
}

func (p *JavaLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
    _, c, _, _ := p.analyzeAll(root, src, deps)
    return c
}

func (p *JavaLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
    _, _, _, v := p.analyzeAll(root, src, deps)
    return v
}

func (p *JavaLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, sourceCode []byte) map[string]interface{} {
    // Keep original logic or reimplement. Original logic was fine.
    // Copying it here to keep file self-contained or call helper.
    // For now, I'll assume we can call the helper or just paste the logic.
    // Since I'm overwriting the file, I must provide the implementation.
    
	dependentInfos := make(map[string]interface{})
	var packages []string
	var imports []string
	var classes []string

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, root, sourceCode)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			cname := p.query.CaptureNames()[capture.Index]
			n := capture.Node
			if cname == "package.def" {
				if nameNode := langutils.GetChildByFieldName(&n, "name"); nameNode != nil {
					packages = append(packages, langutils.GetNodeText(nameNode, sourceCode))
				}
			} else if cname == "import.def" {
				if nameNode := langutils.GetChildByFieldName(&n, "name"); nameNode != nil {
					imports = append(imports, langutils.GetNodeText(nameNode, sourceCode))
				}
			} else if cname == "class.name" || cname == "interface.name" || cname == "enum.name" {
				classes = append(classes, langutils.GetNodeText(&n, sourceCode))
			}
		}
	}
	dependentInfos["packages"] = packages
	// fallback if imports not captured by current grammar variant (simplified)
	if len(imports) == 0 {
		imports = analyzeJavaImports(p.language, root, sourceCode)
	}
	dependentInfos["imports"] = langutils.CleanImports(imports)
	dependentInfos["classes"] = classes
	return dependentInfos
}

// AnalyzeGlobalCodeCalls - Interface method.
// We handle this in ParseContent now, but for interface compliance:
func (p *JavaLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
    m, _, c, _ := p.analyzeAll(rootNode, sourceCode, nil)
    return p.identifyGlobalCalls(rootNode, m, c, sourceCode)
}
