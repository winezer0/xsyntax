# xsyntax — 多语言源代码解析器 | Multi-language Source Code Parser

xsyntax 是一个基于 Tree-sitter 的多语言源码解析工具，提供统一的数据结构与查询能力，支持跨语言的函数/类/变量解析、依赖信息抽取，以及“全局执行逻辑”（GLOBAL_CODE）分析。

---

## 1. 项目概述 | Project Overview

- 目标与定位
  - 提供一致的解析接口与输出结构（`ParsedInfo`），面向静态分析、调用图构建、入口识别、规则扫描等场景。
  - 以 Tree-sitter 的语法树为基础，结合语言专用查询（`.scm`）形成高性能、可扩展的解析方案。
- 核心功能
  - 多语言解析：函数、类、变量、导入等结构化信息抽取
  - 全局执行逻辑识别：跨语言捕获顶层调用，如 Python 顶层 `print`、Java `static_initializer`、Go 包级变量初始化调用
  - 统一入口 API：`HasGlobalEntry` / `GetGlobalEntryMethod`
  - 全局变量分析：顶层变量定义与初始化表达式（JS/TS、Go、Java、Python）
- 适用场景与优势
  - 静态安全规则扫描、依赖分析、入口检测、调用链构建
  - 高性能（查询缓存）、跨语言、易扩展（新增语言仅需实现接口与查询）

---

## 2. 解析逻辑说明 | Parsing Architecture

- 整体架构
  - 语言解析器（`LanguageParser` 接口）定义统一能力
  - 语言节点查询与模式匹配使用 Tree-sitter Query（`.scm`）
  - 统一输出结构（`ParsedInfo`）被上层消费

```mermaid
flowchart TD
  A[Source Files] --> B[Language Parser]
  B --> C[Tree-sitter AST]
  C --> D[Queries (.scm)]
  D --> E[ParsedInfo JSON]
  E --> F[Consumers: SAST, Call Graph, Entry Detection]
```

- 词法/语法分析
  - 由 Tree-sitter 的各语言 grammar 提供词法/语法规则
  - 在解析阶段生成 AST，随后通过 Query Cursor 进行结构捕获
- AST 生成与转换
  - 使用语言绑定创建 `Parser` 并 `Parse` 源码
  - 解析器在 AST 上执行查询，转换为统一的 `ParsedInfo`（方法、类、变量、依赖）与 `GLOBAL_CODE`
- 错误处理与容错
  - 查询编译失败时回退到轻量查询（`*_light.scm`）
  - 全局调用查询在解析器初始化时编译缓存，避免运行时失败
  - 解析失败返回空树或空结果，保证上层流程不中断

---

## 3. 支持语言列表 | Supported Languages

- 当前支持
  - PHP, Java, Go, C#, ASP, ASPX, JavaScript, TypeScript, Python（`xsyntax/xsyntax/types.go`）
- 支持程度说明
  - PHP/Java/Go/JS/TS/Python：完整解析（方法/类/变量/依赖 + GLOBAL_CODE）
  - Java：`static_initializer` 作为全局执行块；静态字段变量采集支持
  - Go：包级变量初始化调用与顶层变量采集支持
  - C#：基础结构支持；部分方法捕获依赖 grammar 变体，测试中标注为跳过（`csharp_parser_test.go`）
  - ASP/ASPX：解析特定服务器块与结构，作为特殊语言支持
- 语言特性覆盖范围
  - JavaScript：ES6+ 常见结构（函数、类、`new`、顶层 `call_expression`）
  - TypeScript：优先 TS grammar，回退 JS grammar；过滤接口与命名空间对全局统计的影响
  - Python：函数/类/lambda 内部不计入全局；顶层赋值与调用捕获

---

## 4. 使用示例 | Usage Examples

- 基础解析（Go）

```go
package main
import (
  "encoding/json"
  "fmt"
  x "github.com/winezer0/xsyntax/xsyntax/xsyntax"
)

func main() {
  parser, _ := x.NewLanguageParser(x.JavaScript)
  code := []byte(`console.log("hello"); function f(){}`)
  res, err := parser.ParseFile("a.js", code)
  if err != nil { panic(err) }
  b, _ := json.MarshalIndent(res.ParsedInfo, "", "  ")
  fmt.Println(string(b))
}
```

- 全局入口与变量

