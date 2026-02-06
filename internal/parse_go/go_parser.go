package parse_go

import (
	"fmt"
	"strings"

	"github.com/winezer0/xsyntax/internal/langutils"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesittergo "github.com/tree-sitter/tree-sitter-go/bindings/go"
	"github.com/winezer0/xsyntax/internal/queries"
	"github.com/winezer0/xsyntax/symodels"
)

// GoLanguageParser Go语言解析器
type GoLanguageParser struct {
	language *treesitter.Language
	query    *treesitter.Query
	globalQ  *treesitter.Query
}

// NewGoLanguageParser 创建Go语言解析器
func NewGoLanguageParser() (*GoLanguageParser, error) {
	lang := treesitter.NewLanguage(treesittergo.Language())
	q, err := treesitter.NewQuery(lang, queries.GoQueryStrict)
	if err != nil {
		q, err = treesitter.NewQuery(lang, queries.GoQueryLight)
		if err != nil {
			return nil, fmt.Errorf("failed to compile Go queries: %v", err)
		}
	}
	gq, err := treesitter.NewQuery(lang, queries.GoGlobalCalls)
	if err != nil {
		return nil, fmt.Errorf("failed to compile Go global call queries: %v", err)
	}
	return &GoLanguageParser{language: lang, query: q, globalQ: gq}, nil
}

// GetLanguage 获取语言对象
func (p *GoLanguageParser) GetLanguage() *treesitter.Language { return p.language }

// GetFileExtensions 获取文件扩展名列表
func (p *GoLanguageParser) GetFileExtensions() []string { return []string{".go"} }

