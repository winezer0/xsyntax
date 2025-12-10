package queries

import _ "embed"

//go:embed php_light.scm
var PHPQueryLight string

//go:embed php.scm
var PHPQueryStrict string

//go:embed java_light.scm
var JavaQueryLight string

//go:embed java_strict.scm
var JavaQueryStrict string

//go:embed go_light.scm
var GoQueryLight string

//go:embed go_strict.scm
var GoQueryStrict string

//go:embed csharp_light.scm
var CSharpQueryLight string

//go:embed csharp_strict.scm
var CSharpQueryStrict string

//go:embed js_light.scm
var JSQueryLight string

//go:embed js_strict.scm
var JSQueryStrict string

//go:embed ts_light.scm
var TSQueryLight string

//go:embed ts_strict.scm
var TSQueryStrict string

//go:embed py_light.scm
var PyQueryLight string

//go:embed py_strict.scm
var PyQueryStrict string

//go:embed html_light.scm
var HTMLQueryLight string

//go:embed html_strict.scm
var HTMLQueryStrict string

//go:embed js_global_calls.scm
var JSGlobalCalls string

//go:embed ts_global_calls.scm
var TSGlobalCalls string

//go:embed py_global_calls.scm
var PyGlobalCalls string

//go:embed java_global_calls.scm
var JavaGlobalCalls string

//go:embed java_global_blocks.scm
var JavaGlobalBlocks string

//go:embed go_global_calls.scm
var GoGlobalCalls string
