package symodels

// Modifier 方法、变量、类的修饰符枚举
type Modifier string

// 修饰符常量
const (
	ModifierPublic    Modifier = "public"    // 公共
	ModifierStatic    Modifier = "static"    // 静态
	ModifierAbstract  Modifier = "abstract"  // 抽象
	ModifierProtected Modifier = "protected" // 保护
	ModifierPrivate   Modifier = "private"   // 私有
	ModifierFinal     Modifier = "final"     // 最终
	ModifierAsync     Modifier = "async"     // 异步
	ModifierGet       Modifier = "get"       // Getter
	ModifierSet       Modifier = "set"       // Setter
	ModifierInternal  Modifier = "internal"  // 内部
	ModifierVirtual   Modifier = "virtual"   // 虚拟
	ModifierOverride  Modifier = "override"  // 重写
	ModifierReadonly  Modifier = "readonly"  // 只读
)

// 方法信息字段
type MethodInfoField string

const (
	MethodName     MethodInfoField = "name"       // 方法名
	MethodFullName MethodInfoField = "fullname"   // 方法全名
	MethodStart    MethodInfoField = "start_line" // 开始行
	MethodEnd      MethodInfoField = "end_line"   // 结束行
	MethodSnippet  MethodInfoField = "snippet"    // 结束行
	MethodParams   MethodInfoField = "parameters" // 参数
	MethodReturns  MethodInfoField = "returns"    // 返回类型

	// 修饰符信息
	MethodModifiers     MethodInfoField = "modifiers"      // 可见性  修饰符
	MethodIsStatic      MethodInfoField = "is_static"      // 是否静态方法
	MethodIsAbstract    MethodInfoField = "is_abstract"    // 是否抽象方法
	MethodIsPublic      MethodInfoField = "is_public"      // 是否公共方法
	MethodIsFinal       MethodInfoField = "is_final"       // 是否最终方法
	MethodIsPrivate     MethodInfoField = "is_private"     // 是否私有方法
	MethodIsProtected   MethodInfoField = "is_protected"   // 是否保护方法
	MethodIsConstructor MethodInfoField = "is_constructor" // 是否构造方法

	MethodUniqID        MethodInfoField = "uniqId"         // 唯一ID
	MethodCalledMethods MethodInfoField = "called_methods" // 调用关系(别名)
	MethodType          MethodInfoField = "method_type"    // 方法类型
	MethodFile          MethodInfoField = "file"           // 文件
	MethodReceiver      MethodInfoField = "receiver"       // 其他键值
	MethodClass         MethodInfoField = "class"          // 方法所处的类
	MethodNamespace     MethodInfoField = "namespace"      // 方法所处的命名空间
)

// 参数信息字段
type ParamInfoField string

const (
	ParamName    ParamInfoField = "name"    // 参数名
	ParamType    ParamInfoField = "type"    // 参数类型
	ParamDefault ParamInfoField = "default" // 参数默认值
	ParamIndex   ParamInfoField = "index"   // 参数索引
)

// 变量信息额外字段
// 注意：VarCategory 和 VarDefault 已合并到 VarInfoField，此处保留是为了兼容性或临时过渡，
// 建议后续代码统一使用 VarInfoField 下的定义。
// 为保持整洁，推荐直接将它们移入 VarInfoField 组。

// 调用信息字段
type CallInfoField string

const (
	CallName     CallInfoField = "name"       // 调用名
	CallFuncName CallInfoField = "func_name"  // 函数名
	CallReceiver CallInfoField = "receiver"   // 接收者
	CallStart    CallInfoField = "start_line" // 开始行
	CallEnd      CallInfoField = "end_line"   // 结束行
	CallKindKey  CallInfoField = "call_kind"  // 调用类型键
	CallIsGlobal CallInfoField = "is_global"  // 是否全局调用
)

// 调用类型常量
type CallKindValue string