```go
import x "github.com/winezer0/xsyntax/xsyntax/xsyntax"

parser, _ := x.NewLanguageParser(x.Python)
code := []byte(`X = 1\nprint("a")`)
res, _ := parser.ParseFile("a.py", code)
if x.HasGlobalEntry(parser, resRoot(res), code) {
  entry := x.GetGlobalEntryMethod(parser, resRoot(res), code)
  fmt.Println(entry["block_type"]) // top_level
}
vars := x.AnalyzeGlobalVariablesFromSource(x.Python, parser, code)
for _, v := range vars { fmt.Println(v["name"], v["value"]) }

func resRoot(r *x.FileParseResult) *tree_sitter.Node { /* obtain root via re-parse or retained handle */ return nil }
```

- 自定义规则与插件扩展
  - 新增查询：在 `xsyntax/xqueries` 添加 `.scm` 文件，并在 `queries.go` 中通过 `//go:embed` 暴露变量
  - 解析器中新增缓存编译的 `*tree_sitter.Query` 字段，并在 `NewXXXLanguageParser` 初始化
  - 在 `AnalyzeXXX` 方法中使用 `QueryCursor` 执行捕获并转为统一结构

- 输出格式（`ParsedInfo`）

```json
{
  "METHOD_INFOS": [
    {"NAME":"GLOBAL_CODE","METHOD_TYPE":"global_code","CALLED_METHODS":[{"name":"console.log","start_line":1,"end_line":1}],"START":1,"END":10,"VISIBILITY":"public","block_type":"top_level"}
  ],
  "CLASS_INFOS": [],
  "VARIABLE_INFOS": [],
  "DEPEND_INFOS": {"imports":["fmt","lodash"]}
}
```

---

## 5. 开发指南 | Development Guide

- 环境与依赖
  - Go 1.20+ 推荐
  - 使用 `github.com/tree-sitter/go-tree-sitter` 与各语言绑定（Java/Go/JS/TS/Python/C# 等）
  - 查询文件通过 `//go:embed` 嵌入（`xsyntax/xqueries/queries.go`）
- 构建与测试
  - 在包目录运行测试：

```bash
go test -v ./xsyntax/xsyntax
```

  - 单包内运行：

```bash
cd xsyntax/xsyntax
go test -v .
```

- 扩展新语言步骤
  1. 在 `xsyntax/xsyntax` 新增 `xxx_parser.go`，实现 `LanguageParser` 接口：
     - `ParseFile`、`AnalyzeMethodInfos`、`AnalyzeClassInfos`、`AnalyzeVariableInfos`、`AnalyzeDependentInfos`、`AnalyzeGlobalCodeCalls`
  2. 在 `xsyntax/xqueries` 添加对应 `.scm` 查询文件（严格/轻量）并在 `queries.go` 通过 `//go:embed` 暴露
  3. 在 `NewLanguageParser`（`language_parser.go`）的 `switch` 中注册新语言类型
  4. 编写测试（方法、类、全局调用、变量与依赖），确保 `go test` 通过

---

## 6. 贡献指南 | Contribution Guide

- 问题报告模板（Issue Template）

```text
Title: [Lang] Parsing issue: <brief>
Environment: Go <version>, OS <win/linux/mac>, commit <hash>
Input Snippet:
<code>
Expected:
<structured info>
Actual:
<structured info or error>
Additional Context:
<logs, steps to reproduce>
```

- 代码提交规范
  - 使用清晰的提交信息：`feat(parser-js): support top-level await calls`
  - 需要配套测试与文档更新
  - 保持查询与解析器的一致性（严格/轻量查询回退路径）
- 新语言支持流程
  - 评估现有 grammar 的成熟度
  - 定义查询覆盖范围（方法/类/变量/依赖/全局逻辑）
  - 实现解析器与测试用例，确保回退与错误处理完善

---

## 参考文件 | Code References
- `xsyntax/xsyntax/types.go`：语言枚举与 `ParsedInfo`
- `xsyntax/xsyntax/language_parser.go`：`NewLanguageParser` 与接口定义
- `xsyntax/xqueries/*.scm`：语言查询集合与 `queries.go` 嵌入接口
- `xsyntax/xsyntax/*_parser.go`：各语言解析器实现
- `xsyntax/xsyntax/global_entry.go`：统一入口 API
- `xsyntax/xsyntax/global_variables.go`：全局变量分析
- 测试：`xsyntax/xsyntax/*_test.go`（多语言与跨文件快照）

---

## English Summary

xsyntax is a Tree-sitter powered, multi-language parser providing unified interfaces and outputs (`ParsedInfo`) for static analysis, dependency discovery and entry detection. It compiles and caches language queries, extracts functions/classes/variables/imports and detects cross-language GLOBAL_CODE blocks (top-level execution). The design is modular and extensible—adding a new language requires implementing `LanguageParser`, supplying `.scm` queries and registering in `NewLanguageParser`. Comprehensive tests ensure stability across languages and edge cases.