// ParseContent 解析文件
func (p *GoLanguageParser) ParseContent(path string, content []byte) (*symodels.ParsedInfo, error) {
	parser := treesitter.NewParser()
	parser.SetLanguage(p.language)
	tree := parser.Parse(content, nil)
	if tree == nil {
		return nil, fmt.Errorf("failed to parse Go file: %s", path)
	}
	defer tree.Close()

	root := tree.RootNode()

	deps := p.AnalyzeDependentInfos(root, content)
	
    // Single pass analysis
    methods, classes, calls, vars := p.analyzeAll(root, content)

    // Link calls
    p.linkCallsToMethods(methods, calls)
    
    // Link methods to classes
    p.linkMethodsToClasses(classes, methods)
    
    // Identify global calls
    globalCalls := p.identifyGlobalCalls(root, methods, calls, content)
	if globalCalls != nil {
		methods = append(methods, globalCalls)
	}

	langutils.RewriteMethodIDs(path, methods)

	parsedInfo := &symodels.ParsedInfo{
		File:          path,
		Lang:          symodels.Go,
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

func (p *GoLanguageParser) analyzeAll(root *treesitter.Node, src []byte) ([]map[string]interface{}, []map[string]interface{}, []tempCallInfo, []map[string]interface{}) {
    var methods []map[string]interface{}
	var classes []map[string]interface{}
	var calls []tempCallInfo
	var vars []map[string]interface{}

	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(p.query, root, src)

    for match := matches.Next(); match != nil; match = matches.Next() {
        captures := make(map[string]*treesitter.Node)
		for _, c := range match.Captures {
			name := p.query.CaptureNames()[c.Index]
			n := c.Node
			captures[name] = &n
		}
        
        // Method / Function
        if node, ok := captures["function.def"]; ok {
            methods = append(methods, p.extractMethod(node, src, captures, false))
        } else if node, ok := captures["method.def"]; ok {
            methods = append(methods, p.extractMethod(node, src, captures, true))
        }
        
        // Struct (Type definition)
        if node, ok := captures["struct.def"]; ok {
            classes = append(classes, p.extractClass(node, src, captures))
        }
        
        // Calls
        if node, ok := captures["call.name"]; ok {
            // node is the identifier (function name)
            // we need call expression range
            callExpr := node.Parent()
            if callExpr == nil {
                callExpr = node
            }
            
            nm := langutils.GetNodeText(node, src)
			recv, fname, kind := langutils.NormalizeCallName(nm, symodels.Go)
            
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
        }
        
        // Vars
        if node, ok := captures["var.def"]; ok {
             vars = append(vars, p.extractVar(node, src, captures, "var"))
        } else if node, ok := captures["const.def"]; ok {
             vars = append(vars, p.extractVar(node, src, captures, "const"))
        }
    }
    
    return methods, classes, calls, vars
}

func (p *GoLanguageParser) extractMethod(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, isMethod bool) map[string]interface{} {
    info := map[string]interface{}{}
    
    if n, ok := captures["function.name"]; ok {
        info[string(symodels.MethodName)] = langutils.GetNodeText(n, src)
    } else if n, ok := captures["method.name"]; ok {
        info[string(symodels.MethodName)] = langutils.GetNodeText(n, src)
    }
    
    info[string(symodels.MethodStart)] = int(node.StartPosition().Row) + 1
	info[string(symodels.MethodEnd)] = int(node.EndPosition().Row) + 1
    
    if params := langutils.GetChildByFieldName(node, "parameters"); params != nil {
		info[string(symodels.MethodParams)] = parseGoParams(params, src)
	}
    
    if isMethod {
        info[string(symodels.MethodType)] = string(symodels.MethodTypeClass) // Or general? Usually method.
        // Receiver
        // The query doesn't explicitly capture receiver node in captures map (unless we add it)
        // But we can traverse.
        // In Go tree-sitter: method_declaration has field `receiver`
        if recv := langutils.GetChildByFieldName(node, "receiver"); recv != nil {
            recvText := langutils.GetNodeText(recv, src)
			info[string(symodels.MethodReceiver)] = recvText
            
            // Extract struct name from receiver
            // Receiver is usually (r *Type) or (Type) or (*Type)
            // We want "Type"
            // Simple heuristic: remove parens, remove variable name if present, remove *
            // Better: parse children of receiver (parameter_list -> parameter_declaration -> type)
            // parameter_declaration has name and type.
            // Let's traverse down.
            // receiver -> parameter_list -> parameter_declaration
            paramList := recv // receiver node IS a parameter_list in grammar? No, receiver field IS a parameter_list
            if paramList.ChildCount() > 0 {
                // Usually ( param_decl ) - so child 1? Or just find parameter_declaration
                // ( parameter_list ( parameter_declaration ... ) )
                // wait, GetChildByFieldName(node, "receiver") returns the parameter_list node.
                // We iterate children to find parameter_declaration
                var paramDecl *treesitter.Node
                for i:=0; i<int(paramList.ChildCount()); i++ {
                    child := paramList.Child(uint(i))
                    if child.Kind() == "parameter_declaration" {
                        paramDecl = child
                        break
                    }
                }
                
                if paramDecl != nil {
                    // type field
                    typeNode := langutils.GetChildByFieldName(paramDecl, "type")
                    if typeNode != nil {
                        typeName := langutils.GetNodeText(typeNode, src)
                        // Handle pointer: *TypeName -> TypeName
                        typeName = strings.TrimPrefix(typeName, "*")
                        // Handle formatting/spaces
                        typeName = strings.TrimSpace(typeName)
                        info[string(symodels.MethodClass)] = typeName
                    }
                }
            }
		}
    } else {
        info[string(symodels.MethodType)] = string(symodels.MethodTypeGeneral)
    }
    
    info[string(symodels.MethodUniqID)] = langutils.GenerateMethodID(info)
    return info
}

func (p *GoLanguageParser) extractClass(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node) map[string]interface{} {
    info := map[string]interface{}{}
    
    // node is type_declaration? Or type_spec?
    // Query: ((type_declaration (type_spec name: (type_identifier) @struct.name type: (struct_type) @struct.type)) @struct.def)
    // node is type_declaration (@struct.def)
    // We want the name.
    
    if n, ok := captures["struct.name"]; ok {
        info[string(symodels.ClassName)] = langutils.GetNodeText(n, src)
    }
    
    info[string(symodels.ClassStart)] = int(node.StartPosition().Row) + 1
	info[string(symodels.ClassEnd)] = int(node.EndPosition().Row) + 1
    info[string(symodels.ClassUniqID)] = langutils.GenerateClassID(info)
    
    return info
}

func (p *GoLanguageParser) extractVar(node *treesitter.Node, src []byte, captures map[string]*treesitter.Node, kind string) map[string]interface{} {
    info := map[string]interface{}{}
    
    if n, ok := captures[kind + ".name"]; ok {
        info[string(symodels.VarName)] = langutils.GetNodeText(n, src)
    }
    
    if n, ok := captures[kind + ".type"]; ok {
        info[string(symodels.VarType)] = langutils.GetNodeText(n, src)
    }
    
    info[string(symodels.VarStart)] = int(node.StartPosition().Row) + 1
	info[string(symodels.VarEnd)] = int(node.EndPosition().Row) + 1
    info[string(symodels.VarNameType)] = kind

	if kind == "const" {
		info[string(symodels.VarCategory)] = string(symodels.VarCategoryConstant)
	}

    // Check first char of name for Public/Private
    if name, ok := info[string(symodels.VarName)].(string); ok && len(name) > 0 {
        first := name[0]
        if first >= 'A' && first <= 'Z' {
            info[string(symodels.VarIsPublic)] = true
        }
    }
    
    return info
}

func (p *GoLanguageParser) linkCallsToMethods(methods []map[string]interface{}, calls []tempCallInfo) {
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

func (p *GoLanguageParser) linkMethodsToClasses(classes []map[string]interface{}, methods []map[string]interface{}) {
    // Go linking is by name, not nesting
    // We extracted MethodClass from receiver
    
    classMap := make(map[string]map[string]interface{})
    for _, cls := range classes {
        name, _ := cls[string(symodels.ClassName)].(string)
        if name != "" {
            classMap[name] = cls
        }
    }
    
    for _, method := range methods {
        clsName, _ := method[string(symodels.MethodClass)].(string)
        if clsName != "" {
            if cls, ok := classMap[clsName]; ok {
                 arr, _ := cls[string(symodels.ClassMethods)].([]map[string]interface{})
                 arr = append(arr, method)
                 cls[string(symodels.ClassMethods)] = arr
            }
        }
    }
}

func (p *GoLanguageParser) identifyGlobalCalls(root *treesitter.Node, methods []map[string]interface{}, calls []tempCallInfo, src []byte) map[string]interface{} {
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

// AnalyzeDependentInfos 依赖信息（imports）
func (p *GoLanguageParser) AnalyzeDependentInfos(root *treesitter.Node, src []byte) map[string]interface{} {
	deps := make(map[string]interface{})
	cursor := treesitter.NewQueryCursor()
	defer cursor.Close()

	var imports []string
	matches := cursor.Matches(p.query, root, src)
	for match := matches.Next(); match != nil; match = matches.Next() {
		for _, capture := range match.Captures {
			names := p.query.CaptureNames()
			if names[capture.Index] == "import.path" {
				imports = append(imports, langutils.GetNodeText(&capture.Node, src))
			}
		}
	}
	deps[string(symodels.DepsImports)] = langutils.CleanImports(imports)
	return deps
}

// parseGoParams 解析Go参数列表
func parseGoParams(node *treesitter.Node, src []byte) []map[string]interface{} {
	var ps []map[string]interface{}
	for i := 0; i < int(node.ChildCount()); i++ {
		ch := node.Child(uint(i))
		if ch.Kind() == "parameter_declaration" {
			nm := langutils.GetChildByFieldName(ch, "name")
			tp := langutils.GetChildByFieldName(ch, "type")
			p := map[string]interface{}{}
			if nm != nil {
				p[string(symodels.ParamName)] = langutils.GetNodeText(nm, src)
			}
			if tp != nil {
				p[string(symodels.ParamType)] = langutils.GetNodeText(tp, src)
			}
			ps = append(ps, p)
		}
	}
	return ps
}

// Implement interface methods via analyzeAll (inefficient for individual calls but compliant)

func (p *GoLanguageParser) AnalyzeMethodInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
    m, _, c, _ := p.analyzeAll(root, src)
    p.linkCallsToMethods(m, c)
    return m
}

func (p *GoLanguageParser) AnalyzeClassInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
    _, c, _, _ := p.analyzeAll(root, src)
    return c
}

func (p *GoLanguageParser) AnalyzeVariableInfos(root *treesitter.Node, src []byte, deps map[string]interface{}) []map[string]interface{} {
    _, _, _, v := p.analyzeAll(root, src)
    return v
}

func (p *GoLanguageParser) AnalyzeGlobalCodeCalls(rootNode *treesitter.Node, sourceCode []byte) map[string]interface{} {
    m, _, c, _ := p.analyzeAll(rootNode, sourceCode)
    return p.identifyGlobalCalls(rootNode, m, c, sourceCode)
}