const (
	CallKindBuiltin     CallKindValue = "builtin"     // 调用的是内建函数
	CallKindExternal    CallKindValue = "external"    // 调用的是外部函数
	CallKindLocal       CallKindValue = "local"       // 调用的是本文件函数
	CallKindConstructor CallKindValue = "constructor" // 调用的是本文件函数
	CallKindEnum        CallKindValue = "enum"        // 调用的是本文件函数
	CallKindInterface   CallKindValue = "interface"   // 调用的是本文件函数
)

// 依赖信息字段
type DepInfoField string

const (
	DepsImports    DepInfoField = "imports"    // 依赖的导入信息
	DepsNamespaces DepInfoField = "namespaces" // 依赖的命名空间信息

	DepsPackages DepInfoField = "packages" // 依赖的导入信息

	DepsIncludes DepInfoField = "includes" // 依赖的导入信息
	DepsLanguage DepInfoField = "language" // 依赖的导入信息
	DepsInherits DepInfoField = "inherits" // 依赖的导入信息
	DepsMaster   DepInfoField = "master"   // 依赖的导入信息
)

// 方法类型值
type MethodTypeValue string

const (
	MethodTypeGeneral        MethodTypeValue = "general"          // 普通方法
	MethodTypeConstruct      MethodTypeValue = "construct"        // 构造函数
	MethodTypeMagic          MethodTypeValue = "magic"            // 魔术方法
	MethodTypeClass          MethodTypeValue = "class"            // 类方法
	MethodTypeGlobal         MethodTypeValue = "global_code"      // 全局代码方法类型
	MethodTypeHtmlMixedBlock MethodTypeValue = "html_mixed_block" // HTML混合代码块
)

// 类信息字段
type ClassInfoField string

const (
	ClassName        ClassInfoField = "name"         // 类名
	ClassNamespace   ClassInfoField = "namespace"    // 命名空间
	ClassStart       ClassInfoField = "start_line"   // 开始行
	ClassEnd         ClassInfoField = "end_line"     // 结束行
	ClassMethods     ClassInfoField = "methods"      // 方法列表
	ClassProperties  ClassInfoField = "properties"   // 属性列表
	ClassExtends     ClassInfoField = "extends"      // 继承
	ClassInterfaces  ClassInfoField = "implements"   // 实现接口
	ClassIsAbstract  ClassInfoField = "is_abstract"  // 是否抽象类
	ClassIsInterface ClassInfoField = "is_interface" // 是否接口
	ClassIsEnum      ClassInfoField = "is_enum"      // 是否枚举
	ClassUniqID      ClassInfoField = "uniqId"       // 唯一ID
	ClassModifiers   ClassInfoField = "modifiers"    // 类修饰符
	ClassType        ClassInfoField = "type"         // 类名
)

// 变量信息字段
type VarInfoField string

const (
	VarName      VarInfoField = "name"       // 变量名
	VarStart     VarInfoField = "start_line" // 开始行
	VarEnd       VarInfoField = "end_line"   // 结束行
	VarType      VarInfoField = "type"       // 类型
	VarNameType  VarInfoField = "name_type"  // 名称类型
	VarIsStatic  VarInfoField = "is_static"  // 是否静态变量
	VarIsPublic  VarInfoField = "is_public"  // 是否公共变量
	VarModifiers VarInfoField = "modifiers"  // 可见性
	VarCategory  VarInfoField = "category"   // 变量类别
	VarDefault   VarInfoField = "default"    // 变量默认值
)

// 变量类别值
type VarCategoryValue string

const (
	VarCategoryField      VarCategoryValue = "field"
	VarCategoryLocal      VarCategoryValue = "local"
	VarCategoryParam      VarCategoryValue = "parameter"
	VarCategoryAssignment VarCategoryValue = "assignment"
	VarCategoryProperty   VarCategoryValue = "property" // 属性
	VarCategoryConstant   VarCategoryValue = "constant" // 常量
)

// 常用方法名常量
const (
	MethodNameAnonymous      = "anonymous"
	MethodNameAnonymousArrow = "anonymous_arrow"
	MethodNameConstruct      = "__construct" // 构造函数(PHP)
)

// 全局代码常量
const (
	GlobalCodeName = "GLOBAL_CODE" // 全局代码方法名
)
